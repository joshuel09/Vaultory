// @vitest-environment node
import { expect, it } from 'vitest'
import { NextRequest } from 'next/server'
import { middleware } from '../../middleware'

it('keeps the vault redirect scoped to the collection route segment', () => {
  for (const path of ['/collection', '/collection/trash']) {
    expect(new URL(middleware(new NextRequest('http://localhost' + path)).headers.get('location') ?? '').pathname).toBe('/sign-in')
  }
  const response = middleware(new NextRequest('http://localhost/collectionish'))
  expect(response.headers.get('location')).toBeNull()
  expect(response.headers.get('content-security-policy')).toContain("'nonce-")
})

it('replaces caller-supplied policy and uses a fresh matching request/response nonce', () => {
  const request = () => new NextRequest('http://localhost/sign-in', { headers: { 'content-security-policy': "script-src 'unsafe-inline'" } })
  const first = middleware(request())
  const policy = first.headers.get('content-security-policy')
  expect(first.headers.get('x-middleware-request-content-security-policy')).toBe(policy)
  expect(policy).not.toContain("script-src 'unsafe-inline'")
  expect(middleware(request()).headers.get('content-security-policy')).not.toBe(policy)
})
