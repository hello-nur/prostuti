import { siteName } from '@/lib/brand';
import { Form, Head, router } from '@inertiajs/react';
import { useState } from 'react';
import Flash from '@/components/Flash';
import Logo from '@/components/Logo';

export default function Challenge() {
    const [recovery, setRecovery] = useState(false);

    return (
        <div className="grid min-h-dvh place-items-center px-4">
            <Head title={`Two-factor code · ${siteName}`} />
            <div className="card w-full max-w-sm p-6">
                <Logo />
                <h1 className="mt-6 text-xl font-semibold">Confirm it is you</h1>
                <p className="mt-1 text-sm text-mute">
                    {recovery
                        ? 'Enter one of your recovery codes.'
                        : 'Enter the 6-digit code from your authenticator app.'}
                </p>
                <Form action="/two-factor/challenge" method="post" className="mt-6 space-y-3">
                    {({ errors, processing }) => (
                        <>
                            {recovery ? (
                                <input
                                    key="recovery"
                                    name="recovery_code"
                                    autoComplete="off"
                                    aria-label="Recovery code"
                                    className="field font-mono"
                                    autoFocus
                                />
                            ) : (
                                <input
                                    key="code"
                                    name="code"
                                    inputMode="numeric"
                                    autoComplete="one-time-code"
                                    maxLength={6}
                                    aria-label="Code"
                                    className="field text-center font-mono text-2xl tracking-[0.5em]"
                                    autoFocus
                                />
                            )}
                            {(errors.code || errors.recovery_code) && (
                                <p className="text-sm text-bad">{errors.code ?? errors.recovery_code}</p>
                            )}
                            <button className="btn-pri w-full py-3" disabled={processing}>
                                Continue
                            </button>
                        </>
                    )}
                </Form>
                <div className="mt-4 flex justify-between text-sm">
                    <button type="button" className="text-pri hover:underline" onClick={() => setRecovery(!recovery)}>
                        {recovery ? 'Use the app code' : 'Use a recovery code'}
                    </button>
                    <button type="button" className="text-mute hover:text-bad" onClick={() => router.post('/logout')}>
                        Sign out
                    </button>
                </div>
            </div>
            <Flash />
        </div>
    );
}
