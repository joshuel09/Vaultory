import { withLogging } from '@/lib/auth-logging'

/**
 * Better Auth's own routes: sign-up, sign-in, sign-out, session.
 *
 * Deliberately absent from the OpenAPI contract. That contract is the source of truth for the
 * frontend/backend seam, and these do not cross it — they are the frontend talking to itself.
 * Writing them into it would assert that the Go service serves them, which is false.
 */
// Load inside the protected call: dependency initialization errors can quote config values.
async function handle(request: Request): Promise<Response> {
  const { auth } = await import('@/lib/auth')
  return auth.handler(request)
}

export const GET = withLogging(handle)
export const POST = withLogging(handle)
