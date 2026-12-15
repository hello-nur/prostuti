import { Form, Head, Link } from '@inertiajs/react';
import Flash from '@/components/Flash';
import Logo from '@/components/Logo';

export default function Login({
    devLogin,
    googleLogin,
    phoneLogin,
}: {
    devLogin: boolean;
    googleLogin: boolean;
    phoneLogin: boolean;
}) {
    return (
        <div className="grid min-h-dvh place-items-center px-4">
            <Head title="Sign in · Prostuti" />
            <div className="card w-full max-w-sm p-6">
                <Link href="/">
                    <Logo />
                </Link>
                <h1 className="mt-6 text-xl font-semibold">Sign in</h1>
                <p className="mt-1 text-sm text-mute">It is free. We never post anything for you.</p>

                {phoneLogin && (
                    <Form action="/phone-codes" method="post" className="mt-6 space-y-3">
                        {({ errors, processing }) => (
                            <>
                                <label htmlFor="phone" className="label">
                                    Mobile number
                                </label>
                                <input
                                    id="phone"
                                    name="phone"
                                    type="tel"
                                    inputMode="tel"
                                    autoComplete="tel"
                                    placeholder="01XXXXXXXXX"
                                    className="field"
                                    aria-invalid={!!errors.phone}
                                />
                                {errors.phone && <p className="text-sm text-bad">{errors.phone}</p>}
                                <button className="btn-pri w-full py-3" disabled={processing}>
                                    Send me a code
                                </button>
                            </>
                        )}
                    </Form>
                )}

                {phoneLogin && googleLogin && (
                    <p className="my-5 flex items-center gap-3 text-xs text-mute">
                        <span className="h-px flex-1 bg-line" /> or <span className="h-px flex-1 bg-line" />
                    </p>
                )}

                {!phoneLogin && !googleLogin && !devLogin && (
                    <p className="mt-6 rounded-lg bg-warn-soft p-3 text-sm text-warn">
                        Sign-in is closed for a short while. Please try again later.
                    </p>
                )}

                {googleLogin && (
                    <a href="/auth/google/redirect" className={`btn-soft w-full py-3 ${phoneLogin ? '' : 'mt-6'}`}>
                        <svg viewBox="0 0 48 48" className="size-5" aria-hidden="true">
                            <path
                                fill="#FFC107"
                                d="M43.6 20.5H42V20H24v8h11.3C33.7 32.7 29.2 36 24 36c-6.6 0-12-5.4-12-12s5.4-12 12-12c3.1 0 5.8 1.2 7.9 3.1l5.7-5.7C34 6.1 29.3 4 24 4 12.9 4 4 12.9 4 24s8.9 20 20 20 20-8.9 20-20c0-1.3-.1-2.4-.4-3.5z"
                            />
                            <path
                                fill="#FF3D00"
                                d="m6.3 14.7 6.6 4.8C14.7 15.1 19 12 24 12c3.1 0 5.8 1.2 7.9 3.1l5.7-5.7C34 6.1 29.3 4 24 4 16.3 4 9.7 8.3 6.3 14.7z"
                            />
                            <path
                                fill="#4CAF50"
                                d="M24 44c5.2 0 9.9-2 13.4-5.2l-6.2-5.2C29.2 35.1 26.7 36 24 36c-5.2 0-9.6-3.3-11.3-8l-6.5 5C9.5 39.6 16.2 44 24 44z"
                            />
                            <path
                                fill="#1976D2"
                                d="M43.6 20.5H42V20H24v8h11.3c-.8 2.2-2.2 4.2-4.1 5.6l6.2 5.2C37 39.2 44 34 44 24c0-1.3-.1-2.4-.4-3.5z"
                            />
                        </svg>
                        Continue with Google
                    </a>
                )}

                {devLogin && (
                    <Form action="/dev-login" method="post" className="mt-6 border-t border-dashed border-line pt-5">
                        {({ errors, processing }) => (
                            <div className="space-y-3">
                                <p className="text-xs font-medium text-warn">
                                    Local test sign-in (only on your own computer)
                                </p>
                                <input name="name" placeholder="Name" className="field" />
                                <input name="email" type="email" placeholder="Email" className="field" />
                                {(errors.name || errors.email) && (
                                    <p className="text-sm text-bad">{errors.name ?? errors.email}</p>
                                )}
                                <button className="btn-pri w-full" disabled={processing}>
                                    Sign in for testing
                                </button>
                            </div>
                        )}
                    </Form>
                )}

                <p className="mt-6 text-center text-xs text-mute">
                    Prostuti staff?{' '}
                    <Link href="/staff/login" className="text-pri hover:underline">
                        Sign in with your email and password
                    </Link>
                </p>
            </div>
            <Flash />
        </div>
    );
}
