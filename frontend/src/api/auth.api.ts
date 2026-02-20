import { api } from '../lib/axios';
import type { User } from '../types/auth';

export interface LoginPayload {
  email: string;
  password: string;
}

export interface RegisterPayload {
  email: string;
  password: string;
  name?: string;
}

export interface AuthResponseData {
  access_token: string;
  user: User;
}

export async function loginRequest(payload: LoginPayload): Promise<AuthResponseData> {
  const { data } = await api.post<{ data: AuthResponseData }>('/auth/login', payload);
  return data.data;
}

export async function registerRequest(payload: RegisterPayload): Promise<{ user: User }> {
  const { data } = await api.post<{ data: { user: User } }>('/auth/register', payload);
  return data.data;
}

export async function refreshRequest(): Promise<AuthResponseData> {
  const { data } = await api.post<{ data: AuthResponseData }>('/auth/refresh');
  return data.data;
}

export async function logoutRequest(): Promise<void> {
  await api.post('/auth/logout');
}
