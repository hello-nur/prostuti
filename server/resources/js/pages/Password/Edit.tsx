import { Form, Head, Link, router } from '@inertiajs/react';
import Flash from '@/components/Flash';
import Logo from '@/components/Logo';

export default function Edit({ hasPassword, mustChange }: { hasPassword: boolean; mustChange: boolean }) {
    return (
        <div className="grid min-h-dvh place-items-center px-4">
            <Head title="Password · Prostuti" />
            <div className="card w-full max-w-sm p-6">
                <Logo />
                <h1 className="mt-6 text-xl font-semibold">
                    {mustChange ? 'Choose your own password' : hasPassword ? 'Change password' : 'Add a password'}
                </h1>
                <p className="mt-1 text-sm text-mute">
                    {mustChange
                        ? 'You signed in with a temporary password. Replace it before you continue.'
                        : 'Use at least 10 characters. Changing it signs you out on your other devices.'}
                </p>
                <Form
                    action="/password"
                    method="put"
                    className="mt-6 space-y-3"
                    resetOnError
                    resetOnSuccess
                    options={{ preserveScroll: true }}
                >
                    {({ errors, processing }) => (
                        <>
                            {hasPassword && (
                                <div>
                                    <label htmlFor="current_password" className="label">
                                        {mustChange ? 'Temporary password' : 'Current password'}
                                    </label>
                                    <input
                                        id="current_password"
                                        name="current_password"
                                        type="password"
                                        autoComplete="current-password"
                                        className="field"
                                        aria-invalid={!!errors.current_password}
                                    />
                                    {errors.current_password && (
                                        <p className="mt-1 text-sm text-bad">{errors.current_password}</p>
                                    )}
                                </div>
                            )}
                            <div>
                                <label htmlFor="password" className="label">
                                    New password
                                </label>
                                <input
                                    id="password"
                                    name="password"
                                    type="password"
                                    autoComplete="new-password"
                                    className="field"
                                    aria-invalid={!!errors.password}
                                />
                                {errors.password && <p className="mt-1 text-sm text-bad">{errors.password}</p>}
                            </div>
                            <div>
                                <label htmlFor="password_confirmation" className="label">
                                    New password again
                                </label>
                                <input
                                    id="password_confirmation"
                                    name="password_confirmation"
                                    type="password"
                                    autoComplete="new-password"
                                    className="field"
                                />
                            </div>
                            <button className="btn-pri w-full py-3" disabled={processing}>
                                Save password
                            </button>
                        </>
                    )}
                </Form>
                <div className="mt-4 flex justify-between text-sm">
                    {mustChange ? <span /> : <Link href="/admin">← Back</Link>}
                    <button type="button" className="text-mute hover:text-bad" onClick={() => router.post('/logout')}>
                        Sign out
                    </button>
                </div>
            </div>
            <Flash />
        </div>
    );
}
