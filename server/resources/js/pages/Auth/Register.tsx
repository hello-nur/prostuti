import { Form, Link, usePage } from '@inertiajs/react';
import AuthShell from '@/components/AuthShell';
import { GoogleMark, PasswordField, PhoneField, SubmitButton, TextField } from '@/components/AuthFields';
import type { SharedProps } from '@/types';

export default function Register({
    open,
    emailNeeded,
    smsVerify,
    googleLogin,
}: {
    open: boolean;
    emailNeeded: boolean;
    smsVerify: boolean;
    googleLogin: boolean;
}) {
    const { site } = usePage<SharedProps>().props;
    const signIn = (
        <p className="text-base text-ink">
            Already have an account?{' '}
            <Link href="/login" className="font-semibold text-pri underline-offset-4 hover:underline">
                Sign in
            </Link>
        </p>
    );

    if (!open) {
        return (
            <AuthShell title="Create account" titleBn="অ্যাকাউন্ট খুলুন" footer={signIn}>
                <div className="rounded-2xl bg-warn-soft p-5 text-warn">
                    <p className="font-semibold">New accounts are closed for now.</p>
                    <p className="mt-1 text-sm">
                        নতুন অ্যাকাউন্ট খোলা আপাতত বন্ধ। Please try again later
                        {site.support_phone || site.support_email
                            ? `, or contact us at ${site.support_phone || site.support_email}.`
                            : '.'}
                    </p>
                </div>
            </AuthShell>
        );
    }

    return (
        <AuthShell
            title="Create account"
            titleBn="অ্যাকাউন্ট খুলুন"
            lead="Free for every student. You only need your mobile number."
            footer={signIn}
        >
            <Form action="/register" method="post" className="space-y-5" resetOnError={['password']}>
                {({ errors, processing }) => (
                    <>
                        <TextField
                            name="name"
                            label="Your name"
                            autoComplete="name"
                            placeholder="যেমন: Rahim Uddin"
                            error={errors.name}
                            autoFocus
                        />
                        <PhoneField
                            name="phone"
                            label="Mobile number"
                            error={errors.phone}
                            hint={
                                smsVerify
                                    ? 'We will text a 6-digit code to confirm it.'
                                    : 'You will sign in with this number.'
                            }
                        />
                        <TextField
                            name="email"
                            type="email"
                            label={
                                <>Email {!emailNeeded && <span className="font-normal text-mute">(optional)</span>}</>
                            }
                            inputMode="email"
                            autoComplete="email"
                            placeholder="you@example.com"
                            error={errors.email}
                            hint={
                                emailNeeded
                                    ? 'We will send a link to confirm it.'
                                    : 'Handy if you ever forget your password.'
                            }
                        />
                        <PasswordField
                            name="password"
                            label="Choose a password"
                            autoComplete="new-password"
                            error={errors.password}
                            hint="At least 8 characters."
                        />
                        <SubmitButton processing={processing}>Create free account</SubmitButton>
                        <p className="text-xs leading-relaxed text-mute">
                            By creating an account you agree to our{' '}
                            <Link href="/terms" className="underline underline-offset-2 hover:text-ink">
                                Terms
                            </Link>{' '}
                            and{' '}
                            <Link href="/privacy" className="underline underline-offset-2 hover:text-ink">
                                Privacy policy
                            </Link>
                            .
                        </p>
                    </>
                )}
            </Form>

            {googleLogin && (
                <>
                    <p className="my-6 flex items-center gap-3 text-xs font-medium text-mute uppercase">
                        <span className="h-px flex-1 bg-line" /> or <span className="h-px flex-1 bg-line" />
                    </p>
                    <a href="/auth/google/redirect" className="btn-soft w-full py-3">
                        <GoogleMark />
                        Continue with Google
                    </a>
                </>
            )}
        </AuthShell>
    );
}
