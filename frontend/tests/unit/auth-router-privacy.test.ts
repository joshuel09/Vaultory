// @vitest-environment node
import { afterEach, expect, it, vi } from 'vitest'
import { betterAuth } from 'better-auth'
import { APIError, createAuthEndpoint } from 'better-auth/api'
import { logger } from '@better-auth/core/env'
import { memoryAdapter } from 'better-auth/adapters/memory'
import { withLogging } from '@/lib/auth-logging'
import { authDependencyLogger } from '@/lib/dependency-logging'

afterEach(() => vi.restoreAllMocks())
it('routes the request-scoped global dependency logger through the configured safe logger', async () => {
  const output = vi.spyOn(console, 'error').mockImplementation(() => {})
  // Negative control: without endpoint context the default logger prints raw text.
  logger.error('outside-context-canary')
  expect(JSON.stringify(output.mock.calls)).toContain('outside-context-canary')
  output.mockClear()
  const auth = betterAuth({
    baseURL: 'http://localhost:3000',
    secret: 'fixture-only-not-a-real-secret-for-router-test',
    database: memoryAdapter({}),
    logger: authDependencyLogger,
    plugins: [{ id: 'privacy-fixture', endpoints: {
      fail: createAuthEndpoint('/privacy-fixture', { method: 'GET' }, async () => {
        logger.error('private-router-canary')
        throw new APIError('INTERNAL_SERVER_ERROR', { message: 'private-router-canary' })
      }),
    } }],
  })
  const response = await auth.handler(new Request('http://localhost:3000/api/auth/privacy-fixture'))
  expect(response.status).toBe(500)
  // Prove this endpoint produced the injected error rather than an unrelated500.
  expect(await response.text()).toContain('private-router-canary')
  expect(output).toHaveBeenCalledWith(JSON.stringify({ event: 'auth_dependency', level: 'error' }))
  expect(JSON.stringify(output.mock.calls)).not.toContain('private-router-canary')
})

it('contains errors from a plugin before endpoint context is established', async () => {
  const output = vi.spyOn(console, 'error').mockImplementation(() => {})
  const auth = betterAuth({
    baseURL: 'http://localhost:3000',
    secret: 'fixture-only-not-a-real-secret-for-router-test',
    database: memoryAdapter({}),
    logger: authDependencyLogger,
    plugins: [{ id: 'early-privacy-fixture', onRequest: async () => {
      throw new APIError('INTERNAL_SERVER_ERROR', { message: 'private-early-router-canary' })
    } }],
  })
  const info = vi.spyOn(console, 'info').mockImplementation(() => {})
  const response = await withLogging(request => auth.handler(request))(new Request('http://localhost:3000/api/auth/get-session'))
  expect(response.status).toBe(500)
  expect(await response.json()).toEqual({ code: 'INTERNAL_SERVER_ERROR', message: 'Something went wrong. Please try again.' })
  expect(JSON.stringify(info.mock.calls)).not.toContain('private-early-router-canary')
  expect(output).toHaveBeenCalled()
  expect(JSON.stringify(output.mock.calls)).not.toContain('private-early-router-canary')
})
