import { apiGet } from './client';

export async function getHealth(): Promise<{ status: string }> {
    return apiGet<{ status: string }>('/health');
}