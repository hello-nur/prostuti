import { Form, Link } from '@inertiajs/react';
import AuthShell from '@/components/AuthShell';
import { CodeField, FieldError, SubmitButton } from '@/components/AuthFields';

export default function VerifyPhone({ phone }: { phone: string }) {
    const local = phone.replace(/^\+88/, '');

    return (
        <AuthShell
            title="Confirm your number"
            titleBn="নম্বর যাচাই"
            lead={
                <>
                    We texted a 6-digit code to <span className="font-semibold text-ink">{local}</span>. Type it to start
                    studying.
                </>
            }
            footer={
                <Link href="/logout" method="post" as="button" className="hover:text-ink">
                    Wrong number? Sign out
                </Link>
            }
        >
            <Form action="/verify-phone" method="post" className="space-y-5">
                {({ errors, processing }) => (
                    <>
                        <CodeField error={errors.code} />
                        <SubmitButton processing={processing}>Confirm</SubmitButton>
                    </>
                )}
            </Form>
            <Form action="/verify-phone/code" method="post" className="mt-5 text-center">
                {({ errors, processing }) => (
                    <>
                        <button
                            className="text-sm font-medium text-pri underline-offset-4 hover:underline disabled:opacity-50"
                            disabled={processing}
                        >
                            Didn’t get it? Send a new code
                        </button>
                        <FieldError message={errors.code} />
                    </>
                )}
            </Form>
        </AuthShell>
    );
}
