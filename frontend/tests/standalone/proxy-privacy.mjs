/** Exercise the built Next server, including routing and framework error output. */
import assert from 'node:assert/strict'
import { Buffer } from 'node:buffer'
import { spawn } from 'node:child_process'
import { once } from 'node:events'
import { createServer } from 'node:http'
import process from 'node:process'
import { setTimeout, clearTimeout } from 'node:timers'
import { setTimeout as delay } from 'node:timers/promises'
import { fileURLToPath, URL } from 'node:url'

const { fetch, AbortSignal } = globalThis
function assertAPIHeaders(response) {
  const expected = {
    'content-security-policy': "default-src 'none'; frame-ancestors 'none'",
    'x-frame-options': 'DENY',
    'x-content-type-options': 'nosniff',
    'referrer-policy': 'strict-origin-when-cross-origin',
    'strict-transport-security': 'max-age=31536000; includeSubDomains',
  }
  for (const [key, value] of Object.entries(expected)) assert.equal(response.headers.get(key), value)
}
const marker = 'private-proxy-canary'
let phase = 'startup'
let output = ''
let overflow = false
let child
let upstreamClosed = false
const upstream = createServer(async (req, res) => {
  try {
    res.setHeader('content-security-policy', "default-src 'none'; frame-ancestors 'none'")
    res.setHeader('x-frame-options', 'DENY')
    res.setHeader('x-content-type-options', 'nosniff')
    res.setHeader('referrer-policy', 'strict-origin-when-cross-origin')
    if (req.url.startsWith('/api/stream')) {
      res.writeHead(200); res.write(marker)
      setTimeout(() => res.destroy(), 50)
    } else if (req.url.startsWith('/api/early')) {
      res.writeHead(413); res.end('refused')
    } else if (req.url.startsWith('/api/large')) {
      let bytes = 0
      for await (const chunk of req) bytes += chunk.length
      res.writeHead(201); res.end(JSON.stringify({ bytes }))
    } else {
      res.setHeader('content-type', 'application/json')
      res.end(JSON.stringify({ url: req.url, cookie: req.headers.cookie }))
    }
  } catch { res.destroy() }
})
const watchdog = setTimeout(() => {
  process.stderr.write('FAIL: standalone proxy test exceeded its 45-second deadline\n')
  child?.kill('SIGKILL')
  upstream.closeAllConnections()
  upstream.close()
  process.exitCode = 1
}, 45_000)

try {
  upstream.listen(0, '127.0.0.1')
  await once(upstream, 'listening')
  const backend = `http://127.0.0.1:${upstream.address().port}`
  const reservation = createServer()
  reservation.listen(0, '127.0.0.1')
  await once(reservation, 'listening')
  const port = reservation.address().port
  await new Promise(resolve => reservation.close(resolve))
  const origin = `http://127.0.0.1:${port}`
  child = spawn(process.execPath, [fileURLToPath(new URL('../../.next/standalone/server.js', import.meta.url))], {
    env: { ...process.env, NODE_ENV: 'production', HOSTNAME: '127.0.0.1', PORT: String(port),
      VAULTORY_BACKEND_ORIGIN: backend, NEXT_TELEMETRY_DISABLED: '1' },
    stdio: ['ignore', 'pipe', 'pipe'],
  })
  const capture = chunk => {
    output += chunk.toString()
    if (output.length > 1024 * 1024) { overflow = true; child.kill('SIGKILL') }
  }
  child.stdout.on('data', capture)
  child.stderr.on('data', capture)
  // Do not print raw process failures: framework diagnostics are the data under test.
  child.on('error', () => { overflow = true })
  let ready = false
  for (let attempt = 0; attempt < 100; attempt++) {
    try {
      const response = await fetch(origin + '/api/probe', { signal: AbortSignal.timeout(1000) })
      if (response.status === 200) { await response.text(); ready = true; break }
    } catch { /* Still starting. */ }
    if (child.exitCode !== null || child.signalCode !== null) break
    await delay(100)
  }
  assert.ok(ready)
  phase = 'file-like HTML404 policy'
  const missing = await fetch(origin + '/missing-security-fixture.svg')
  assert.equal(missing.status, 404)
  assert.match(missing.headers.get('content-security-policy') ?? '', /'nonce-[^']+'/)
  await missing.text()
  phase = 'query and cookie forwarding'
  const normal = await fetch(origin + '/api/probe?q=' + marker, { headers: { cookie: 'session=' + marker } })
  assertAPIHeaders(normal)
  assert.deepEqual(await normal.json(), { url: '/api/probe?q=' + marker, cookie: 'session=' + marker })
  phase = 'large streaming request'
  const bytes = Buffer.alloc(10 * 1024 * 1024 + 4096)
  const large = await fetch(origin + '/api/large', { method: 'POST', body: bytes })
  assert.equal(large.status, 201)
  assert.equal((await large.json()).bytes, bytes.length)
  phase = 'early refusal'
  const refused = await fetch(origin + '/api/early', { method: 'POST', body: Buffer.alloc(12 * 1024 * 1024) })
  assert.equal(refused.status, 413)
  await refused.text()
  phase = 'upstream stream failure'
  const stream = await fetch(origin + '/api/stream?q=' + marker)
  assert.equal(stream.status, 200)
  await assert.rejects(() => stream.text())
  phase = 'upstream outage'
  upstream.closeAllConnections()
  await new Promise(resolve => upstream.close(resolve))
  upstreamClosed = true
  const failure = await fetch(origin + '/api/probe?q=' + marker, { headers: { cookie: 'session=' + marker } })
  assert.equal(failure.status, 502)
  assertAPIHeaders(failure)
  assert.deepEqual(await failure.json(), { error: { code: 'internal_error', message: 'Something went wrong. Please try again.' } })
  phase = 'framework output privacy'
  await delay(100)
  assert.ok(output.includes('api_proxy_failed'))
  assert.ok(!output.includes(marker))
  assert.ok(!overflow)
  process.stdout.write('PASS: built Next proxy routing, streaming, early refusal, disconnect/outage and private-free framework output\n')
} catch {
  process.stderr.write('FAIL: standalone proxy check at ' + phase + '; captured diagnostics withheld\n')
  process.exitCode = 1
} finally {
  clearTimeout(watchdog)
  if (child?.pid && child.exitCode === null && child.signalCode === null) {
    const force = setTimeout(() => child.kill('SIGKILL'), 3000)
    child.kill('SIGTERM')
    try { await once(child, 'exit') } finally { clearTimeout(force) }
  }
  if (!upstreamClosed) {
    upstream.closeAllConnections()
    await new Promise(resolve => upstream.close(resolve))
  }
}
