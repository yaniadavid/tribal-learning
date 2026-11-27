export class ApiError extends Error {
  constructor(public readonly status: number, public readonly code: string, message: string) {
    super(message)
    this.name = 'ApiError'
  }
}

const apiUrl = process.env.NEXT_PUBLIC_API_URL ?? process.env.VITE_API_URL ?? 'http://localhost:8080'

export async function request<T>(path: string, options: RequestInit = {}, accessToken?: string): Promise<T> {
  const headers = new Headers(options.headers)
  headers.set('Content-Type', 'application/json')
  if (accessToken) headers.set('Authorization', `Bearer ${accessToken}`)

  const response = await fetch(`${apiUrl}${path}`, { ...options, headers, cache: 'no-store' })
  if (response.ok) return response.status === 204 ? (undefined as T) : response.json()

  let message = 'No fue posible completar la operación.'
  let code = 'unknown'
  try {
    const body = await response.json()
    message = body.error?.message ?? message
    code = body.error?.code ?? code
  } catch {
    // Keep the friendly fallback when the API does not return JSON.
  }
  throw new ApiError(response.status, code, message)
}