import type { CallbacksResponse, CallbackResponse, CallbackMapping, StatusResponse } from '../types/api';

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:3000';

export class ApiError extends Error {
  status: number;

  constructor(status: number, message: string) {
    super(message);
    this.status = status;
    this.name = 'ApiError';
  }
}

async function fetchApi<T>(endpoint: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${endpoint}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options?.headers,
    },
  });

  if (!response.ok) {
    const error = await response.text();
    throw new ApiError(response.status, error || response.statusText);
  }

  return response.json();
}

export const api = {
  // Get all callback mappings
  getCallbacks: () => fetchApi<CallbacksResponse>('/api/callbacks'),

  // Create a new callback mapping
  createCallback: (data: CallbackMapping) =>
    fetchApi<CallbackResponse>('/api/callbacks', {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  // Update a callback mapping
  updateCallback: (clientId: string, callbackUrl: string) =>
    fetchApi<CallbackResponse>(`/api/callbacks/${clientId}`, {
      method: 'PUT',
      body: JSON.stringify({ callback_url: callbackUrl }),
    }),

  // Delete a callback mapping
  deleteCallback: (clientId: string) =>
    fetchApi<CallbackResponse>(`/api/callbacks/${clientId}`, {
      method: 'DELETE',
    }),

  // Get system status
  getStatus: () => fetchApi<StatusResponse>('/api/status'),
};
