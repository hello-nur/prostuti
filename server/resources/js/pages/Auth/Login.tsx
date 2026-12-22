import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import AuthShell from '@/components/AuthShell';
import { FieldError, GoogleMark, PasswordField, PhoneField, SubmitButton, TextField } from '@/components/AuthFields';
import Icon from '@/components/Icon';

export default function Login({
    devLogin,
    googleLogin,
    phoneLogin,
    registration,
}: {
    devLogin: boolean;
    googleLogin: boolean;
    phoneLogin: boolean;
    registration: boolean;
}) {
    const [withCode, setWithCode] = useState(false);

    return (
        <AuthShell
            title="Sign in"
            titleBn="সাইন ইন"
            lead="Welcome back. Use the mobile number or email you registered with."
            footer={
                <div className="space-y-3">
                    {registration && (
                        <p className="text-base text-ink">
                            New to Prostuti?{' '}
                            <Link
                                href="/register"
                                className="font-semibold text-pri underline-offset-4 hover:underline"
                            >
                                Create a free account
                            </Link>
                        </p>
                    )}
                    <p>
                        Are you a parent? · আপনি অভিভাবক?{' '}
                        <Link href="/for-parents" className="text-pri underline-offset-4 hover:underline">
                            See how to follow your child
                        </Link>
                    </p>
                    <p>
                        Prostuti staff?{' '}
                        <Link href="/staff/login" className="text-pri underline-offset-4 hover:underline">
                            Staff sign-in
                        </Link>
                    </p>
                </div>
            }
        >
            {withCode ? (
                <Form action="/phone-codes" method="post" className="space-y-5">
                    {({ errors, processing }) => (
                        <>
                            <PhoneField
                                name="phone"
                                label="Mobile number"
                                error={errors.phone}
                                hint="We will text you a 6-digit code."
                                autoFocus
                            />
                            <SubmitButton processing={processing}>Send me a code</SubmitButton>
                            <button
                                type="button"
                                onClick={() => setWithCode(false)}
                                className="w-full text-center text-sm font-medium text-pri underline-offset-4 hover:underline"
                            >
                                Use my password instead
                            </button>
                        </>
                    )}
                </Form>
            ) : (
                <Form action="/login" method="post" className="space-y-5" resetOnError={['password']}>
                    {({ errors, processing }) => (
                        <>
                            <TextField
                                name="login"
                                label="Mobile number or email"
                                autoComplete="username"
                                placeholder="01XXXXXXXXX"
                                error={errors.login}
                                autoFocus
                            />
                            <PasswordField
                                name="password"
                                label="Password"
                                error={errors.password}
                                aside={
                                    <Link
                                        href="/forgot-password"
                                        className="text-sm font-medium text-pri underline-offset-4 hover:underline"
                                    >
                                        Forgot password?
                                    </Link>
                                }
                            />
                            <label className="flex items-center gap-2.5 text-sm text-ink">
                                <input
                                    type="checkbox"
                                    name="remember"
                                    value="1"
                                    defaultChecked
                                    className="size-4 accent-[var(--color-pri)]"
                                />
                                Keep me signed in on this device
                            </label>
                            <SubmitButton processing={processing}>Sign in</SubmitButton>
                        </>
                    )}
                </Form>
            )}

            {(googleLogin || (phoneLogin && !withCode)) && (
                <>
                    <p className="my-6 flex items-center gap-3 text-xs font-medium text-mute uppercase">
                        <span className="h-px flex-1 bg-line" /> or <span className="h-px flex-1 bg-line" />
                    </p>
                    <div className="space-y-3">
                        {googleLogin && (
                            <a href="/auth/google/redirect" className="btn-soft w-full py-3">
                                <GoogleMark />
                                Continue with Google
                            </a>
                        )}
                        {phoneLogin && !withCode && (
                            <button type="button" onClick={() => setWithCode(true)} className="btn-soft w-full py-3">
                                <Icon name="phone" className="size-5" />
                                Sign in with an SMS code
                            </button>
                        )}
                    </div>
                </>
            )}

            {devLogin && (
                <Form
                    action="/dev-login"
                    method="post"
                    className="mt-8 rounded-2xl border border-dashed border-warn/60 p-4"
                >
                    {({ errors, processing }) => (
                        <div className="space-y-3">
                            <p className="text-xs font-semibold text-warn">
                                Local test sign-in (only on your own computer)
                            </p>
                            <input name="name" placeholder="Name" aria-label="Name" className="field" />
                            <input name="email" type="email" placeholder="Email" aria-label="Email" className="field" />
                            <FieldError message={errors.name ?? errors.email} />
                            <button className="btn-soft w-full" disabled={processing}>
                                Sign in for testing
                            </button>
                        </div>
                    )}
                </Form>
            )}
        </AuthShell>
    );
}
