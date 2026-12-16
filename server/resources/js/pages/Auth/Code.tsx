import { Form, Link } from '@inertiajs/react';
import AuthShell from '@/components/AuthShell';
import { CodeField, FieldError, SubmitButton } from '@/components/AuthFields';

export default function Code({ phone }: { phone: string }) {
    const local = phone.replace(/^\+88/, '');

    return (
        <AuthShell
            title="Enter the code"
            titleBn="কোড লিখুন"
            lead={
                <>
                    We sent a 6-digit code by SMS to <span className="font-semibold text-ink">{local}</span>.
                </>
            }
            footer={
                <Link href="/login" className="hover:text-ink">
                    Use another number
                </Link>
            }
        >
            <Form action="/login/code" method="post" className="space-y-5">
                {({ errors, processing }) => (
                    <>
                        <CodeField error={errors.code} />
                        <SubmitButton processing={processing}>Sign in</SubmitButton>
                    </>
                )}
            </Form>
            <Form action="/phone-codes" method="post" className="mt-5 text-center">
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="phone" value={local} />
                        <button
                            className="text-sm font-medium text-pri underline-offset-4 hover:underline disabled:opacity-50"
                            disabled={processing}
                        >
                            Didn’t get it? Send a new code
                        </button>
                        <FieldError message={errors.phone} />
                    </>
                )}
            </Form>
        </AuthShell>
    );
}
