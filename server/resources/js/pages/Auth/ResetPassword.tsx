import { Form, Link } from '@inertiajs/react';
import AuthShell from '@/components/AuthShell';
import { PasswordField, SubmitButton, TextField } from '@/components/AuthFields';
import Icon from '@/components/Icon';

export default function ResetPassword({ token, email, expired }: { token: string; email: string; expired: boolean }) {
    const back = (
        <Link
            href="/login"
            className="inline-flex items-center gap-1.5 font-medium text-pri underline-offset-4 hover:underline"
        >
            <Icon name="arrow" className="size-4 rotate-180" />
            Back to sign in
        </Link>
    );

    if (expired) {
        return (
            <AuthShell title="Link expired" titleBn="লিংকের মেয়াদ শেষ" footer={back}>
                <p className="rounded-2xl bg-warn-soft p-5 text-sm text-warn">
                    This link has expired or was already used. Reset links work once, for 60 minutes.
                </p>
                <Link href="/forgot-password" className="btn-pri mt-5 w-full py-3.5 text-base">
                    Send me a new link
                </Link>
            </AuthShell>
        );
    }

    return (
        <AuthShell
            title="New password"
            titleBn="নতুন পাসওয়ার্ড"
            lead="Choose a new password for your account."
            footer={back}
        >
            <Form action="/reset-password" method="post" className="space-y-5" resetOnError={['password']}>
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="token" value={token} />
                        <TextField
                            name="email"
                            type="email"
                            label="Email"
                            autoComplete="username"
                            defaultValue={email}
                            readOnly
                            error={errors.email}
                        />
                        <PasswordField
                            name="password"
                            label="New password"
                            autoComplete="new-password"
                            error={errors.password}
                            hint="At least 8 characters."
                            autoFocus
                        />
                        <SubmitButton processing={processing}>Save and sign in</SubmitButton>
                    </>
                )}
            </Form>
        </AuthShell>
    );
}
