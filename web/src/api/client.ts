import type { APIError } from '../types'

const defaultHeaders: Record<string, string> = {
  'Content-Type': 'application/json',
  'X-Actor-ID': 'operator-local',
  'X-Actor-Name': '本地运营',
  'X-Actor-Role': 'operator',
}

export class RequestError extends Error {
  constructor(public readonly status: number, public readonly detail: APIError) {
    super(detail.message)
  }
}

export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const response = await fetch(path, {
    ...init,
    headers: { ...defaultHeaders, ...(init.headers ?? {}) },
  })
  if (!response.ok) {
    const fallback: APIError = { code: 'HTTP_ERROR', message: '请求失败', field_errors: [], request_id: '' }
    const detail = await response.json().catch(() => fallback) as APIError
    throw new RequestError(response.status, detail)
  }
  return response.json() as Promise<T>
}

export function idempotencyKey(prefix: string): string {
  const random = crypto.getRandomValues(new Uint32Array(2))
  return `${prefix}-${Date.now()}-${random[0].toString(16)}${random[1].toString(16)}`
}
