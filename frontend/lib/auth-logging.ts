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
