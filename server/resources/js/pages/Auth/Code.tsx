import { Form, Head, Link } from '@inertiajs/react';
import Flash from '@/components/Flash';
import Logo from '@/components/Logo';

export default function Code({ phone }: { phone: string }) {
    const local = phone.replace(/^\+88/, '');

    return (
        <div className="grid min-h-dvh place-items-center px-4">
            <Head title="Enter your code · Prostuti" />
            <div className="card w-full max-w-sm p-6">
                <Link href="/">
                    <Logo />
                </Link>
                <h1 className="mt-6 text-xl font-semibold">Enter the code</h1>
                <p className="mt-1 text-sm text-mute">We sent a 6-digit code by SMS to {local}.</p>

                <Form action="/login/code" method="post" className="mt-6 space-y-3">
                    {({ errors, processing }) => (
                        <>
                            <label htmlFor="code" className="label">
                                Code
                            </label>
                            <input
                                id="code"
                                name="code"
                                inputMode="numeric"
                                autoComplete="one-time-code"
                                pattern="[0-9]{6}"
                                maxLength={6}
                                autoFocus
                                className="field text-center font-mono text-2xl tracking-[0.5em]"
                                aria-invalid={!!errors.code}
                            />
                            {errors.code && <p className="text-sm text-bad">{errors.code}</p>}
                            <button className="btn-pri w-full py-3" disabled={processing}>
                                Sign in
                            </button>
                        </>
                    )}
                </Form>

                <Form action="/phone-codes" method="post" className="mt-4 flex items-center justify-between text-sm">
                    {({ errors, processing }) => (
                        <>
                            <input type="hidden" name="phone" value={local} />
                            <button className="text-pri hover:underline" disabled={processing}>
                                Send a new code
                            </button>
                            <Link href="/login" className="text-mute hover:text-ink">
                                Use another number
                            </Link>
                            {errors.phone && <p className="basis-full text-bad">{errors.phone}</p>}
                        </>
                    )}
                </Form>
            </div>
            <Flash />
        </div>
    );
}
