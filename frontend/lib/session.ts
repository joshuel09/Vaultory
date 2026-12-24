import { headers } from 'next/headers'
import { authDependencyLogger } from '@/lib/dependency-logging'

/**
 * The signed-in collector, or null.
 *
 * Read server-side so a page can render the right thing on the first paint rather than flashing a
 * "Sign in" link at somebody who already is. This answers "who is looking at this page" for
 * presentation only — it never decides what a collector may reach. That remains the Go service's
 * job, on every request, and this value is not sent to it.
 */
export async function currentCollector() {
  // Next uses headers() for request/control-flow tracking; preserve those exceptions.
  const requestHeaders = await headers()
  try {
    const { auth } = await import('@/lib/auth')
    const session = await auth.api.getSession({ headers: requestHeaders })
    return session?.user ?? null
  } catch {
    authDependencyLogger.log('error')
    // Do not attach the original cause: framework diagnostics may serialize it.
    throw new Error('Session lookup failed')
  }
}
