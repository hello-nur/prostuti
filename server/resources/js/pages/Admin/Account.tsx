import { Link, useForm, usePage } from '@inertiajs/react';
import Icon from '@/components/Icon';
import PhoneNumber from '@/components/PhoneNumber';
import PictureChoice from '@/components/PictureChoice';
import { Field } from '@/components/ProfileParts';
import AdminLayout from '@/layouts/AdminLayout';
import type { AuthUser, SharedProps } from '@/types';

interface EmailState {
    /** Whether the site sends emails, so the address can be confirmed. */
    on: boolean;
    confirmed: boolean;
    /** The owner's email is set on the server. */
    locked: boolean;
}

function Details({ user, avatars }: { user: AuthUser; avatars: string[] }) {
    const form = useForm({ name: user.name, avatar_icon: user.avatar_icon ?? 'none' });

    return (
        <form
            className="card p-5 sm:p-6"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/admin/account', { preserveScroll: true, onSuccess: () => form.setDefaults() });
            }}
        >
            <h2 className="text-xl font-bold">
                My details <span className="font-normal text-mute">আমার তথ্য</span>
            </h2>
            <PictureChoice
                user={{ ...user, name: form.data.name }}
                avatars={avatars}
                value={form.data.avatar_icon}
                error={form.errors.avatar_icon}
                onChange={(icon) => form.setData('avatar_icon', icon)}
            />
            <div className="mt-5 max-w-sm">
                <Field id="name" label="Your name" error={form.errors.name}>
                    <input
                        id="name"
                        className="field"
                        autoComplete="name"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                    />
                </Field>
            </div>
            <button className="btn-pri mt-4" disabled={form.processing || !form.isDirty || !form.data.name.trim()}>
                Save details
            </button>
        </form>
    );
}

function Email({ user, email }: { user: AuthUser; email: EmailState }) {
    const form = useForm({ email: '', current_password: '' });

    return (
        <section className="card p-5 sm:p-6">
            <h2 className="text-xl font-bold">
                Email <span className="font-normal text-mute">ইমেইল</span>
            </h2>
            <p className="mt-0.5 text-sm text-mute">You sign in to the admin panel with this address.</p>
            <p className="mt-4 text-lg font-semibold break-all">
                {user.email ?? 'You have no email yet.'}{' '}
                {user.email && email.on && !email.confirmed && (
                    <span className="chip bg-warn-soft align-middle text-warn">Not confirmed yet</span>
                )}
            </p>
            {email.locked ? (
                <p className="mt-2 text-sm text-mute">
                    This is the owner’s email. It is set on the server (ADMIN_EMAILS), so it cannot be changed here.
                </p>
            ) : !user.has_password ? (
                <p className="mt-2 text-sm text-mute">Add a password first, then you can change your email.</p>
            ) : (
                <form
                    className="mt-4 max-w-sm space-y-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.put('/admin/account/email', { preserveScroll: true, onSuccess: () => form.reset() });
                    }}
                >
                    <Field id="new-email" label="New email" error={form.errors.email}>
                        <input
                            id="new-email"
                            type="email"
                            autoComplete="email"
                            className="field"
                            value={form.data.email}
                            onChange={(e) => form.setData('email', e.target.value)}
                        />
                    </Field>
                    <Field id="email-password" label="Your password" error={form.errors.current_password}>
                        <input
                            id="email-password"
                            type="password"
                            autoComplete="current-password"
                            className="field"
                            value={form.data.current_password}
                            onChange={(e) => form.setData('current_password', e.target.value)}
                        />
                    </Field>
                    <button className="btn-pri" disabled={form.processing || !form.data.email.trim()}>
                        Change email
                    </button>
                </form>
            )}
        </section>
    );
}

export default function Account({
    avatars,
    smsOn,
    newPhone,
    email,
}: {
    avatars: string[];
    smsOn: boolean;
    newPhone: string;
    email: EmailState;
}) {
    const { auth, loginAs } = usePage<SharedProps>().props;
    const user = auth.user!;

    return (
        <AdminLayout title="My account">
            <h1 className="text-2xl font-bold">
                My account <span className="font-normal text-mute">আমার অ্যাকাউন্ট</span>
            </h1>
            <div className="mt-5 max-w-3xl space-y-5">
                <Details user={user} avatars={avatars} />
                {loginAs ? (
                    <p className="card p-5 text-sm text-mute">
                        Email, phone, password and two-factor stay closed while you are logged in as someone else.
                    </p>
                ) : (
                    <>
                        <Email user={user} email={email} />
                        <PhoneNumber
                            user={user}
                            hasPassword={user.has_password}
                            smsOn={smsOn}
                            waiting={newPhone}
                            action="/admin/account/phone"
                        />
                        <section className="card p-5 sm:p-6">
                            <h2 className="text-xl font-bold">
                                Password and two-factor <span className="font-normal text-mute">পাসওয়ার্ড ও নিরাপত্তা</span>
                            </h2>
                            <div className="mt-3 flex flex-wrap gap-2">
                                <Link href="/password" className="btn-soft">
                                    <Icon name="key" className="size-4" />
                                    {user.has_password ? 'Change password' : 'Add a password'}
                                </Link>
                                <Link href="/two-factor" className="btn-soft">
                                    <Icon name="shield" className="size-4" />
                                    {user.has_two_factor ? 'Two-factor: on' : 'Set up two-factor'}
                                </Link>
                            </div>
                        </section>
                    </>
                )}
            </div>
        </AdminLayout>
    );
}
