// @vitest-environment node
import { afterEach, expect, it, vi } from 'vitest'

vi.mock('@/lib/auth', () => { throw new Error('Invalid base URL: private-initialization-canary') })
afterEach(() => vi.restoreAllMocks())

it.each(['GET', 'POST'] as const)('contains auth initialization failure on %s', async method => {
  const errors = vi.spyOn(console, 'error').mockImplementation(() => {})
  const info = vi.spyOn(console, 'info').mockImplementation(() => {})
  // Importing the route must not initialize the dependency outside its error boundary.
  const route = await import('@/app/api/auth/[...all]/route')
  const response = await route[method](new Request('http://localhost/api/auth/get-session', { method }))
  expect(response.status).toBe(500)
  expect(await response.json()).toEqual({ code: 'INTERNAL_SERVER_ERROR', message: 'Something went wrong. Please try again.' })
  expect(errors).toHaveBeenCalledWith(JSON.stringify({ event: 'auth_dependency', level: 'error' }))
  expect(JSON.stringify([...errors.mock.calls, ...info.mock.calls])).not.toContain('canary')
})
