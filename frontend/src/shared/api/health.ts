import { apiGet } from './client';

export interface HealthResponse {
  status: 'ok' | 'degraded';
  db: 'ok' | 'error' | 'not_configured';
}

export function fetchHealth(): Promise<HealthResponse> {
  return apiGet<HealthResponse>('/api/health');
}
