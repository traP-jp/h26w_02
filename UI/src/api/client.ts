const BASE_URL = (import.meta.env.VITE_API_BASE_URL ?? '/api').replace(
  /\/$/,
  ''
)

export function apiUrl(path: string): string {
  return `${BASE_URL}${path.startsWith('/') ? path : `/${path}`}`
}

export class ApiError extends Error {
  readonly status: number
  readonly body: unknown

  constructor(status: number, message: string, body?: unknown) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.body = body
  }
}

type RequestOptions = {
  headers?: HeadersInit
  signal?: AbortSignal
}

async function parseErrorBody(res: Response): Promise<unknown> {
  const contentType = res.headers.get('content-type') ?? ''
  if (contentType.includes('application/json')) {
    return res.json().catch(() => null)
  }
  return res.text().catch(() => '')
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const url = apiUrl(path)

  const headers = new Headers(init.headers)
  if (
    init.body !== undefined &&
    !(init.body instanceof FormData) &&
    !headers.has('Content-Type')
  ) {
    headers.set('Content-Type', 'application/json')
  }

  const res = await fetch(url, {
    ...init,
    headers
  })

  if (!res.ok) {
    const errorBody = await parseErrorBody(res)
    const serverMessage =
      typeof errorBody === 'object' &&
      errorBody !== null &&
      'message' in errorBody
        ? String((errorBody as { message: unknown }).message)
        : `HTTP ${res.status} ${res.statusText}`
    throw new ApiError(res.status, serverMessage, errorBody)
  }

  // 204 No Content などの空レスポンス対応
  if (res.status === 204) {
    return undefined as T
  }

  return res.json() as Promise<T>
}

export function apiGet<T>(path: string, options?: RequestOptions): Promise<T> {
  return request<T>(path, { method: 'GET', ...options })
}

export function apiPost<T, B = unknown>(
  path: string,
  body?: B,
  options?: RequestOptions
): Promise<T> {
  const serializedBody =
    body === undefined
      ? undefined
      : body instanceof FormData
        ? body
        : JSON.stringify(body)

  return request<T>(path, {
    method: 'POST',
    body: serializedBody,
    ...options
  })
}

export function apiPut<T, B = unknown>(
  path: string,
  body?: B,
  options?: RequestOptions
): Promise<T> {
  return request<T>(path, {
    method: 'PUT',
    body: body !== undefined ? JSON.stringify(body) : undefined,
    ...options
  })
}

export function apiDelete<T = void>(
  path: string,
  options?: RequestOptions
): Promise<T> {
  return request<T>(path, { method: 'DELETE', ...options })
}
