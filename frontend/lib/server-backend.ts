/** Server rendering must not pass backend content or connection details to framework logs. */
function fail(): never {
  console.error(JSON.stringify({ event: 'backend_request_failed' }))
  throw new Error('Backend request failed')
}

export async function fetchBackend(path: string, init: RequestInit): Promise<Response> {
  try {
    const origin = process.env.VAULTORY_BACKEND_ORIGIN ?? 'http://127.0.0.1:8080'
    return await fetch(new URL(path, origin), init)
  } catch {
    fail()
  }
}

export async function backendJSON<T>(response: Response): Promise<T> {
  try {
    return await response.json() as T
  } catch {
    fail()
  }
}
