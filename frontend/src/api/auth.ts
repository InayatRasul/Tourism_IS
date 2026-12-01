import { User, UserRole } from '../types/models';
import { apiFetch } from './client';

export interface AuthResponse {
  token: string;
  user: User;
}

export interface RegisterPayload {
  email: string;
  password: string;
  full_name: string;
  phone: string;
  role: Exclude<UserRole, 'admin'>;
}

export interface LoginPayload {
  email: string;
  password: string;
}

export function registerApi(payload: RegisterPayload): Promise<AuthResponse> {
  return apiFetch<AuthResponse>('/auth/register', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

/** Returned by POST /auth/login instead of a token when the account has 2FA on. */
export interface MfaChallenge {
  mfa_required: true;
  mfa_token: string;
}

export function isMfaChallenge(res: AuthResponse | MfaChallenge): res is MfaChallenge {
  return (res as MfaChallenge).mfa_required === true;
}

export function loginApi(payload: LoginPayload): Promise<AuthResponse | MfaChallenge> {
  return apiFetch<AuthResponse | MfaChallenge>('/auth/login', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

/** Second login step: the short-lived mfa_token plus a 6-digit or recovery code. */
export function loginMfaApi(payload: { mfa_token: string; code: string }): Promise<AuthResponse> {
  return apiFetch<AuthResponse>('/auth/login/2fa', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export interface MfaSetup {
  secret: string;
  otpauth_url: string;
}

export function mfaSetupApi(): Promise<MfaSetup> {
  return apiFetch<MfaSetup>('/auth/2fa/setup', { method: 'POST' });
}

export function mfaEnableApi(code: string): Promise<{ recovery_codes: string[] }> {
  return apiFetch<{ recovery_codes: string[] }>('/auth/2fa/enable', {
    method: 'POST',
    body: JSON.stringify({ code }),
  });
}

export function mfaDisableApi(payload: { password: string; code: string }): Promise<{ status: string }> {
  return apiFetch<{ status: string }>('/auth/2fa/disable', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}

export function meApi(): Promise<User> {
  return apiFetch<User>('/auth/me');
}

export function healthApi(): Promise<{ status: string; db: string }> {
  return apiFetch<{ status: string; db: string }>('/health');
}
