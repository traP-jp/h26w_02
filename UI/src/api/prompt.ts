import type { prompt } from '../types/prompt'
import { apiGet, apiPost } from './client'

export async function getPrompts(): Promise<prompt[]> {
  return apiGet<prompt[]>('/prompts')
}

export async function postPrompts(content: string): Promise<prompt[]> {
  return apiPost<prompt[]>('/prompts', { content })
}
