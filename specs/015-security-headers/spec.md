# Feature Specification: Security Headers on Every Response

**Feature Branch**: `101-security-headers`

**Created**: 2026-11-30

**Status**: Draft

**Input**: Issue #101 — neither the web application nor the API sets security response headers:
no transport-security policy, no content security policy, nothing stopping the application being
framed, no referrer policy. The company security guideline assumes TLS 1.2+ with HSTS, and
output-side defences against cross-site scripting.

## Clarifications

### Session 2026-11-30

- Q: Inline scripts are how the web framework hydrates pages. Allow all inline script, or only
  inline script the server marked for this response? → A: Only marked script — a fresh, unguessable
  value per response. Allowing every inline script would leave a page open to exactly the injected
  script the policy exists to stop. Pages are then rendered per request rather than ahead of time.
- Q: Inline styles? → A: Allowed. They cannot run code, and the interface sets some on elements.
- Q: Transport security in development, which runs over plain HTTP? → A: Production builds only.
  Browsers ignore the header over plain HTTP anyway; development leaving it out keeps the rule
  honest about where it applies.
- Q: The API is reachable directly on its own port in production. Does it need headers too? → A:
  Yes — its own, suited to responses that are data and images, never pages.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Injected script does not run (Priority: P1)

If something a collector stored, or something in a link, ever reached a page as markup, a script
inside it would not run: the browser runs only the application's own scripts.

**Why this priority**: Cross-site scripting in a vault would expose the collection and the
session. The policy is the backstop behind escaping.

**Independent Test**: Load each page in a real browser and confirm no policy violation is reported
and the page works; then add an inline script without the response's marker and confirm the
browser refuses it.

**Acceptance Scenarios**:

1. **Given** any page of the application, **When** it loads in a browser, **Then** it works and
   the browser reports no policy violation.
2. **Given** an inline script without this response's marker, **When** the page loads, **Then**
   the browser refuses to run it.
3. **Given** two responses for the same page, **Then** their markers differ.

---

### User Story 2 - The application cannot be framed, and does not leak where it was (Priority: P1)

Another site cannot show Vaultory inside a frame to trick a collector into clicking, and links out
of Vaultory do not tell the destination which page of a vault they came from.

**Independent Test**: Read the headers of every kind of response — page, sign-in endpoint, API
data, image — and find the frame, type-sniffing and referrer rules on each.

**Acceptance Scenarios**:

1. **Given** any response from the application or the API, **Then** it forbids framing, forbids
   content-type guessing, and limits the referrer to the origin for other sites.
2. **Given** a production build, **Then** every response from the application requires HTTPS for a
   year, including subdomains; **given** development, **Then** it does not.

---

### User Story 3 - Nothing breaks (Priority: P1)

Signing in, the gallery, adding and editing with a photograph, the Trash, statistics and search
all work as before.

**Independent Test**: The browser suite passes unchanged.

### Edge Cases

- A response that is proxied from the API through the application carries one set of each rule,
  not two conflicting ones.
- Upload previews shown before saving (local images) still display.
- Development tooling that needs looser rules gets them in development only.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Every page MUST carry a content security policy that runs only same-origin resources
  and inline script marked for that response, forbids plugins, framing, and changing the base
  address, and limits forms to the same origin.
- **FR-002**: The marker MUST be unpredictable and different on every response.
- **FR-003**: Every response from the application and the API MUST forbid framing and content-type
  guessing, and send a referrer policy that gives other sites the origin at most.
- **FR-004**: Production builds MUST require HTTPS for one year including subdomains; development
  MUST NOT send that requirement.
- **FR-005**: API responses MUST carry a policy suited to data: nothing may load from them as a
  page.
- **FR-006**: A test MUST fail if any of these rules disappears from any kind of response.
- **FR-007**: Every page MUST load without a policy violation, verified in a real browser.

## Success Criteria *(mandatory)*

- **SC-001**: 0 policy violations reported across every page of the application in a real browser.
- **SC-002**: 100% of response kinds (page, sign-in endpoint, API data, image) carry the frame,
  type-sniffing and referrer rules.
- **SC-003**: An unmarked inline script is refused in 100% of attempts.
- **SC-004**: The browser suite passes unchanged.

## Assumptions

- TLS termination belongs to the deployment; this feature sends the header that requires it.
- Third-party resources: none are used today, so the policy allows none.
