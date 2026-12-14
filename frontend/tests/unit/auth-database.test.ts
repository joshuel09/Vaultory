// @vitest-environment node
import { afterAll, afterEach, expect, it, vi } from 'vitest'
import { authPool } from '@/lib/auth-database'

afterEach(() => vi.restoreAllMocks())
afterAll(() => authPool.end())

it('handles repeated idle pool errors without throwing or logging their private content', () => {
  const logged = vi.spyOn(console, 'error').mockImplementation(() => {})
  const failure = Object.assign(new Error('private-email-canary@example.test'), {
    detail: 'password-canary',
    code: '08006',
  })
  // Use the real Pool/EventEmitter boundary, not a mocked database or logger.
  expect(() => authPool.emit('error', failure)).not.toThrow()
  expect(() => authPool.emit('error', failure)).not.toThrow()
  expect(logged.mock.calls).toEqual([
    [JSON.stringify({ event: 'auth_dependency', level: 'error' })],
    [JSON.stringify({ event: 'auth_dependency', level: 'error' })],
  ])
  expect(JSON.stringify(logged.mock.calls)).not.toContain('canary')
})
