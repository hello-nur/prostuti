import { Form, Link, router, usePage } from '@inertiajs/react';
import QRCode from 'qrcode';
import { useEffect, useState } from 'react';
import AppLayout from '@/layouts/AppLayout';

export default function Edit({
    enabled,
    required,
    secret,
    url,
}: {
    enabled: boolean;
    required: boolean;
    secret?: string;
    url?: string;
}) {
    const { flash } = usePage();
    const recoveryCodes = Array.isArray(flash.recoveryCodes) ? (flash.recoveryCodes as string[]) : null;
    const [qr, setQr] = useState<string | null>(null);

    useEffect(() => {
        if (url) void QRCode.toDataURL(url, { margin: 1, width: 220 }).then(setQr);
    }, [url]);

    return (
        <AppLayout title="Two-factor sign-in">
            <div className="mx-auto max-w-lg space-y-5">
                <div>
                    <h1 className="text-2xl font-semibold">Two-factor sign-in</h1>
                    <p className="mt-1 text-sm text-mute">
                        Staff accounts can change questions students see. A code from an authenticator app (Google
                        Authenticator, Microsoft Authenticator, Authy) keeps them safe even if someone gets into your
                        Google account or phone number.
                    </p>
                </div>

                {required && !enabled && (
                    <p className="rounded-lg bg-warn-soft p-3 text-sm text-warn">
                        Admins require two-factor sign-in for staff. Set it up to open the admin panel.
                    </p>
                )}

                {recoveryCodes && (
                    <section className="card space-y-3 border-warn p-5">
                        <h2 className="font-semibold">Save your recovery codes</h2>
                        <p className="text-sm text-mute">
                            Each code works once if you lose your phone. Write them down or store them in a password
                            manager. They are shown only now.
                        </p>
                        <ul className="grid grid-cols-2 gap-2 font-mono text-sm">
                            {recoveryCodes.map((c) => (
                                <li key={c} className="rounded bg-bg px-2 py-1">
                                    {c}
                                </li>
                            ))}
                        </ul>
                        <button
                            type="button"
                            className="btn-soft py-2"
                            onClick={() => void navigator.clipboard.writeText(recoveryCodes.join('\n'))}
                        >
                            Copy codes
                        </button>
                    </section>
                )}

                {enabled ? (
                    <section className="card space-y-3 p-5">
                        <p className="font-medium text-ok">✓ Two-factor sign-in is on.</p>
                        <p className="text-sm text-mute">You will be asked for a code once each time you sign in.</p>
                        <div className="flex gap-2">
                            <Link href="/admin" className="btn-pri py-2">
                                Go to admin
                            </Link>
                            {!required && (
                                <button
                                    type="button"
                                    className="btn-bad py-2"
                                    onClick={() => {
                                        if (window.confirm('Turn off two-factor sign-in?'))
                                            router.delete('/two-factor');
                                    }}
                                >
                                    Turn off
                                </button>
                            )}
                        </div>
                    </section>
                ) : (
                    <section className="card space-y-4 p-5">
                        <ol className="list-decimal space-y-1 pl-5 text-sm">
                            <li>Open your authenticator app and add an account.</li>
                            <li>Scan this code, or type the key below.</li>
                            <li>Enter the 6-digit code the app shows.</li>
                        </ol>
                        {qr && (
                            <img
                                src={qr}
                                alt="QR code for your authenticator app"
                                className="size-55 rounded-lg bg-white p-2"
                            />
                        )}
                        {secret && (
                            <p className="text-sm">
                                Key: <code className="rounded bg-bg px-2 py-1 font-mono break-all">{secret}</code>
                            </p>
                        )}
                        <Form action="/two-factor" method="put" className="flex flex-wrap items-start gap-2">
                            {({ errors, processing }) => (
                                <>
                                    <input
                                        name="code"
                                        inputMode="numeric"
                                        autoComplete="one-time-code"
                                        maxLength={6}
                                        placeholder="123456"
                                        aria-label="Code from your app"
                                        className="field w-40 font-mono tracking-widest"
                                    />
                                    <button className="btn-pri" disabled={processing}>
                                        Turn on
                                    </button>
                                    {errors.code && <p className="basis-full text-sm text-bad">{errors.code}</p>}
                                </>
                            )}
                        </Form>
                    </section>
                )}
            </div>
        </AppLayout>
    );
}
