import { expect, test } from '@playwright/test'
import type { AddCollectibleRequest } from '@/lib/api/types'
import { appOrigin, gotoReady, signIn } from './support'

// Browser-generated source evidence must survive the application proxy. APIRequestContext is
// deliberately left without global source headers so it can test the missing-source refusal.
test('native browser writes pass while raw missing/foreign sources are refused', async ({ page }) => {
  await signIn(page)
  await gotoReady(page, '/collection')
  const payload = {
    submissionKey: `origin-browser-${Date.now()}`,
    name: 'Native origin fixture',
    collectionStatus: 'owned',
  } satisfies AddCollectibleRequest
  const outgoing = page.waitForRequest((request) =>
    request.method() === 'POST' && new URL(request.url()).pathname === '/api/collectibles',
  )
  const status = await page.evaluate(async (body) => {
    const response = await fetch('/api/collectibles', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    })
    await response.text()
    return response.status
  }, payload)
  expect(status).toBe(201)
  const headers = await (await outgoing).allHeaders()
  expect(headers.origin).toBe(appOrigin)
  // Some browsers omit Fetch Metadata; valid Origin is sufficient under the approved policy.
  if (headers['sec-fetch-site'] !== undefined) expect(headers['sec-fetch-site']).toBe('same-origin')

  const sources: Record<string, string>[] = [{}, { Origin: 'https://foreign-origin.example', 'Sec-Fetch-Site': 'same-origin' }]
  for (const source of sources) {
    const response = await page.request.post('/api/collectibles', {
      headers: source,
      data: { ...payload, submissionKey: 'refused-origin-fixture', name: 'Refused origin fixture' },
    })
    expect(response.status()).toBe(403)
    expect(await response.json()).toEqual({
      error: {
        code: 'invalid_origin',
        message: 'This request could not be verified. Refresh the page and try again.',
      },
    })
    expect(response.headers()['cache-control']).toBe('no-store')
  }
  await page.reload()
  await expect(page.getByText(payload.name, { exact: true })).toBeVisible()
  await expect(page.getByText('Refused origin fixture', { exact: true })).toHaveCount(0)
})
