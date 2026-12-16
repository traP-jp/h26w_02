import { apiGet,apiPost } from './client';
import type { joke } from '../types/joke';

export async function getJoke(promptId: number): Promise<joke[]>{
    return apiGet<joke[]>(`/prompts/${promptId}/jokes`);
}

export async function getAllJokes(): Promise<joke[]>{
    return apiGet<joke[]>(`/jokes`);
}

export async function postJokes(promptId: number, content: string): Promise<joke[]>{
    return apiPost<joke[]>(`/prompts/${promptId}/jokes`, { content });
}