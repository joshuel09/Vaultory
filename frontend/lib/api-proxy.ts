import type { ErrorResponse } from '@/lib/api/types'

// Hop-by-hop fields describe one connection, not the request/response being forwarded.
function transportHeaders(source: Headers): Headers {
  const headers = new Headers(source)
  const names = ['connection', 'keep-alive', 'proxy-authenticate', 'proxy-authorization',
    'te', 'trailer', 'transfer-encoding', 'upgrade', 'host',
    ...(source.get('connection') ?? '').split(',')]
  for (const name of names) if (name.trim()) headers.delete(name.trim())
  return headers
}

function recordFailure() {
  console.error(JSON.stringify({ event: 'api_proxy_failed' }))
}

/** Transport only: Go owns validation, identity verification and persistence. */
export async function proxyAPI(request: Request): Promise<Response> {
  const incoming = new URL(request.url)
  // Auth belongs to the more-specific Better Auth route, never to Go.
  if (!incoming.pathname.startsWith('/api/') || /^\/api\/auth(?:\/|$)/.test(incoming.pathname)) {
    return new Response(null, { status: 404 })
  }
  const timeout = new AbortController()
  let finished = false
  let idle: ReturnType<typeof setTimeout>
  function touch() {
    if (finished) return
    clearTimeout(idle)
    idle = setTimeout(() => timeout.abort(), 60_000)
    idle.unref()
  }
  function finish() {
    finished = true
    clearTimeout(idle)
  }
  touch()
  try {
    const origin = (process.env.VAULTORY_BACKEND_ORIGIN ?? 'http://127.0.0.1:8080').replace(/\/$/, '')
    // Concatenation keeps even a double-slash path under the configured origin.
    const target = new URL(origin + incoming.pathname + incoming.search)
    const headers = transportHeaders(request.headers)
    headers.set('x-forwarded-host', request.headers.get('host') ?? incoming.host)
    headers.set('accept-encoding', 'identity')
    const init: RequestInit & { duplex: 'half' } = {
      method: request.method,
      headers,
      body: request.method === 'GET' || request.method === 'HEAD' ? undefined : request.body?.pipeThrough(new TransformStream({
        transform(chunk, controller) { touch(); controller.enqueue(chunk) },
      })),
      duplex: 'half',
      redirect: 'manual',
      cache: 'no-store',
      signal: AbortSignal.any([request.signal, timeout.signal]),
    }
    const upstream = await fetch(target, init)
    touch()
    const responseHeaders = transportHeaders(upstream.headers)
    // Node fetch decodes these encodings; forwarding their old length/encoding corrupts the body.
    const encoding = upstream.headers.get('content-encoding')
    if (upstream.body && encoding && encoding.split(',').every(value => ['gzip', 'deflate', 'br'].includes(value.trim().toLowerCase()))) {
      responseHeaders.delete('content-encoding')
      responseHeaders.delete('content-length')
    }
    const reader = upstream.body?.getReader()
    const body = reader ? new ReadableStream<Uint8Array>({
      async pull(controller) {
        try {
          const result = await reader.read()
          if (result.done) { finish(); controller.close() }
          else { touch(); controller.enqueue(result.value) }
        } catch {
          finish()
          recordFailure()
          controller.error(new Error('API response stream failed'))
        }
      },
      async cancel() {
        // A downstream cancellation must not forward its arbitrary reason into diagnostics.
        finish()
        await reader.cancel().catch(() => {})
      },
    }) : null
    if (!reader) finish()
    return new Response(body, { status: upstream.status, statusText: upstream.statusText, headers: responseHeaders })
  } catch {
    finish()
    recordFailure()
    const body: ErrorResponse = { error: { code: 'internal_error', message: 'Something went wrong. Please try again.' } }
    return Response.json(body, { status: 502 })
  }
}
