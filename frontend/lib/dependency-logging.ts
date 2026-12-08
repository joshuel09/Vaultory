/** Dependency messages/arguments may contain database values or credential-bearing links. */
export const authDependencyLogger = {
  level: 'warn' as const,
  log(level: string) {
    const severity = ['debug', 'info', 'warn', 'error'].includes(level) ? level : 'error'
    const line = JSON.stringify({ event: 'auth_dependency', level: severity })
    if (severity === 'error') console.error(line)
    else if (severity === 'warn') console.warn(line)
    else console.info(line)
  },
}
