import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '../../api/client';

const h = vi.hoisted(() => ({
  auth: {} as { user: unknown; refreshUser: ReturnType<typeof vi.fn> },
  api: {
    mfaSetupApi: vi.fn(),
    mfaEnableApi: vi.fn(),
    mfaDisableApi: vi.fn(),
  },
}));

vi.mock('../../auth/AuthContext', () => ({ useAuth: () => h.auth }));
vi.mock('../../api/auth', () => h.api);

import { TwoFactorPanel, formatSetupKey } from './TwoFactorPanel';

const baseUser = { id: 1, email: 'tourist@tis.kz', full_name: 'T', phone: '+77011234567', role: 'tourist' };

beforeEach(() => {
  h.auth = { user: { ...baseUser, two_factor_enabled: false }, refreshUser: vi.fn().mockResolvedValue(undefined) };
  h.api.mfaSetupApi.mockReset();
  h.api.mfaEnableApi.mockReset();
  h.api.mfaDisableApi.mockReset();
});

describe('formatSetupKey', () => {
  it('groups the key in blocks of four', () => {
    expect(formatSetupKey('ABCDEFGHIJKL')).toBe('ABCD EFGH IJKL');
  });
});

describe('TwoFactorPanel', () => {
  it('walks through setup: key, code, recovery codes, done', async () => {
    h.api.mfaSetupApi.mockResolvedValue({ secret: 'ABCDEFGHIJKLMNOP', otpauth_url: 'otpauth://totp/x' });
    h.api.mfaEnableApi.mockResolvedValue({ recovery_codes: ['aaaaa-bbbbb', 'ccccc-ddddd'] });
    const user = userEvent.setup();
    render(<TwoFactorPanel />);

    await user.click(screen.getByRole('button', { name: /enable two-factor/i }));
    expect(await screen.findByTestId('setup-key')).toHaveTextContent('ABCD EFGH IJKL MNOP');

    await user.type(screen.getByLabelText(/6-digit code/i), '123456');
    await user.click(screen.getByRole('button', { name: /confirm and turn on/i }));

    await waitFor(() => expect(h.api.mfaEnableApi).toHaveBeenCalledWith('123456'));
    const codes = await screen.findByTestId('recovery-codes');
    expect(codes).toHaveTextContent('aaaaa-bbbbb');
    expect(codes).toHaveTextContent('ccccc-ddddd');

    await user.click(screen.getByRole('button', { name: /i have saved them/i }));
    await waitFor(() => expect(h.auth.refreshUser).toHaveBeenCalledTimes(1));
    expect(screen.queryByTestId('recovery-codes')).not.toBeInTheDocument();
  });

  it('shows the API error for a wrong confirmation code and stays on the setup step', async () => {
    h.api.mfaSetupApi.mockResolvedValue({ secret: 'ABCDEFGHIJKLMNOP', otpauth_url: 'otpauth://totp/x' });
    h.api.mfaEnableApi.mockRejectedValue(
      new ApiError(401, 'INVALID_MFA_CODE', 'Invalid or already used verification code')
    );
    const user = userEvent.setup();
    render(<TwoFactorPanel />);

    await user.click(screen.getByRole('button', { name: /enable two-factor/i }));
    await user.type(await screen.findByLabelText(/6-digit code/i), '000000');
    await user.click(screen.getByRole('button', { name: /confirm and turn on/i }));

    expect(await screen.findByRole('alert')).toHaveTextContent(/invalid or already used/i);
    expect(screen.queryByTestId('recovery-codes')).not.toBeInTheDocument();
  });

  it('shows the server message when 2FA is not available (501)', async () => {
    h.api.mfaSetupApi.mockRejectedValue(
      new ApiError(501, 'MFA_DISABLED', 'Two-factor authentication is not enabled on this server')
    );
    const user = userEvent.setup();
    render(<TwoFactorPanel />);

    await user.click(screen.getByRole('button', { name: /enable two-factor/i }));

    expect(await screen.findByRole('alert')).toHaveTextContent(/not enabled on this server/i);
  });

  it('turns 2FA off with password and code when it is on', async () => {
    h.auth.user = { ...baseUser, two_factor_enabled: true };
    h.api.mfaDisableApi.mockResolvedValue({ status: 'disabled' });
    const user = userEvent.setup();
    render(<TwoFactorPanel />);

    expect(screen.queryByRole('button', { name: /enable two-factor/i })).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /turn off two-factor/i }));
    await user.type(screen.getByLabelText(/password/i), 'Passw0rd!');
    await user.type(screen.getByLabelText(/^code$/i), '654321');
    await user.click(screen.getByRole('button', { name: /^turn off$/i }));

    await waitFor(() =>
      expect(h.api.mfaDisableApi).toHaveBeenCalledWith({ password: 'Passw0rd!', code: '654321' })
    );
    await waitFor(() => expect(h.auth.refreshUser).toHaveBeenCalled());
  });

  it('renders nothing for a signed-out visitor', () => {
    h.auth.user = null;
    const { container } = render(<TwoFactorPanel />);
    expect(container).toBeEmptyDOMElement();
  });
});
