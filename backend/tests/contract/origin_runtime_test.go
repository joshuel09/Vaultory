//go:build integration

package contract

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type sourceCase struct {
	id             string
	origins, sites []string
	pass           bool
}

func runtimeSourceCases() []sourceCase {
	a, b := "http://vaultory.test", "http://source-private-canary.test"
	cases := []sourceCase{
		{"P01", []string{a}, []string{"same-origin"}, true}, {"P02", []string{a}, nil, true}, {"P03", nil, []string{"same-origin"}, true},
		{"P04", nil, nil, false}, {"P05", []string{b}, []string{"same-origin"}, false}, {"P06", []string{b}, nil, false}, {"P07", []string{"null"}, []string{"same-origin"}, false},
		{"P08-empty", []string{""}, []string{"same-origin"}, false}, {"P08-space", []string{" \t"}, []string{"same-origin"}, false},
		{"P09", []string{"/relative"}, []string{"same-origin"}, false}, {"P10", []string{a, a}, []string{"same-origin"}, false},
		{"P11-comma", []string{a + ", " + a}, []string{"same-origin"}, false}, {"P11-space", []string{a + " " + a}, []string{"same-origin"}, false},
		{"P12", []string{a}, []string{"cross-site"}, false}, {"P13", []string{a}, []string{"same-site"}, false}, {"P14", []string{a}, []string{"none"}, false},
		{"P17", []string{a}, []string{"future"}, true}, {"P19", []string{a}, []string{"SAME-ORIGIN"}, true}, {"P20", nil, []string{"SAME-ORIGIN"}, false},
		{"P21", []string{" \t" + a + " \t"}, []string{"\tsame-origin "}, true}, {"P23", []string{"HTTP://VAULTORY.TEST:80"}, []string{"same-origin"}, true},
	}
	for i, site := range []string{"cross-site", "same-site", "none"} {
		cases = append(cases, sourceCase{fmt.Sprintf("P15-%d", i), nil, []string{site}, false})
	}
	for i, sites := range [][]string{{"future"}, {""}, {`"same-origin"`}, {"same-origin, cross-site"}, {"same-origin", "same-origin"}} {
		cases = append(cases, sourceCase{fmt.Sprintf("P16-%d", i), nil, sites, false}, sourceCase{fmt.Sprintf("P18-%d", i), []string{a}, sites, true})
	}
	for i, value := range []string{"http://vaultory.test.evil", "https://vaultory.test", "http://vaultory.test:81", "http://user@vaultory.test", "http://vaultory.test/", "http://vaultory.test?q=x", "http://vaultory.test#x", "http://vàultory.test", "http://vaultory. test"} {
		cases = append(cases, sourceCase{fmt.Sprintf("P22-%d", i), []string{value}, []string{"same-origin"}, false})
	}
	return cases
}

type runtimeState struct {
	rows  map[string]string
	files map[string][32]byte
}

func snapshotRuntime(t *testing.T, h *harness) runtimeState {
	t.Helper()
	h.service.WaitForBackground()
	state := runtimeState{map[string]string{}, map[string][32]byte{}}
	// Entire values, versions, keys and bytes, rather than counts. Contract packages run serially
	// against the disposable database; fixture background work is drained before each baseline.
	for _, table := range []string{"collectibles", "collectible_images", "collectible_submissions", "pending_image_deletions", "audit_events", "collectors"} {
		var rows string
		query := `SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY to_jsonb(t)::text),'[]'::jsonb)::text FROM ` + table + ` t`
		if err := pool.QueryRow(context.Background(), query).Scan(&rows); err != nil {
			t.Fatal("state snapshot query failed")
		}
		state.rows[table] = rows
	}
	err := filepath.WalkDir(h.imagePath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(h.imagePath, path)
		if err != nil {
			return err
		}
		state.files[rel] = sha256.Sum256(data)
		return nil
	})
	if err != nil {
		t.Fatal("image snapshot failed")
	}
	return state
}

func sourceRequest(t *testing.T, client *http.Client, base, method, path string, payload []byte, contentType string, cookie *http.Cookie, c sourceCase) (int, []byte, http.Header) {
	t.Helper()
	req, err := http.NewRequest(method, base+path, bytes.NewReader(payload))
	if err != nil {
		t.Fatal("matrix request failed")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.origins != nil {
		req.Header["Origin"] = c.origins
	}
	if c.sites != nil {
		req.Header["Sec-Fetch-Site"] = c.sites
	}
	// These untrusted fields must never rescue absent/foreign source evidence (C06).
	req.Header.Set("X-Forwarded-Host", "vaultory.test")
	req.Header.Set("Forwarded", "host=vaultory.test;proto=http")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal("matrix transport failed")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal("matrix response read failed")
	}
	return resp.StatusCode, body, resp.Header
}

func TestOriginRuntimeMatrix(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	sensitive := []string{"http://vaultory.test", "http://source-private-canary.test", "Origin fixture", "New origin fixture", "Edited fixture"}
	t.Cleanup(func() { slog.SetDefault(previous) })

	layers := []string{"direct"}
	if os.Getenv("VAULTORY_TEST_ORIGIN_PROXY") != "" {
		layers = append(layers, "built-proxy")
	}
	for _, layer := range layers {
		for _, operation := range []string{"create", "edit", "delete", "restore", "permanent", "upload"} {
			t.Run(layer+"/"+operation, func(t *testing.T) {
				h := newHarnessAt(t, os.Getenv("VAULTORY_TEST_ORIGIN_BIND"))
				cookie := h.sessionFor(t, "")
				expiredCookie := h.sessionFor(t, "second")
				if _, err := pool.Exec(context.Background(), `UPDATE "session" SET "expiresAt"=now()-interval '1 hour' WHERE "userId"=$1`, h.userB); err != nil {
					t.Fatal("expired session fixture failed")
				}
				foreignCookie := h.sessionFor(t, "second")

				image := decode(t, upload(t, h, "fixture.jpg", "", jpegBytes(t, 32, 32), cookie))["id"].(string)
				added := decode(t, postJSON(t, h, `{"submissionKey":"origin-existing","name":"Origin fixture","collectionStatus":"owned","imageId":"`+image+`"}`, cookie))
				id := added["id"].(string)
				sensitive = append(sensitive, cookie.Value, foreignCookie.Value, expiredCookie.Value, id, h.imagePath)
				if operation == "restore" || operation == "permanent" {
					req, _ := http.NewRequest("DELETE", h.server.URL+"/api/collectibles/"+id, nil)
					resp := h.do(t, req, cookie)
					resp.Body.Close()
					if resp.StatusCode != 204 {
						t.Fatal("trash fixture failed")
					}
				}
				method, path, success := "POST", "/api/collectibles", 201
				payload := []byte(`{"submissionKey":"origin-new","name":"New origin fixture","collectionStatus":"owned"}`)
				contentType := "application/json"
				switch operation {
				case "edit":
					method, path, success = "PUT", "/api/collectibles/"+id, 200
					payload = []byte(`{"expectedVersion":1,"name":"Edited fixture","collectionStatus":"owned"}`)
				case "delete":
					method, path, success = "DELETE", "/api/collectibles/"+id, 204
					payload = nil
				case "restore":
					path, success = "/api/trash/"+id+"/restore", 200
					payload = nil
				case "permanent":
					method, path, success = "DELETE", "/api/trash/"+id, 204
					payload = nil
				case "upload":
					path = "/api/images"
					var body bytes.Buffer
					writer := multipart.NewWriter(&body)
					part, err := writer.CreateFormFile("file", "new.jpg")
					if err != nil {
						t.Fatal(err)
					}
					if _, err = part.Write(jpegBytes(t, 24, 24)); err != nil {
						t.Fatal(err)
					}
					if err = writer.Close(); err != nil {
						t.Fatal(err)
					}
					payload = body.Bytes()
					contentType = writer.FormDataContentType()
				}
				base := h.server.URL
				if layer == "built-proxy" {
					base = os.Getenv("VAULTORY_TEST_ORIGIN_PROXY")
				}
				client := &http.Client{Timeout: 15 * time.Second}

				if layer == "built-proxy" {
					ready := false
					for attempt := 0; attempt < 50; attempt++ {
						req, err := http.NewRequest("POST", base+"/api/origin-probe", nil)
						if err != nil {
							t.Fatal("proxy probe construction failed")
						}
						resp, err := client.Do(req)
						if err == nil {
							resp.Body.Close()
							if resp.StatusCode == 403 {
								ready = true
								break
							}
						}
						time.Sleep(100 * time.Millisecond)
					}
					if !ready {
						t.Fatal("built proxy did not become ready")
					}
				}
				baseline := snapshotRuntime(t, h)
				for _, c := range runtimeSourceCases() {
					t.Run(c.id, func(t *testing.T) {
						logStart := logs.Len()
						acting := cookie
						if c.pass {
							acting = nil
						} // PASS means continue to authentication, not bypass it.
						status, body, headers := sourceRequest(t, client, base, method, path, payload, contentType, acting, c)
						expected := 403
						if c.pass {
							expected = 401
						}
						if status != expected {
							t.Fatalf("source outcome status=%d expected=%d", status, expected)
						}
						if !c.pass {
							expectedBody := `{"error":{"code":"invalid_origin","message":"This request could not be verified. Refresh the page and try again."}}`
							if strings.TrimSpace(string(body)) != expectedBody || headers.Get("Cache-Control") != "no-store" {
								t.Fatal("refusal envelope/cache mismatch")
							}
							vary := strings.ToLower(strings.Join(headers.Values("Vary"), ","))
							if !strings.Contains(vary, "origin") || !strings.Contains(vary, "sec-fetch-site") || headers.Get("X-Content-Type-Options") != "nosniff" {
								t.Fatal("refusal lost variance/security headers")
							}
						}
						if !reflect.DeepEqual(baseline, snapshotRuntime(t, h)) {
							t.Fatal("request changed stored row values or image bytes")
						}
						// Scope this to refused/unauthenticated requests. Existing successful
						// domain operations deliberately log identifiers and are separate work.
						for _, value := range sensitive {
							if strings.Contains(logs.String()[logStart:], value) {
								t.Fatal("refusal diagnostics exposed private fixture content")
							}
						}

					})
				}

				// I03: every write, valid/expired/invalid/missing session, and existing/absent
				// resource. A foreign collector's live session makes the existing ID private.
				targets := []string{path}
				if strings.Contains(path, id) {
					targets = append(targets, strings.Replace(path, id, "00000000-0000-0000-0000-000000000000", 1))
				}
				for _, target := range targets {
					for _, acting := range []*http.Cookie{cookie, foreignCookie, expiredCookie, nil, {Name: "better-auth.session_token", Value: "invalid-fixture"}} {
						status, body, _ := sourceRequest(t, client, base, method, target, payload, contentType, acting, sourceCase{origins: []string{"http://source-private-canary.test"}, sites: []string{"same-origin"}})
						if status != 403 || strings.TrimSpace(string(body)) != `{"error":{"code":"invalid_origin","message":"This request could not be verified. Refresh the page and try again."}}` {
							t.Fatal("I03 source refusal depended on session/resource")
						}
					}
				}
				if !reflect.DeepEqual(baseline, snapshotRuntime(t, h)) {
					t.Fatal("I03 refusals changed application state")
				}
				if operation == "create" {
					accepted := sourceCase{origins: []string{"http://vaultory.test"}}
					for _, method := range []string{"GET", "HEAD", "OPTIONS"} {
						status, _, _ := sourceRequest(t, client, base, method, "/api/origin-missing", nil, "", nil, sourceCase{origins: []string{"http://source-private-canary.test"}})
						if status != 404 {
							t.Fatal("P24 safe method did not preserve routing")
						}
					}
					for _, probe := range []struct {
						method, path string
						status       int
					}{{"PATCH", "/api/collectibles", 405}, {"POST", "/api/origin-missing", 404}} {
						status, _, _ := sourceRequest(t, client, base, probe.method, probe.path, nil, "", nil, accepted)
						if status != probe.status {
							t.Fatal("P25 accepted source did not preserve routing")
						}
					}
					status, _, _ := sourceRequest(t, client, base, "POST", "/api/origin-missing", nil, "", cookie, sourceCase{})
					if status != 403 {
						t.Fatal("P26 unknown unsafe path escaped source guard")
					}
					foreign := h.sessionFor(t, "second")
					for _, resource := range []string{id, "00000000-0000-0000-0000-000000000000"} {
						status, _, _ := sourceRequest(t, client, base, "PUT", "/api/collectibles/"+resource, []byte(`{"expectedVersion":1,"name":"Hidden fixture","collectionStatus":"owned"}`), "application/json", foreign, accepted)
						if status != 404 {
							t.Fatal("I02 accepted source exposed private resource")
						}
					}
					if _, err := pool.Exec(context.Background(), `UPDATE "session" SET "expiresAt"=now()-interval '1 hour' WHERE "userId"=$1`, h.userB); err != nil {
						t.Fatal("expired session fixture failed")
					}
					status, _, _ = sourceRequest(t, client, base, method, path, payload, contentType, foreign, accepted)
					if status != 401 {
						t.Fatal("I01 expired session was accepted")
					}
					for _, acting := range []*http.Cookie{nil, foreign, {Name: "better-auth.session_token", Value: "invalid-fixture"}} {
						status, body, _ := sourceRequest(t, client, base, method, path, payload, contentType, acting, sourceCase{})
						if status != 403 || !strings.Contains(string(body), `"code":"invalid_origin"`) {
							t.Fatal("I03 source refusal depended on session")
						}
					}
					if !reflect.DeepEqual(baseline, snapshotRuntime(t, h)) {
						t.Fatal("routing/session probes changed application state")
					}
				}
				// A valid authenticated request must really mutate the same fixture. This positive control
				// prevents an inert fixture/invalid payload from making all no-mutation assertions vacuous.
				status, positiveBody, _ := sourceRequest(t, client, base, method, path, payload, contentType, cookie, sourceCase{origins: []string{"http://vaultory.test"}, sites: []string{"same-origin"}})
				if status != success {
					t.Fatalf("valid write status=%d expected=%d", status, success)
				}

				if operation == "create" {
					status, replayBody, _ := sourceRequest(t, client, base, method, path, payload, contentType, cookie, sourceCase{origins: []string{"http://vaultory.test"}})
					var first, replay map[string]any
					if json.Unmarshal(positiveBody, &first) != nil || json.Unmarshal(replayBody, &replay) != nil || status != 201 || first["id"] != replay["id"] {
						t.Fatal("I04 live retry lost identity")
					}
				}
				if operation == "edit" {
					for _, invalid := range []struct {
						body   string
						status int
					}{{string(payload), 409}, {`{"expectedVersion":2,"name":"Exact money","collectionStatus":"owned","purchasePrice":"-1.00"}`, 400}} {
						current := snapshotRuntime(t, h)
						status, _, _ := sourceRequest(t, client, base, method, path, []byte(invalid.body), contentType, cookie, sourceCase{origins: []string{"http://vaultory.test"}})
						if status != invalid.status || !reflect.DeepEqual(current, snapshotRuntime(t, h)) {
							t.Fatal("I04 conflict/validation behavior changed")
						}
					}
				}
				if reflect.DeepEqual(baseline, snapshotRuntime(t, h)) {
					t.Fatal("positive control did not change stored state")
				}
			})
		}
	}
}
