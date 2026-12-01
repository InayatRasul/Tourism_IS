import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '../../api/client';

// LoginPage only talks to the auth context, so the context is replaced by a fake.
const h = vi.hoisted(() => ({
  auth: {} as {
    login: ReturnType<typeof vi.fn>;
    completeMfaLogin: ReturnType<typeof vi.fn>;
  },
}));

vi.mock('../../auth/AuthContext', () => ({
  useAuth: () => h.auth,
  roleDefaultPath: () => '/',
}));

import { LoginPage } from './LoginPage';

const tourist = { id: 1, email: 'tourist@tis.kz', full_name: 'T', phone: '+77011234567', role: 'tourist' };

function renderLogin() {
  return render(
    <MemoryRouter initialEntries={['/login']}>
      <Routes>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/" element={<div>Home Screen</div>} />
      </Routes>
    </MemoryRouter>
  );
}

async function submitPassword(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByPlaceholderText(/tourist@tis.kz or admin/i), 'tourist@tis.kz');
  await user.type(screen.getByPlaceholderText('••••••••'), 'Passw0rd!');
  await user.click(screen.getByRole('button', { name: /^sign in$/i }));
}

beforeEach(() => {
  h.auth = { login: vi.fn(), completeMfaLogin: vi.fn() };
});

describe('LoginPage', () => {
  it('signs in directly when the account has no 2FA', async () => {
    h.auth.login.mockResolvedValue({ status: 'ok', user: tourist });
    const user = userEvent.setup();
    renderLogin();

    await submitPassword(user);

    expect(await screen.findByText('Home Screen')).toBeInTheDocument();
    expect(h.auth.completeMfaLogin).not.toHaveBeenCalled();
  });

  it('asks for the 2FA code after a correct password and then signs in', async () => {
    h.auth.login.mockResolvedValue({ status: 'mfa', mfaToken: 'short-lived' });
    h.auth.completeMfaLogin.mockResolvedValue(tourist);
    const user = userEvent.setup();
    renderLogin();

    await submitPassword(user);

    const codeInput = await screen.findByLabelText(/verification code/i);
    expect(screen.queryByPlaceholderText('••••••••')).not.toBeInTheDocument();
    await user.type(codeInput, '123456');
    await user.click(screen.getByRole('button', { name: /verify and sign in/i }));

    await waitFor(() => expect(h.auth.completeMfaLogin).toHaveBeenCalledWith('short-lived', '123456'));
    expect(await screen.findByText('Home Screen')).toBeInTheDocument();
  });

  it('shows the server message for a wrong code and stays on the code step', async () => {
    h.auth.login.mockResolvedValue({ status: 'mfa', mfaToken: 'short-lived' });
    h.auth.completeMfaLogin.mockRejectedValue(
      new ApiError(401, 'INVALID_MFA_CODE', 'Invalid or already used verification code')
    );
    const user = userEvent.setup();
    renderLogin();

    await submitPassword(user);
    await user.type(await screen.findByLabelText(/verification code/i), '000000');
    await user.click(screen.getByRole('button', { name: /verify and sign in/i }));

    expect(await screen.findByText(/invalid or already used/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/verification code/i)).toBeInTheDocument();
  });

  it('returns to the password step when the 2FA login window has expired', async () => {
    h.auth.login.mockResolvedValue({ status: 'mfa', mfaToken: 'old' });
    h.auth.completeMfaLogin.mockRejectedValue(
      new ApiError(401, 'INVALID_MFA_TOKEN', 'Login session expired. Please sign in again')
    );
    const user = userEvent.setup();
    renderLogin();

    await submitPassword(user);
    await user.type(await screen.findByLabelText(/verification code/i), '123456');
    await user.click(screen.getByRole('button', { name: /verify and sign in/i }));

    expect(await screen.findByText(/login session expired/i)).toBeInTheDocument();
    expect(screen.getByPlaceholderText('••••••••')).toBeInTheDocument();
  });

  it('"Back to password" leaves the code step', async () => {
    h.auth.login.mockResolvedValue({ status: 'mfa', mfaToken: 'short-lived' });
    const user = userEvent.setup();
    renderLogin();

    await submitPassword(user);
    await user.click(await screen.findByRole('button', { name: /back to password/i }));

    expect(screen.getByPlaceholderText('••••••••')).toBeInTheDocument();
    expect(screen.queryByLabelText(/verification code/i)).not.toBeInTheDocument();
  });
});
