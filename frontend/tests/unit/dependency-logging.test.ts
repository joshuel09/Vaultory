import { describe, expect, it, vi } from 'vitest'
import { authDependencyLogger } from '@/lib/dependency-logging'

describe('auth dependency logging', () => {
  it('does not serialize dependency messages or arguments', () => {
    const logged = vi.spyOn(console, 'error').mockImplementation(() => {})
    const invoke = authDependencyLogger.log as (...args: unknown[]) => void
    invoke('error', 'private-canary@example.test', new Error('password-canary'), { token:'token-canary' })
    expect(logged).toHaveBeenCalledWith(JSON.stringify({event:'auth_dependency',level:'error'}))
    expect(JSON.stringify(logged.mock.calls)).not.toContain('canary')
    logged.mockRestore()
  })
  it('does not echo an unknown severity', () => {
    const logged = vi.spyOn(console, 'error').mockImplementation(() => {})
    authDependencyLogger.log('private-canary')
    expect(JSON.stringify(logged.mock.calls)).not.toContain('canary')
    logged.mockRestore()
  })
})
