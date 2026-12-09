import { Form, Head, Link } from '@inertiajs/react';
import Flash from '@/components/Flash';
import Logo from '@/components/Logo';

export default function StaffLogin() {
    return (
        <div className="grid min-h-dvh place-items-center px-4">
            <Head title="Staff sign-in · Prostuti" />
            <div className="card w-full max-w-sm p-6">
                <Link href="/">
                    <Logo />
                </Link>
                <h1 className="mt-6 text-xl font-semibold">Staff sign-in</h1>
                <p className="mt-1 text-sm text-mute">For teachers, reviewers and admins. Students sign in here.</p>

                <Form action="/staff/login" method="post" className="mt-6 space-y-3" resetOnError={['password']}>
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label htmlFor="email" className="label">
                                    Email
                                </label>
                                <input
                                    id="email"
                                    name="email"
                                    type="email"
                                    autoComplete="username"
                                    className="field"
                                    aria-invalid={!!errors.email}
                                    autoFocus
                                />
                            </div>
                            <div>
                                <label htmlFor="password" className="label">
                                    Password
                                </label>
                                <input
                                    id="password"
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    className="field"
                                    aria-invalid={!!errors.password}
                                />
                            </div>
                            {(errors.email || errors.password) && (
                                <p className="text-sm text-bad">{errors.email ?? errors.password}</p>
                            )}
                            <label className="flex items-center gap-2 text-sm">
                                <input
                                    type="checkbox"
                                    name="remember"
                                    value="1"
                                    className="accent-[var(--color-pri)]"
                                />
                                Keep me signed in on this computer
                            </label>
                            <button className="btn-pri w-full py-3" disabled={processing}>
                                Sign in
                            </button>
                        </>
                    )}
                </Form>
                <p className="mt-4 text-xs text-mute">
                    Forgot your password? Ask a Prostuti admin for a temporary one.
                </p>
                <p className="mt-4 text-center text-sm">
                    <Link href="/login" className="text-pri hover:underline">
                        ← Student sign-in
                    </Link>
                </p>
            </div>
            <Flash />
        </div>
    );
}
