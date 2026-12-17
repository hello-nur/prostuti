import { Form, Link } from '@inertiajs/react';
import AuthShell from '@/components/AuthShell';
import { CodeField, PasswordField, SubmitButton } from '@/components/AuthFields';

export default function ResetCode({ phone }: { phone: string }) {
    const local = phone.replace(/^\+88/, '');

    return (
        <AuthShell
            title="New password"
            titleBn="নতুন পাসওয়ার্ড"
            lead={
                <>
                    If <span className="font-semibold text-ink">{local}</span> has an account, we texted it a 6-digit code.
                    Type it with your new password.
                </>
            }
            footer={
                <div className="flex flex-wrap justify-between gap-3">
                    <Link href="/forgot-password" className="font-medium text-pri underline-offset-4 hover:underline">
                        Send a new code
                    </Link>
                    <Link href="/login" className="hover:text-ink">
                        Back to sign in
                    </Link>
                </div>
            }
        >
            <Form action="/forgot-password/code" method="post" className="space-y-5" resetOnError={['password']}>
                {({ errors, processing }) => (
                    <>
                        <CodeField error={errors.code} />
                        <PasswordField
                            name="password"
                            label="New password"
                            autoComplete="new-password"
                            error={errors.password}
                            hint="At least 8 characters."
                        />
                        <SubmitButton processing={processing}>Save and sign in</SubmitButton>
                    </>
                )}
            </Form>
        </AuthShell>
    );
}
