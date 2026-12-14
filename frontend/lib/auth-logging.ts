import { authDependencyLogger } from '@/lib/dependency-logging'

/** Only fixed action labels may reach logs; dynamic segments can resemble ordinary words. */
const ACTIONS = new Set([
  'sign-in/email', 'sign-up/email', 'sign-out', 'get-session',
  'verify-email', 'request-password-reset', 'reset-password', 'send-verification-email',
])

export function actionOf(pathname: string): string {
  if (!pathname.startsWith('/api/auth/')) return 'unknown'
  const action = pathname.slice('/api/auth/'.length)
  if (ACTIONS.has(action)) return action
  const parts = action.split('/')
  // These endpoints have one dynamic segment. Never log its spelling, even if all lowercase.
  if (parts.length === 2 && parts[1] && (parts[0] === 'reset-password' || parts[0] === 'callback')) {
    return parts[0]
  }
  return 'unknown'
}

/**
 * Record that an authentication event happened, and nothing about what was in it (FR-028).
 *
 * The path and the status are enough to tell registration from sign-in from a failure from a
 * sign-out, which is what the requirement asks for. The request body is never read here, so a
 * password cannot reach a log by accident — a log that echoes what someone typed is a log that
 * leaks their credentials, and it is the same reasoning the Go service's request logger already
 * follows.
 *
 * The email is not recorded either. It would make the log a list of who has an account here, and
 * a vault is private.
 */
export function withLogging(handler: (request: Request) => Promise<Response>) {
  return async (request: Request): Promise<Response> => {
    const started = Date.now()
    const action = actionOf(new URL(request.url).pathname)
    let response: Response
    try {
      response = await handler(request)
    } catch {
      // Do not give Next.js an Error that may quote private request/database values.
      authDependencyLogger.log('error')
      response = Response.json(
        { code: 'INTERNAL_SERVER_ERROR', message: 'Something went wrong. Please try again.' },
        { status: 500 },
      )
    }
    console.info(
      JSON.stringify({
        event: 'auth',
        action,
        method: request.method,
        status: response.status,
        outcome: response.ok ? 'accepted' : 'refused',
        duration_ms: Date.now() - started,
      }),
    )
    return response
  }
}
