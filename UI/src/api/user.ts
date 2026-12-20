import type { components } from '../types/openapi'
import { ApiError, apiGet } from './client'

export async function getMe() {
  try {
    const user = await apiGet<components['schemas']['User']>('/me')
    if (!user?.id) throw new Error('Missing user ID')
    return user
  } catch (e) {
    // /me の導入前の API (404) でも匿名のお題は閲覧できる。
    if (e instanceof ApiError && (e.status === 401 || e.status === 404))
      return null
    throw e
  }
}
