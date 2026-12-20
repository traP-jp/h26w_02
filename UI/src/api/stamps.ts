import type { components } from '../types/openapi'
import { apiDelete, apiGet, apiPost } from './client'

export type StampSession = components['schemas']['StampSession']

export function getStampSession() {
  return apiGet<StampSession>('/stamps/session')
}

export function connectStamps() {
  return apiPost<{ url: string }>('/stamps/connect')
}

export function disconnectStamps() {
  return apiDelete('/stamps/session')
}

export function addWStamp(jokeId: string) {
  return apiPost<void>(`/jokes/${encodeURIComponent(jokeId)}/w`)
}
