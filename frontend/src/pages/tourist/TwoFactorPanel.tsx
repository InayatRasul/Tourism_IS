import React, { useState } from 'react';
import { Copy, ShieldCheck, ShieldOff } from 'lucide-react';
import { useAuth } from '../../auth/AuthContext';
import { ApiError } from '../../api/client';
import { MfaSetup, mfaDisableApi, mfaEnableApi, mfaSetupApi } from '../../api/auth';

type Step = 'idle' | 'setup' | 'recovery' | 'disable';

const inputClass =
  'mt-1.5 w-full rounded-xl border border-slate-300 px-3.5 py-2 text-sm focus:border-emerald-600 focus:outline-none';
const labelClass = 'block text-xs font-semibold uppercase tracking-wider text-slate-600';

/** Groups the base32 key in blocks of 4 so it is easier to type into an authenticator app. */
export function formatSetupKey(secret: string): string {
  return secret.replace(/(.{4})/g, '$1 ').trim();
}

/**
 * Security section of the profile page: turn TOTP two-factor authentication on or off.
 * The server does all verification; this component only walks the user through the steps.
 */
export const TwoFactorPanel: React.FC = () => {
  const { user, refreshUser } = useAuth();
  const enabled = user?.two_factor_enabled === true;

  const [step, setStep] = useState<Step>('idle');
  const [setup, setSetup] = useState<MfaSetup | null>(null);
  const [code, setCode] = useState('');
  const [password, setPassword] = useState('');
  const [recovery, setRecovery] = useState<string[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  if (!user) return null;

  const fail = (err: unknown) =>
    setError(err instanceof ApiError ? err.message : 'Something went wrong. Please try again.');

  const reset = () => {
    setStep('idle');
    setSetup(null);
    setCode('');
    setPassword('');
    setError(null);
  };

  const startSetup = async () => {
    setError(null);
    setNotice(null);
    setBusy(true);
    try {
      setSetup(await mfaSetupApi());
      setStep('setup');
    } catch (err) {
      fail(err);
    } finally {
      setBusy(false);
    }
  };

  const confirmSetup = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setBusy(true);
    try {
      const res = await mfaEnableApi(code.trim());
      setRecovery(res.recovery_codes);
      setCode('');
      setStep('recovery');
    } catch (err) {
      fail(err);
    } finally {
      setBusy(false);
    }
  };

  const finishRecovery = async () => {
    setRecovery([]);
    setSetup(null);
    try {
      await refreshUser();
      setNotice('Two-factor authentication is now on.');
    } catch {
      setNotice('Two-factor authentication is on. Reload the page to see the new status.');
    }
    setStep('idle');
  };

  const submitDisable = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setBusy(true);
    try {
      await mfaDisableApi({ password, code: code.trim() });
      await refreshUser();
      reset();
      setNotice('Two-factor authentication is now off.');
    } catch (err) {
      fail(err);
    } finally {
      setBusy(false);
    }
  };

  const copyCodes = async () => {
    try {
      await navigator.clipboard.writeText(recovery.join('\n'));
      setNotice('Recovery codes copied.');
    } catch {
      setNotice('Could not copy automatically. Please select and copy the codes by hand.');
    }
  };

  return (
    <section
      aria-label="Two-factor authentication"
      className="space-y-4 rounded-2xl border border-slate-200 bg-white p-6 shadow-sm"
    >
      <div className="flex items-start gap-3">
        {enabled ? (
          <ShieldCheck className="mt-0.5 h-6 w-6 text-emerald-600" />
        ) : (
          <ShieldOff className="mt-0.5 h-6 w-6 text-slate-400" />
        )}
        <div>
          <h2 className="text-base font-bold text-slate-900">Two-factor authentication</h2>
          <p className="text-xs text-slate-500">
            {enabled
              ? 'On. Signing in needs your password and a code from your authenticator app.'
              : 'Off. Add a second step to sign-in with an authenticator app (Google Authenticator, Authy, 1Password…).'}
          </p>
        </div>
      </div>

      {error && (
        <div
          role="alert"
          className="rounded-xl border border-rose-200 bg-rose-50 px-4 py-3 text-sm font-medium text-rose-800"
        >
          {error}
        </div>
      )}
      {notice && step !== 'recovery' && (
        <div
          role="status"
          className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm font-medium text-emerald-800"
        >
          {notice}
        </div>
      )}

      {step === 'idle' && !enabled && (
        <button
          type="button"
          onClick={startSetup}
          disabled={busy}
          className="rounded-xl bg-emerald-600 px-5 py-2.5 text-sm font-semibold text-white hover:bg-emerald-500 disabled:opacity-50"
        >
          {busy ? 'Starting…' : 'Enable two-factor authentication'}
        </button>
      )}

      {step === 'idle' && enabled && (
        <button
          type="button"
          onClick={() => {
            setError(null);
            setNotice(null);
            setStep('disable');
          }}
          className="rounded-xl border border-rose-300 px-5 py-2.5 text-sm font-semibold text-rose-700 hover:bg-rose-50"
        >
          Turn off two-factor authentication
        </button>
      )}

      {step === 'setup' && setup && (
        <form onSubmit={confirmSetup} className="space-y-4">
          <ol className="list-decimal space-y-2 pl-5 text-sm text-slate-700">
            <li>
              In your authenticator app choose <b>Add account</b> → <b>Enter a setup key</b>.
            </li>
            <li>
              Enter this key (account: {user.email}):
              <div
                data-testid="setup-key"
                className="mt-1 select-all rounded-lg bg-slate-100 px-3 py-2 font-mono text-sm tracking-wider text-slate-900"
              >
                {formatSetupKey(setup.secret)}
              </div>
              <a
                href={setup.otpauth_url}
                className="mt-1 inline-block text-xs font-semibold text-emerald-700 hover:underline"
              >
                On your phone? Open in authenticator app
              </a>
            </li>
            <li>Type the 6-digit code the app shows to confirm.</li>
          </ol>
          <div>
            <label htmlFor="mfa-setup-code" className={labelClass}>
              6-digit code
            </label>
            <input
              id="mfa-setup-code"
              type="text"
              required
              inputMode="numeric"
              autoComplete="one-time-code"
              maxLength={7}
              value={code}
              onChange={(e) => setCode(e.target.value)}
              className={inputClass}
            />
          </div>
          <div className="flex gap-3">
            <button
              type="submit"
              disabled={busy}
              className="rounded-xl bg-emerald-600 px-5 py-2.5 text-sm font-semibold text-white hover:bg-emerald-500 disabled:opacity-50"
            >
              {busy ? 'Checking…' : 'Confirm and turn on'}
            </button>
            <button
              type="button"
              onClick={reset}
              className="rounded-xl px-4 py-2.5 text-sm font-semibold text-slate-600 hover:underline"
            >
              Cancel
            </button>
          </div>
        </form>
      )}

      {step === 'recovery' && (
        <div className="space-y-3">
          <div className="rounded-xl border border-amber-200 bg-amber-50 p-3 text-xs text-amber-900">
            <b>Save these recovery codes now.</b> Each works once if you lose your phone. They are
            shown only this one time.
          </div>
          <ul
            data-testid="recovery-codes"
            className="grid grid-cols-2 gap-2 rounded-xl bg-slate-100 p-3 font-mono text-sm text-slate-900"
          >
            {recovery.map((c) => (
              <li key={c}>{c}</li>
            ))}
          </ul>
          {notice && <div className="text-xs font-medium text-emerald-700">{notice}</div>}
          <div className="flex gap-3">
            <button
              type="button"
              onClick={copyCodes}
              className="inline-flex items-center gap-1.5 rounded-xl border border-slate-300 px-4 py-2.5 text-sm font-semibold text-slate-700 hover:bg-slate-50"
            >
              <Copy className="h-4 w-4" /> Copy codes
            </button>
            <button
              type="button"
              onClick={finishRecovery}
              className="rounded-xl bg-emerald-600 px-5 py-2.5 text-sm font-semibold text-white hover:bg-emerald-500"
            >
              I have saved them
            </button>
          </div>
        </div>
      )}

      {step === 'disable' && (
        <form onSubmit={submitDisable} className="space-y-4">
          <p className="text-sm text-slate-700">
            To turn it off, confirm your password and enter a current code (or a recovery code).
          </p>
          <div>
            <label htmlFor="mfa-disable-password" className={labelClass}>
              Password
            </label>
            <input
              id="mfa-disable-password"
              type="password"
              required
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className={inputClass}
            />
          </div>
          <div>
            <label htmlFor="mfa-disable-code" className={labelClass}>
              Code
            </label>
            <input
              id="mfa-disable-code"
              type="text"
              required
              autoComplete="one-time-code"
              maxLength={16}
              value={code}
              onChange={(e) => setCode(e.target.value)}
              className={inputClass}
            />
          </div>
          <div className="flex gap-3">
            <button
              type="submit"
              disabled={busy}
              className="rounded-xl bg-rose-600 px-5 py-2.5 text-sm font-semibold text-white hover:bg-rose-500 disabled:opacity-50"
            >
              {busy ? 'Turning off…' : 'Turn off'}
            </button>
            <button
              type="button"
              onClick={reset}
              className="rounded-xl px-4 py-2.5 text-sm font-semibold text-slate-600 hover:underline"
            >
              Cancel
            </button>
          </div>
        </form>
      )}
    </section>
  );
};
