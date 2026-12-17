import type { prompt,promptResponse,createPostRequest } from '../types/prompt'
import { apiGet, apiPost } from './client'

export async function getPrompt(promptId: string): Promise<promptResponse> {
  return apiGet<promptResponse>(`/prompts/${promptId}`)
}
export async function getPrompts(): Promise<promptResponse> {
  return apiGet<promptResponse>('/prompts')
}

export async function postPrompts(request: createPostRequest): Promise<prompt> {
    const formData = new FormData()
    if(request.body !==undefined){
        formData.append('body',request.body)
    }
    if(request.image !==undefined){
        formData.append('image',request.image)
    }
    if (request.anonymous !== undefined) {
        formData.append('anonymous', String(request.anonymous))
    }
    
    return apiPost<prompt, FormData>('/prompts', formData)
}    