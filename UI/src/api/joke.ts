import type { joke, jokeResponse, createJokeRequest } from '../types/joke'
import { apiGet, apiPost } from './client'

export async function getJoke(promptId: string): Promise<jokeResponse> {
  return apiGet<jokeResponse>(`/prompts/${promptId}/jokes`)
}

export async function getAllJokes(): Promise<jokeResponse> {
  return apiGet<jokeResponse>(`/jokes`)
}

export async function postJoke(
  promptId: string,
  request: createJokeRequest
): Promise<joke> {
  return apiPost<joke, createJokeRequest>(`/prompts/${promptId}/jokes`, request)
}
