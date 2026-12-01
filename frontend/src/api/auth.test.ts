import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('./client', () => ({
  apiFetch: vi.fn(),
}));

import { apiFetch } from './client';
import {
  healthApi,
  isMfaChallenge,
  loginApi,
  loginMfaApi,
  meApi,
  mfaDisableApi,
  mfaEnableApi,
  mfaSetupApi,
  registerApi,
} from './auth';

const mockedFetch = vi.mocked(apiFetch);

const fakeUser = {
  id: 1,
  email: 'tourist@example.com',
  full_name: 'Aigerim Nurova',
  phone: '+77011234567',
  role: 'tourist',
};

beforeEach(() => {
  mockedFetch.mockReset();
});

describe('auth API client', () => {
  it('TC-16: registerApi sends POST /auth/register with the JSON payload and returns the response', async () => {
    const payload = {
      email: 'tourist@example.com',
      password: 'Secret123',
      full_name: 'Aigerim Nurova',
      phone: '+77011234567',
      role: 'tourist' as const,
    };
    const response = { token: 'jwt-token', user: fakeUser };
    mockedFetch.mockResolvedValueOnce(response);

    const result = await registerApi(payload);

    expect(mockedFetch).toHaveBeenCalledTimes(1);
    expect(mockedFetch).toHaveBeenCalledWith('/auth/register', {
      method: 'POST',
      body: JSON.stringify(payload),
    });
    expect(result).toEqual(response);
  });

  it('TC-17: loginApi sends POST /auth/login with email and password', async () => {
    const payload = { email: 'tourist@example.com', password: 'Secret123' };
    mockedFetch.mockResolvedValueOnce({ token: 'jwt-token', user: fakeUser });

    const result = await loginApi(payload);

    expect(mockedFetch).toHaveBeenCalledWith('/auth/login', {
      method: 'POST',
      body: JSON.stringify(payload),
    });
    expect((result as { token: string }).token).toBe('jwt-token');
  });

  it('TC-18: meApi requests GET /auth/me without a body', async () => {
    mockedFetch.mockResolvedValueOnce(fakeUser);

    const result = await meApi();

    expect(mockedFetch).toHaveBeenCalledWith('/auth/me');
    expect(result).toEqual(fakeUser);
  });

  it('TC-19: healthApi requests /health and returns API and database status', async () => {
    mockedFetch.mockResolvedValueOnce({ status: 'ok', db: 'ok' });

    const result = await healthApi();

    expect(mockedFetch).toHaveBeenCalledWith('/health');
    expect(result).toEqual({ status: 'ok', db: 'ok' });
  });

  it('TC-20: errors from the API layer are not swallowed (invalid credentials)', async () => {
    mockedFetch.mockRejectedValueOnce(new Error('Invalid credentials'));

    await expect(
      loginApi({ email: 'tourist@example.com', password: 'wrong' }),
    ).rejects.toThrow('Invalid credentials');
  });
});

describe('two-factor auth API client', () => {
  it('isMfaChallenge tells a 2FA challenge apart from a normal login response', () => {
    expect(isMfaChallenge({ mfa_required: true, mfa_token: 'm' })).toBe(true);
    expect(isMfaChallenge({ token: 't', user: fakeUser as never })).toBe(false);
  });

  it('loginApi passes a 2FA challenge through unchanged', async () => {
    mockedFetch.mockResolvedValueOnce({ mfa_required: true, mfa_token: 'short-lived' });

    const result = await loginApi({ email: 'tourist@example.com', password: 'Secret123' });

    expect(isMfaChallenge(result)).toBe(true);
    expect((result as { mfa_token: string }).mfa_token).toBe('short-lived');
  });

  it('loginMfaApi sends POST /auth/login/2fa with the mfa token and code', async () => {
    mockedFetch.mockResolvedValueOnce({ token: 'jwt-token', user: fakeUser });

    const result = await loginMfaApi({ mfa_token: 'short-lived', code: '123456' });

    expect(mockedFetch).toHaveBeenCalledWith('/auth/login/2fa', {
      method: 'POST',
      body: JSON.stringify({ mfa_token: 'short-lived', code: '123456' }),
    });
    expect(result.token).toBe('jwt-token');
  });

  it('mfaSetupApi sends POST /auth/2fa/setup without a body', async () => {
    mockedFetch.mockResolvedValueOnce({ secret: 'ABCD', otpauth_url: 'otpauth://totp/x' });

    await mfaSetupApi();

    expect(mockedFetch).toHaveBeenCalledWith('/auth/2fa/setup', { method: 'POST' });
  });

  it('mfaEnableApi sends the first code and returns the recovery codes', async () => {
    mockedFetch.mockResolvedValueOnce({ recovery_codes: ['aaaaa-bbbbb'] });

    const result = await mfaEnableApi('123456');

    expect(mockedFetch).toHaveBeenCalledWith('/auth/2fa/enable', {
      method: 'POST',
      body: JSON.stringify({ code: '123456' }),
    });
    expect(result.recovery_codes).toEqual(['aaaaa-bbbbb']);
  });

  it('mfaDisableApi sends the password and a code', async () => {
    mockedFetch.mockResolvedValueOnce({ status: 'disabled' });

    await mfaDisableApi({ password: 'Secret123', code: '654321' });

    expect(mockedFetch).toHaveBeenCalledWith('/auth/2fa/disable', {
      method: 'POST',
      body: JSON.stringify({ password: 'Secret123', code: '654321' }),
    });
  });
});
