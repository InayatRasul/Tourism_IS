import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('./client', () => ({
  apiFetch: vi.fn(),
}));

import { apiFetch } from './client';
import { healthApi, loginApi, meApi, registerApi } from './auth';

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
    expect(result.token).toBe('jwt-token');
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
