/**
 * Security headers (feature 015, issue #101), in one place so the middleware, the configuration and
 * the tests agree on them.
 *
 * Current network resources are same-origin: the API is proxied under /api, and the interface uses
 * system fonts. See specs/015-security-headers/resource-audit.md for measured policy requirements.
 */

/**
 * The page policy. Scripts run only if they carry this response's nonce — the framework marks its
 * own — and 'strict-dynamic' lets those load the chunks they need without listing them. Inline
 * script without the nonce, which is what injected markup would carry, does not run.
 *
 * Styles may be inline for animation delays and chart widths. The original policy also permits
 * blob:/data: images; current photo previews use uploaded, authorized same-origin renditions.
 *
 * Development adds 'unsafe-eval', which the framework's tooling needs, and nothing else.
 */
export function contentSecurityPolicy(nonce: string, { dev = false }: { dev?: boolean } = {}): string {
  const script = [`'self'`, `'nonce-${nonce}'`, `'strict-dynamic'`, ...(dev ? [`'unsafe-eval'`] : [])]
  return [
    `default-src 'self'`,
    `script-src ${script.join(' ')}`,
    `style-src 'self' 'unsafe-inline'`,
    `img-src 'self' blob: data:`,
    `font-src 'self'`,
    `connect-src 'self'`,
    `object-src 'none'`,
    `base-uri 'self'`,
    `form-action 'self'`,
    `frame-ancestors 'none'`,
  ].join('; ')
}

/** A nonce: 16 random bytes, base64 — unpredictable and different on every response (FR-002). */
export function newNonce(): string {
  const bytes = new Uint8Array(16)
  crypto.getRandomValues(bytes)
  return btoa(String.fromCharCode(...bytes))
}

/**
 * The headers every response carries, page or not (FR-003, FR-004).
 *
 * HSTS only in a production build: browsers ignore it over plain HTTP, so sending it from
 * development would claim a protection that is not there. A year, with subdomains.
 */
export function staticSecurityHeaders({ production }: { production: boolean }) {
  return [
    { key: 'X-Frame-Options', value: 'DENY' },
    { key: 'X-Content-Type-Options', value: 'nosniff' },
    { key: 'Referrer-Policy', value: 'strict-origin-when-cross-origin' },
    { key: 'Permissions-Policy', value: 'camera=(), microphone=(), geolocation=(), payment=()' },
    ...(production ? [{ key: 'Strict-Transport-Security', value: 'max-age=31536000; includeSubDomains' }] : []),
  ]
}

/** API responses, including auth and gateway failures, are data rather than pages. */
export const API_CONTENT_SECURITY_POLICY = "default-src 'none'; frame-ancestors 'none'"
