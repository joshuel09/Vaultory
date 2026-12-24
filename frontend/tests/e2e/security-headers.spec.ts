import { expect, test, type Page } from '@playwright/test'
import { fillWhenReady, firstPhoto, gotoReady } from './support'

/**
 * Feature 015 — security headers, in a real browser.
 *
 * The policy is only proved by a browser enforcing it: a header can be present and still break a
 * page, or be present and allow what it should stop. So every page is loaded with violations
 * collected, and an unmarked inline script is injected into a real response to see it refused.
 *
 * HSTS is not asserted here: it is sent by production builds only, and this suite may run against
 * development. tests/unit/security-headers.test.ts covers that rule.
 */

/** Collect every content-security-policy violation the page reports, from the first byte. */
async function watchViolations(page: Page): Promise<string[]> {
  const seen: string[] = []
  page.on('console', (message) => {
    if (/content security policy/i.test(message.text())) seen.push(message.text())
  })
  await page.addInitScript(() => {
    document.addEventListener('securitypolicyviolation', (event) => {
      console.error(`Content Security Policy violation: ${event.violatedDirective} ${event.blockedURI}`)
    })
  })
  return seen
}

async function register(page: Page) {
  const email = `headers-${Date.now()}-${Math.random().toString(36).slice(2, 8)}@example.test`
  await gotoReady(page, '/register')
  await fillWhenReady(page.getByLabel(/^email/i), email)
  await fillWhenReady(page.getByLabel(/^password/i), 'a-long-enough-password')
  await page.getByRole('button', { name: /create my vault/i }).click()
  await page.waitForURL('**/collection')
  await page.waitForLoadState('networkidle')
}

test.describe('security headers', () => {
  // FR-007, SC-001: every page works with no violation — signed out, then signed in, including
  // adding a collectible with a photograph (previewed from the file) and editing it.
  test('every page loads with no policy violation', async ({ page }) => {
    const violations = await watchViolations(page)

    for (const path of ['/', '/sign-in', '/register', '/forgot-password', '/reset-password', '/verify-email']) {
      await gotoReady(page, path)
    }

    await register(page)
    await gotoReady(page, '/collection/new')
    await fillWhenReady(page.getByLabel(/^name/i), 'Headers Sentinel')
    await page.locator('#collectible-image').setInputFiles(firstPhoto)
    await expect(page.getByRole('img').first()).toBeVisible()
    await page.getByRole('button', { name: /add to my vault/i }).click()
    await expect(page.getByTestId('add-success')).toBeVisible()
    await page.waitForLoadState('networkidle')

    for (const path of ['/collection', '/collection/stats', '/collection/trash']) {
      await gotoReady(page, path)
    }
    await gotoReady(page, '/collection')
    await page.getByTestId('collectible-card').first().getByTestId('edit-collectible').click()
    await page.waitForURL(/\/collection\/[^/]+\/edit/)
    await page.waitForLoadState('networkidle')

    expect(violations, 'the policy refused something a page needs').toEqual([])
  })

  // SC-003: script injected into a page's markup without this response's nonce does not run.
  test('an unmarked inline script is refused', async ({ page }) => {
    const violations = await watchViolations(page)
    await page.route('**/sign-in', async (route) => {
      const response = await route.fetch()
      const body = (await response.text()).replace(
        '</body>',
        '<script>window.__injected = true</script></body>',
      )
      await route.fulfill({ response, body })
    })
    await page.goto('/sign-in')
    await page.waitForLoadState('networkidle')

    expect(await page.evaluate(() => (window as { __injected?: boolean }).__injected)).toBeUndefined()
    expect(violations.join('\n')).toMatch(/script-src/)
    // And the page's own scripts still ran: the form is interactive.
    await fillWhenReady(page.getByLabel(/^email/i), 'still-works@example.test')
  })

  // FR-002, FR-003, SC-002: each kind of response carries the rules; each page load has its own nonce.
  test('every kind of response carries the rules', async ({ page, request }) => {
    const origin = process.env.VAULTORY_BASE_URL ?? 'http://localhost:3000'
    const responses = {
      page: await request.get('/sign-in'),
      'auth endpoint': await request.post('/api/auth/sign-in/email', {
        headers: { Origin: origin },
        data: { email: 'nobody@example.test', password: 'wrong-password-entirely' },
        failOnStatusCode: false,
      }),
      'API through the frontend': await request.get('/api/collectibles', { failOnStatusCode: false }),
    }
    for (const [kind, response] of Object.entries(responses)) {
      const headers = response.headers()
      expect(headers['x-frame-options'], kind).toBe('DENY')
      expect(headers['x-content-type-options'], kind).toBe('nosniff')
      expect(headers['referrer-policy'], kind).toBe('strict-origin-when-cross-origin')
      if (kind !== 'page') expect(headers['content-security-policy'], kind).toBe("default-src 'none'; frame-ancestors 'none'")
    }
    expect(responses['API through the frontend'].headers()['content-security-policy']).toBe(
      "default-src 'none'; frame-ancestors 'none'",
    )

    const nonceOf = async () =>
      /'nonce-([^']+)'/.exec((await page.request.get('/sign-in')).headers()['content-security-policy'] ?? '')?.[1]
    const [a, b] = [await nonceOf(), await nonceOf()]
    expect(a).toBeTruthy()
    expect(a).not.toBe(b)
  })
})
