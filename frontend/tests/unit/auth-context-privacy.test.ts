// @vitest-environment node
import { inspect } from 'node:util'
import { afterEach, expect, it, vi } from 'vitest'
import { betterAuth } from 'better-auth'
import { memoryAdapter } from 'better-auth/adapters/memory'
import { authDependencyLogger } from '@/lib/dependency-logging'
import { withLogging } from '@/lib/auth-logging'

afterEach(() => vi.restoreAllMocks())

const options = () => ({
  baseURL: 'http://localhost:3000',
  secret: 'fixture-only-not-a-real-secret-for-context-test',
  database: memoryAdapter({}),
})

it('confirms the default context task logger can print a rejected task error', async () => {
  const output = vi.spyOn(console, 'error').mockImplementation(() => {})
  const context = await betterAuth(options()).$context
  await context.runInBackgroundOrAwait(Promise.reject(new Error('private206')))
  expect(inspect(output.mock.calls)).toContain('private206')
})

it('uses the configured safe task logger outside endpoint context', async () => {
  const output = vi.spyOn(console, 'error').mockImplementation(() => {})
  const context = await betterAuth({ ...options(), logger: authDependencyLogger }).$context
  const failure = new Error('private206', { cause: new Error('private206') })
  await expect(context.runInBackgroundOrAwait(Promise.reject(failure))).resolves.toBeUndefined()
  expect(output.mock.calls).toEqual([[JSON.stringify({ event: 'auth_dependency', level: 'error' })]])
  expect(inspect(output.mock.calls)).not.toContain('private206')
})

it('awaits successful tasks without emitting failure diagnostics', async () => {
  const output = vi.spyOn(console, 'error').mockImplementation(() => {})
  const context = await betterAuth({ ...options(), logger: authDependencyLogger }).$context
  let completed = false
  await context.runInBackgroundOrAwait(Promise.resolve().then(() => { completed = true }))
  expect(completed).toBe(true)
  expect(output).not.toHaveBeenCalled()
})

it.each(['throw', 'reject'])('contains a real context initialization %s through the route wrapper', async mode => {
  const output = vi.spyOn(console, 'error').mockImplementation(() => {})
  const info = vi.spyOn(console, 'info').mockImplementation(() => {})
  const failure = new Error('private206', { cause: new Error('private206') })
  const initialize = vi.fn(() => {
    if (mode === 'throw') throw failure
    return Promise.reject(failure)
  })
  const auth = betterAuth({
    ...options(), logger: authDependencyLogger,
    plugins: [{ id: 'initialization-privacy-fixture', init: initialize }],
  })
  const response = await withLogging(request => auth.handler(request))(
    new Request('http://localhost:3000/api/auth/get-session'),
  )
  expect(response.status).toBe(500)
  expect(initialize).toHaveBeenCalledOnce()
  await expect(auth.$context).rejects.toBe(failure)
  expect(await response.json()).toEqual({
    code: 'INTERNAL_SERVER_ERROR', message: 'Something went wrong. Please try again.',
  })
  expect(output.mock.calls).toEqual([[JSON.stringify({ event: 'auth_dependency', level: 'error' })]])
  expect(inspect([...output.mock.calls, ...info.mock.calls])).not.toContain('private206')
})
