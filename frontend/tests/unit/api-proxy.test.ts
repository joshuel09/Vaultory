// @vitest-environment node
import { createServer, type IncomingMessage, type ServerResponse } from 'node:http'
import type { AddressInfo } from 'node:net'
import { gzipSync } from 'node:zlib'
import { afterAll, afterEach, beforeAll, beforeEach, expect, it, vi } from 'vitest'
import { proxyAPI } from '@/lib/api-proxy'

let handler: (req: IncomingMessage, res: ServerResponse) => void | Promise<void>
let origin: string
let closedOrigin: string
let calls = 0
const server = createServer((req, res) => {
  calls++
  Promise.resolve(handler(req, res)).catch(() => res.destroy())
})
beforeAll(async () => {
  await new Promise<void>(resolve => server.listen(0, '127.0.0.1', resolve))
  origin = `http://127.0.0.1:${(server.address() as AddressInfo).port}`
  const closed = createServer()
  await new Promise<void>(resolve => closed.listen(0, '127.0.0.1', resolve))
  closedOrigin = `http://127.0.0.1:${(closed.address() as AddressInfo).port}`
  await new Promise<void>(resolve => closed.close(() => resolve()))
})
afterAll(async () => {
  server.closeAllConnections()
  await new Promise<void>(resolve => server.close(() => resolve()))
})
beforeEach(() => {
  calls = 0
  vi.stubEnv('VAULTORY_BACKEND_ORIGIN', origin)
  vi.spyOn(console, 'error').mockImplementation(() => {})
  handler = (_req, res) => { res.end('ok') }
})
afterEach(() => { vi.restoreAllMocks(); vi.unstubAllEnvs() })

it('preserves query, method, cookie, body, status and end-to-end headers', async () => {
  let observed: { url?: string; method?: string; cookie?: string; hop?: string | string[]; body?: string } = {}
  handler = async (req, res) => {
    let body = ''
    for await (const chunk of req) body += chunk.toString()
    observed = { url: req.url, method: req.method, cookie: req.headers.cookie, hop: req.headers['x-private-hop'], body }
    res.writeHead(409, { 'content-type': 'application/json', 'cache-control': 'private, no-store',
      connection: 'x-response-hop', 'x-response-hop': 'drop', 'set-cookie': ['a=1; HttpOnly', 'b=2; HttpOnly'] })
    res.end('{"error":{"code":"version_conflict"}}')
  }
  const response = await proxyAPI(new Request('http://frontend.test/api/collectibles/abc?q=private-canary', {
    method: 'PUT', body: 'private-body-canary', headers: { cookie: 'session=private-canary', connection: 'x-private-hop', 'x-private-hop': 'drop' },
  }))
  expect(observed).toEqual({ url: '/api/collectibles/abc?q=private-canary', method: 'PUT', cookie: 'session=private-canary', hop: undefined, body: 'private-body-canary' })
  expect(response.status).toBe(409)
  expect(response.headers.get('cache-control')).toBe('private, no-store')
  expect(response.headers.get('x-response-hop')).toBeNull()
  expect(response.headers.getSetCookie()).toEqual(['a=1; HttpOnly', 'b=2; HttpOnly'])
  expect(await response.text()).toBe('{"error":{"code":"version_conflict"}}')
  expect(console.error).not.toHaveBeenCalled()
})

it('streams a body beyond the old 10 MiB truncation boundary', async () => {
  let bytes = 0
  handler = async (req, res) => {
    for await (const chunk of req) bytes += chunk.length
    res.writeHead(201); res.end('uploaded')
  }
  const body = new Uint8Array(10 * 1024 * 1024 + 4096)
  const response = await proxyAPI(new Request('http://frontend.test/api/images', { method: 'POST', body }))
  expect(response.status).toBe(201)
  expect(await response.text()).toBe('uploaded')
  expect(bytes).toBe(body.length)
})

it('preserves an early upstream 413 instead of turning it into a gateway error', async () => {
  handler = (_req, res) => { res.writeHead(413); res.end('too large') }
  const response = await proxyAPI(new Request('http://frontend.test/api/images', { method: 'POST', body: new Uint8Array(12 * 1024 * 1024) }))
  expect(response.status).toBe(413)
  expect(await response.text()).toBe('too large')
})

it('does not follow upstream redirects', async () => {
  handler = (_req, res) => { res.writeHead(302, { location: origin + '/should-not-be-followed' }); res.end() }
  const response = await proxyAPI(new Request('http://frontend.test/api/collectibles'))
  expect(response.status).toBe(302)
  expect(response.headers.get('location')).toBe(origin + '/should-not-be-followed')
  expect(calls).toBe(1)
})

it('keeps decoded compressed responses consistent with their headers', async () => {
  handler = (_req, res) => {
    const body = gzipSync('private-binary-canary')
    res.writeHead(200, { 'content-encoding': 'gzip', 'content-length': body.length, 'content-type': 'image/jpeg' })
    res.end(body)
  }
  const response = await proxyAPI(new Request('http://frontend.test/api/images/abc'))
  expect(await response.text()).toBe('private-binary-canary')
  expect(response.headers.get('content-encoding')).toBeNull()
  expect(response.headers.get('content-length')).toBeNull()
  expect(response.headers.get('content-type')).toBe('image/jpeg')
})

it.each(['HEAD', 'GET'])('preserves a bodyless %s response', async method => {
  handler = (_req, res) => { res.writeHead(method === 'HEAD' ? 200 : 204); res.end() }
  const response = await proxyAPI(new Request('http://frontend.test/api/images/abc', { method }))
  expect(response.status).toBe(method === 'HEAD' ? 200 : 204)
  expect(await response.text()).toBe('')
})

it('contains connection failures without logging URL, cookie or error content', async () => {
  vi.stubEnv('VAULTORY_BACKEND_ORIGIN', closedOrigin)
  const response = await proxyAPI(new Request('http://frontend.test/api/collectibles?q=private-canary', { headers: { cookie: 'private-cookie-canary' } }))
  expect(response.status).toBe(502)
  expect(await response.json()).toEqual({ error: { code: 'internal_error', message: 'Something went wrong. Please try again.' } })
  expect(console.error).toHaveBeenCalledExactlyOnceWith(JSON.stringify({ event: 'api_proxy_failed' }))
})

it('sanitizes an upstream body-stream failure', async () => {
  handler = (_req, res) => {
    res.writeHead(200); res.write('prefix')
    setTimeout(() => res.destroy(), 30)
  }
  const response = await proxyAPI(new Request('http://frontend.test/api/images/private-canary'))
  expect(response.status).toBe(200)
  await expect(response.text()).rejects.toThrow('API response stream failed')
  expect(console.error).toHaveBeenCalledExactlyOnceWith(JSON.stringify({ event: 'api_proxy_failed' }))
})

it('propagates client cancellation without exposing its reason', async () => {
  const controller = new AbortController()
  controller.abort('private-abort-canary')
  const response = await proxyAPI(new Request('http://frontend.test/api/collectibles', { signal: controller.signal }))
  expect(response.status).toBe(502)
  expect(JSON.stringify(vi.mocked(console.error).mock.calls)).not.toContain('canary')
})

it('uses the configured backend, not the incoming host, and refuses auth fallback', async () => {
  const response = await proxyAPI(new Request('http://attacker.invalid/api//attacker.invalid/resource'))
  expect(await response.text()).toBe('ok')
  expect(calls).toBe(1)
  expect((await proxyAPI(new Request('http://frontend.test/api/auth/sign-in/email'))).status).toBe(404)
  expect(calls).toBe(1)
})

it.each(['headers', 'body'])('bounds an inactive upstream %s without private diagnostics', async phase => {
  const nativeTimeout = globalThis.setTimeout
  vi.spyOn(globalThis, 'setTimeout').mockImplementation((callback, milliseconds, ...args) =>
    nativeTimeout(callback, milliseconds === 60_000 ? 250 : milliseconds, ...args))
  handler = (_req, res) => { if (phase === 'body') { res.writeHead(200); res.write('prefix') } }
  const response = await proxyAPI(new Request('http://frontend.test/api/collectibles?q=private-timeout-canary'))
  if (phase === 'headers') expect(response.status).toBe(502)
  else {
    expect(response.status).toBe(200)
    await expect(response.text()).rejects.toThrow('API response stream failed')
  }
  expect(console.error).toHaveBeenCalledExactlyOnceWith(JSON.stringify({ event: 'api_proxy_failed' }))
})
