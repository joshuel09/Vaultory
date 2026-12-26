// @vitest-environment node
import { inspect } from 'node:util'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import Gallery from '@/app/collection/page'
import Statistics from '@/app/collection/stats/page'
import Trash from '@/app/collection/trash/page'
import Edit from '@/app/collection/[id]/edit/page'
import { backendJSON, fetchBackend } from '@/lib/server-backend'
import { error as frameworkError } from 'next/dist/build/output/log'

const readCookies = vi.hoisted(() => vi.fn())
vi.mock('next/headers', () => ({ cookies: readCookies }))

const pages = [
  ['gallery', () => Gallery({ searchParams: Promise.resolve({ q: 'private204' }) })],
  ['statistics', () => Statistics()],
  ['trash', () => Trash()],
  ['edit', () => Edit({ params: Promise.resolve({ id: 'fixture-id' }), searchParams: Promise.resolve({}) })],
] as const

beforeEach(() => {
  readCookies.mockReset().mockResolvedValue({ toString: () => 'fixture-cookie' })
  vi.spyOn(console, 'error').mockImplementation(() => {})
})
afterEach(() => { vi.restoreAllMocks(); vi.unstubAllGlobals(); vi.unstubAllEnvs() })

it('confirms native JSON errors can expose response content', async () => {
  const failure = await new Response('private204').json().catch((error: unknown) => error)
  expect(inspect(failure)).toContain('private204')
  frameworkError(failure)
  expect(inspect(vi.mocked(console.error).mock.calls)).toContain('private204')
})

it.each(pages)('contains malformed JSON when rendering %s', async (_name, render) => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('private204')))
  const failure = await render().catch((error: unknown) => error)
  expect(failure).toHaveProperty('message', 'Backend request failed')
  expect(failure).not.toHaveProperty('cause')
  expect(inspect(failure)).not.toContain('private204')
  expect(console.error).toHaveBeenCalledWith(JSON.stringify({ event: 'backend_request_failed' }))
  frameworkError(failure)
  expect(inspect(vi.mocked(console.error).mock.calls)).not.toContain('private204')
})

it.each(pages)('contains transport failures when rendering %s', async (_name, render) => {
  vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('private204', { cause: new Error('private204') })))
  const failure = await render().catch((error: unknown) => error)
  expect(failure).toHaveProperty('message', 'Backend request failed')
  expect(failure).not.toHaveProperty('cause')
  expect(inspect(failure)).not.toContain('private204')
})

it('contains invalid backend configuration before fetch', async () => {
  vi.stubEnv('VAULTORY_BACKEND_ORIGIN', 'private204')
  const fetch = vi.fn()
  vi.stubGlobal('fetch', fetch)
  const failure = await fetchBackend('/api/collectibles', {}).catch((error: unknown) => error)
  expect(failure).toHaveProperty('message', 'Backend request failed')
  expect(failure).not.toHaveProperty('cause')
  expect(inspect(failure)).not.toContain('private204')
  expect(fetch).not.toHaveBeenCalled()
})

it('preserves response status, headers, body and decoded JSON', async () => {
  const response = new Response('private204', { status: 429, headers: { 'retry-after': '60' } })
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(response))
  const actual = await fetchBackend('/api/collectibles', { cache: 'no-store' })
  expect(actual).toBe(response)
  expect(actual.status).toBe(429)
  expect(actual.headers.get('retry-after')).toBe('60')
  expect(await actual.text()).toBe('private204')
  expect(await backendJSON(Response.json({ items: ['private204'] }))).toEqual({ items: ['private204'] })
  expect(console.error).not.toHaveBeenCalled()
})

it.each(pages)('preserves cookies, no-store and successful rendering of %s', async (_name, render) => {
  const fetch = vi.fn().mockResolvedValue(Response.json({ items: [], totalUnfiltered: 0, totalCount: 0, name: 'fixture' }))
  vi.stubGlobal('fetch', fetch)
  expect(await render()).toBeTruthy()
  expect(fetch).toHaveBeenCalledWith(expect.any(URL), {
    headers: { cookie: 'fixture-cookie' }, cache: 'no-store',
  })
  if (_name === 'gallery') expect(fetch.mock.calls[0]?.[0].searchParams.get('q')).toBe('private204')
  expect(console.error).not.toHaveBeenCalled()
})

it.each(pages)('preserves the signed-out redirect for %s', async (_name, render) => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('private204', { status: 401 })))
  const failure = await render().catch((error: unknown) => error)
  expect(failure).toHaveProperty('digest', expect.stringContaining('NEXT_REDIRECT;'))
  expect(console.error).not.toHaveBeenCalled()
})

it('preserves the edit not-found result', async () => {
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('private204', { status: 404 })))
  const failure = await pages[3][1]().catch((error: unknown) => error)
  expect(failure).toHaveProperty('digest', 'NEXT_HTTP_ERROR_FALLBACK;404')
  expect(console.error).not.toHaveBeenCalled()
})

it.each(pages)('preserves framework cookie control-flow exceptions for %s', async (_name, render) => {
  const control = new Error('framework control flow')
  readCookies.mockRejectedValue(control)
  const fetch = vi.fn()
  vi.stubGlobal('fetch', fetch)
  await expect(render()).rejects.toBe(control)
  expect(fetch).not.toHaveBeenCalled()
  expect(console.error).not.toHaveBeenCalled()
})
