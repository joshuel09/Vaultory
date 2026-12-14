// @vitest-environment node
import { afterEach, describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { actionOf, withLogging } from '@/lib/auth-logging'

const source = readFileSync(resolve(__dirname, '../../lib/auth-logging.ts'), 'utf8')

/**
 * FR-016, FR-021, SC-007.
 *
 * Recovery events must be recorded, and their contents must not be. This logger was doing the
 * second thing wrong: `/api/auth/reset-password/:token` put the token straight into the log, and a
 * check against the running stack found 45 of them.
 */
describe('the authentication logger', () => {
  it('records the event, never the request body', () => {
    expect(source).toMatch(/event:\s*'auth'/)
    expect(source).toMatch(/status:\s*response\.status/)
    // Reading the body is how a password reaches a log by accident.
    expect(source).not.toMatch(/request\.(?:json|text|formData)\(/)
  })

  it('drops dynamic path segments, so a token cannot become an action', () => {
    expect(actionOf('/api/auth/reset-password/RWDXKO80ywIDmFMemzr2pXCd')).toBe('reset-password')
    expect(actionOf('/api/auth/sign-in/email')).toBe('sign-in/email')
    expect(actionOf('/api/auth/verify-email')).toBe('verify-email')
    expect(actionOf('/api/auth/request-password-reset')).toBe('request-password-reset')
    // A whitelist, so the next dynamic segment somebody adds is dropped without being remembered.
    expect(actionOf('/api/auth/something/AbC123XyZ456')).toBe('unknown')
    expect(actionOf('/api/auth/callback/9f3b2a1c8d7e')).toBe('callback')
  })

  it('does not log lowercase tokens or unknown action text', () => {
    expect(actionOf('/api/auth/reset-password/secret-canary')).toBe('reset-password')
    expect(actionOf('/api/auth/private-canary')).toBe('unknown')
    expect(actionOf('/api/auth/sign-in/email/private-canary')).toBe('unknown')
  })
})


afterEach(() => vi.restoreAllMocks())

it.each(['throw', 'reject'])('contains an unexpected handler %s without exposing it to Next.js or the client', async (mode) => {
  const logged = vi.spyOn(console, 'info').mockImplementation(() => {})
  const errors = vi.spyOn(console, 'error').mockImplementation(() => {})
  const handler = () => {
    const error = new Error('private-password-and-email-canary')
    if (mode === 'throw') throw error
    return Promise.reject(error)
  }
  const response = await withLogging(handler)(new Request('http://localhost/api/auth/reset-password/private-token-canary', { method: 'POST' }))
  expect(response.status).toBe(500)
  expect(errors).toHaveBeenCalledWith(JSON.stringify({ event: 'auth_dependency', level: 'error' }))
  expect(await response.json()).toEqual({ code: 'INTERNAL_SERVER_ERROR', message: 'Something went wrong. Please try again.' })
  expect(JSON.stringify([...logged.mock.calls, ...errors.mock.calls])).not.toContain('canary')
  expect(JSON.parse(logged.mock.calls[0]?.[0] ?? '')).toMatchObject({ event: 'auth', action: 'reset-password', status: 500 })
})

it('preserves a returned auth response including failure status and cookies', async () => {
  const logged = vi.spyOn(console, 'info').mockImplementation(() => {})
  const original = new Response('private-response-canary', { status: 429, headers: { 'set-cookie': 'private-cookie-canary' } })
  const response = await withLogging(async () => original)(new Request('http://localhost/api/auth/sign-in/email', { method: 'POST' }))
  expect(response).toBe(original)
  expect(JSON.parse(logged.mock.calls[0]?.[0] ?? '')).toMatchObject({ status: 429, outcome: 'refused' })
  expect(JSON.stringify(logged.mock.calls)).not.toContain('canary')
})
