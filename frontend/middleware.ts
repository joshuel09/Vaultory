import { NextResponse, type NextRequest } from 'next/server'
import { contentSecurityPolicy, newNonce } from '@/lib/security-headers'

/**
 * Two jobs, on every page.
 *
 * 1. The content security policy (feature 015). Each response gets a fresh nonce, set on the
 *    request — which is how the framework finds it and marks its own scripts — and on the
 *    response, which is what the browser enforces. A script without it does not run.
 *
 * 2. Send a signed-out visitor to sign-in rather than into an error (FR-022, feature 004), on vault
 *    pages only. This is a *navigation* decision, not an authorization one. It checks only that a
 *    session cookie is present — it does not verify it, and it must not be mistaken for a guard.
 *    Authorization happens in the Go service, which verifies every session itself and refuses
 *    anything it cannot (FR-025). Somebody who forges a cookie gets past this redirect and straight
 *    into a 401.
 */
const SESSION_COOKIES = ['better-auth.session_token', '__Secure-better-auth.session_token']

export function middleware(request: NextRequest) {
  const { pathname, search } = request.nextUrl

  if (pathname === '/collection' || pathname.startsWith('/collection/')) {
    const signedIn = SESSION_COOKIES.some((name) => request.cookies.has(name))
    if (!signedIn) {
      const url = new URL('/sign-in', request.url)
      url.searchParams.set('next', pathname + search)
      return NextResponse.redirect(url)
    }
  }

  const policy = contentSecurityPolicy(newNonce(), { dev: process.env.NODE_ENV === 'development' })
  const requestHeaders = new Headers(request.headers)
  requestHeaders.set('Content-Security-Policy', policy)
  const response = NextResponse.next({ request: { headers: requestHeaders } })
  response.headers.set('Content-Security-Policy', policy)
  return response
}

export const config = {
  /*
   * Every page — not the API, which is data and has its own headers (the Go service's, and
   * next.config.ts's for Better Auth's routes), and not the framework's static/image routes. File-like public URLs still run
   * here because a missing asset can produce an HTML404 that needs the policy.
   */
  matcher: ['/((?!api(?:/|$)|_next/static(?:/|$)|_next/image(?:/|$)).*)'],
}
