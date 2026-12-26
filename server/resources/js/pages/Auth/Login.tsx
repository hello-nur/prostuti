import { Form, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AuthShell from '@/components/AuthShell';
import { t } from '@/lib/lang';
import { FieldError, GoogleMark, PasswordField, PhoneField, SubmitButton, TextField } from '@/components/AuthFields';
import Icon from '@/components/Icon';
import type { SharedProps } from '@/types';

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
    const { site } = usePage<SharedProps>().props;
    const [withCode, setWithCode] = useState(false);

    return (
        <AuthShell
            title={t('Sign in')}

            lead={t('Welcome back. Use the mobile number or email you registered with.')}
            footer={
                <div className="space-y-3">
                    {site.contact_form && (
                        <p>
                            {t('Can’t sign in?')}{' '}
                            <Link href="/contact" className="font-medium text-pri underline-offset-4 hover:underline">
                                {t('Contact us')}
                            </Link>
                        </p>
                    )}
                    {registration && (
                        <p className="text-base text-ink">
                            {t('New to Prostuti?')}{' '}
                            <Link
                                href="/register"
                                className="font-semibold text-pri underline-offset-4 hover:underline"
                            >
                                {t('Create a free account')}
                            </Link>
                        </p>
                    )}
                    <p>
                        {t('Are you a parent?')}{' '}
                        <Link href="/for-parents" className="text-pri underline-offset-4 hover:underline">
                            {t('See how to follow your child')}
                        </Link>
                    </p>
                    <p>
                        {t('Are you a teacher?')}{' '}
                        <Link href="/for-teachers" className="text-pri underline-offset-4 hover:underline">
                            {t('See the teacher panel')}
                        </Link>
                    </p>
                    <p>
                        {t('Prostuti staff?')}{' '}
                        <Link href="/staff/login" className="text-pri underline-offset-4 hover:underline">
                            {t('Staff sign-in')}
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
                                label={t('Mobile number')}
                                error={errors.phone}
                                hint={t('We will text you a 6-digit code.')}
                                autoFocus
                            />
                            <SubmitButton processing={processing}>{t('Send me a code')}</SubmitButton>
                            <button
                                type="button"
                                onClick={() => setWithCode(false)}
                                className="w-full text-center text-sm font-medium text-pri underline-offset-4 hover:underline"
                            >
                                {t('Use my password instead')}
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
                                label={t('Mobile number or email')}
                                autoComplete="username"
                                placeholder={t('01XXXXXXXXX')}
                                error={errors.login}
                                autoFocus
                            />
                            <PasswordField
                                name="password"
                                label={t('Password')}
                                error={errors.password}
                                aside={
                                    <Link
                                        href="/forgot-password"
                                        className="text-sm font-medium text-pri underline-offset-4 hover:underline"
                                    >
                                        {t('Forgot password?')}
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
                                {t('Keep me signed in on this device')}
                            </label>
                            <SubmitButton processing={processing}>{t('Sign in')}</SubmitButton>
                        </>
                    )}
                </Form>
            )}

            {(googleLogin || (phoneLogin && !withCode)) && (
                <>
                    <p className="my-6 flex items-center gap-3 text-xs font-medium text-mute uppercase">
                        <span className="h-px flex-1 bg-line" /> {t('or')} <span className="h-px flex-1 bg-line" />
                    </p>
                    <div className="space-y-3">
                        {googleLogin && (
                            <a href="/auth/google/redirect" className="btn-soft w-full py-3">
                                <GoogleMark />
                                {t('Continue with Google')}
                            </a>
                        )}
                        {phoneLogin && !withCode && (
                            <button type="button" onClick={() => setWithCode(true)} className="btn-soft w-full py-3">
                                <Icon name="phone" className="size-5" />
                                {t('Sign in with an SMS code')}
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
                                {t('Local test sign-in (only on your own computer)')}
                            </p>
                            <input name="name" placeholder={t('Name')} aria-label={t('Name')} className="field" />
                            <input
                                name="email"
                                type="email"
                                placeholder={t('Email')}
                                aria-label={t('Email')}
                                className="field"
                            />
                            <FieldError message={errors.name ?? errors.email} />
                            <button className="btn-soft w-full" disabled={processing}>
                                {t('Sign in for testing')}
                            </button>
                        </div>
                    )}
                </Form>
            )}
        </AuthShell>
    );
}
