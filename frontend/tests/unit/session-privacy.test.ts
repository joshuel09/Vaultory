// @vitest-environment node
import { afterEach, beforeEach, expect, it, vi } from 'vitest'

const readHeaders = vi.hoisted(() => vi.fn())
vi.mock('next/headers', () => ({ headers: readHeaders }))
beforeEach(() => { vi.resetModules(); readHeaders.mockReset().mockResolvedValue(new Headers()) })
afterEach(() => { vi.restoreAllMocks(); vi.doUnmock('@/lib/auth') })

it.each(['initialization', 'lookup'])('sanitizes session %s failures', async mode => {
  const output = vi.spyOn(console, 'error').mockImplementation(() => {})
  vi.doMock('@/lib/auth', () => {
    if (mode === 'initialization') throw new Error('private-session-canary')
    return { auth: { api: { getSession: async () => { throw new Error('private-session-canary') } } } }
  })
  const { currentCollector } = await import('@/lib/session')
  const failure = await currentCollector().catch((error: unknown) => error)
  expect(failure).toBeInstanceOf(Error)
  expect(failure).toHaveProperty('message', 'Session lookup failed')
  expect(failure).not.toHaveProperty('cause')
  expect(output).toHaveBeenCalledWith(JSON.stringify({ event: 'auth_dependency', level: 'error' }))
  expect(JSON.stringify(output.mock.calls)).not.toContain('canary')
})

it('preserves collector and signed-out results', async () => {
  const lookup = vi.fn().mockResolvedValueOnce({ user: { id: 'fixture' } }).mockResolvedValueOnce(null)
  vi.doMock('@/lib/auth', () => ({ auth: { api: { getSession: lookup } } }))
  const { currentCollector } = await import('@/lib/session')
  expect(await currentCollector()).toEqual({ id: 'fixture' })
  expect(await currentCollector()).toBeNull()
  expect(lookup).toHaveBeenCalledWith({ headers: expect.any(Headers) })
})

it('preserves framework header control-flow exceptions', async () => {
  const control = new Error('framework control flow')
  readHeaders.mockRejectedValue(control)
  vi.doMock('@/lib/auth', () => ({ auth: { api: { getSession: vi.fn() } } }))
  const { currentCollector } = await import('@/lib/session')
  await expect(currentCollector()).rejects.toBe(control)
})
