import { describe, expect, it } from 'vitest'
import { contentSecurityPolicy, newNonce, staticSecurityHeaders } from '@/lib/security-headers'

/** Feature 015, T002. The browser-level checks are in tests/e2e/security-headers.spec.ts. */

function directives(policy: string): Record<string, string> {
  return Object.fromEntries(
    policy.split(';').map((d) => {
      const [name, ...values] = d.trim().split(/\s+/)
      return [name, values.join(' ')]
    }),
  )
}

describe('the page policy', () => {
  const policy = directives(contentSecurityPolicy('abc123'))

  it("runs only this response's scripts — never inline script without the nonce", () => {
    expect(policy['script-src']).toBe(`'self' 'nonce-abc123' 'strict-dynamic'`)
    expect(policy['script-src']).not.toContain('unsafe-inline')
    expect(policy['script-src']).not.toContain('unsafe-eval')
  })

  it('forbids plugins, framing, a moved base and forms elsewhere', () => {
    expect(policy['object-src']).toBe(`'none'`)
    expect(policy['frame-ancestors']).toBe(`'none'`)
    expect(policy['base-uri']).toBe(`'self'`)
    expect(policy['form-action']).toBe(`'self'`)
    expect(policy['default-src']).toBe(`'self'`)
  })

  it('lets an upload be previewed from the file', () => {
    expect(policy['img-src']).toBe(`'self' blob: data:`)
  })

  it('adds only unsafe-eval in development', () => {
    const dev = directives(contentSecurityPolicy('abc123', { dev: true }))
    expect(dev['script-src']).toBe(`'self' 'nonce-abc123' 'strict-dynamic' 'unsafe-eval'`)
    expect({ ...dev, 'script-src': '' }).toEqual({ ...policy, 'script-src': '' })
  })
})

describe('the nonce', () => {
  it('is different every time, and long enough not to guess', () => {
    const seen = new Set(Array.from({ length: 100 }, newNonce))
    expect(seen.size).toBe(100)
    expect(atob(newNonce())).toHaveLength(16)
  })
})

describe('the headers on every response', () => {
  const as = (production: boolean) =>
    Object.fromEntries(staticSecurityHeaders({ production }).map((h) => [h.key, h.value]))

  it('forbid framing and type sniffing, and limit the referrer', () => {
    const headers = as(false)
    expect(headers['X-Frame-Options']).toBe('DENY')
    expect(headers['X-Content-Type-Options']).toBe('nosniff')
    expect(headers['Referrer-Policy']).toBe('strict-origin-when-cross-origin')
  })

  it('require HTTPS for a year in production, and not in development', () => {
    expect(as(true)['Strict-Transport-Security']).toBe('max-age=31536000; includeSubDomains')
    expect(as(false)['Strict-Transport-Security']).toBeUndefined()
  })
})
