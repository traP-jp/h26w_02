import { apiGet,apiPost } from './client';
import type { prompt } from '../types/prompt';

export async function getPrompts(): Promise<prompt[]>{
    return apiGet<prompt[]>('/prompts');
}

export async function postPrompts(content: string): Promise<prompt[]>{
    return apiPost<prompt[]>('/prompts', { content });
}