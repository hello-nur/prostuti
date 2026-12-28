import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import Icon from '@/components/Icon';
import { Field } from '@/components/ProfileParts';
import { t } from '@/lib/lang';
import type { AuthUser } from '@/types';

/** The number a person signs in with. While the site texts codes, a new one is saved after its code is typed in. */
export default function PhoneNumber({
    user,
    hasPassword,
    smsOn,
    waiting,
    action = '/profile/phone',
}: {
    user: AuthUser;
    hasPassword: boolean;
    smsOn: boolean;
    waiting: string;
    /** Where the form goes: staff change their number inside the admin panel. */
    action?: string;
}) {
    const [open, setOpen] = useState(false);
    const form = useForm({ phone: '', current_password: '' });
    const code = useForm({ code: '' });
    const local = (phone: string) => phone.replace(/^\+88/, '');

    return (
        <section className="card p-5 sm:p-6" aria-labelledby="number">
            <h1 id="number" className="text-2xl font-bold">
                {t('Mobile number')}
            </h1>
            <p className="mt-0.5 text-sm text-mute">
                {t('Your number is how you sign in and get back a forgotten password.')}
            </p>
            <p className="mt-4 text-lg font-semibold">
                {user.phone ? local(user.phone) : t('You have no number yet.')}
            </p>

            {waiting ? (
                <form
                    className="mt-4 max-w-sm space-y-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        code.put(action, {
                            preserveScroll: true,
                            onSuccess: () => {
                                code.reset();
                                form.reset();
                                setOpen(false);
                            },
                        });
                    }}
                >
                    <p className="text-sm">{t('We sent a 6-digit code to {0}.', local(waiting))}</p>
                    <Field id="phone-code" label={t('Code from the SMS')} error={code.errors.code}>
                        <input
                            id="phone-code"
                            className="field tracking-widest"
                            inputMode="numeric"
                            autoComplete="one-time-code"
                            maxLength={6}
                            value={code.data.code}
                            onChange={(e) => code.setData('code', e.target.value)}
                        />
                    </Field>
                    <div className="flex flex-wrap gap-2">
                        <button className="btn-pri" disabled={code.processing || code.data.code.length !== 6}>
                            {t('Confirm number')}
                        </button>
                        <button
                            type="button"
                            className="btn-soft"
                            onClick={() => router.delete(action, { preserveScroll: true })}
                        >
                            {t('Use another number')}
                        </button>
                    </div>
                </form>
            ) : open ? (
                <form
                    className="mt-4 max-w-sm space-y-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post(action, {
                            preserveScroll: true,
                            onSuccess: () => {
                                form.reset('current_password');
                                if (!smsOn) setOpen(false);
                            },
                        });
                    }}
                >
                    <Field id="new-phone" label={t('New mobile number')} error={form.errors.phone}>
                        <input
                            id="new-phone"
                            type="tel"
                            inputMode="tel"
                            autoComplete="tel"
                            className="field"
                            placeholder={t('01XXXXXXXXX')}
                            value={form.data.phone}
                            onChange={(e) => form.setData('phone', e.target.value)}
                        />
                    </Field>
                    {hasPassword && (
                        <Field id="phone-password" label={t('Your password')} error={form.errors.current_password}>
                            <input
                                id="phone-password"
                                type="password"
                                autoComplete="current-password"
                                className="field"
                                value={form.data.current_password}
                                onChange={(e) => form.setData('current_password', e.target.value)}
                            />
                        </Field>
                    )}
                    <div className="flex flex-wrap gap-2">
                        <button className="btn-pri" disabled={form.processing || !form.data.phone.trim()}>
                            {smsOn ? t('Send code') : t('Save number')}
                        </button>
                        <button type="button" className="btn-soft" onClick={() => setOpen(false)}>
                            {t('Cancel')}
                        </button>
                    </div>
                </form>
            ) : (
                <button type="button" className="btn-soft mt-3" onClick={() => setOpen(true)}>
                    <Icon name="phone" className="size-4" />
                    {user.phone ? t('Change number') : t('Add a number')}
                </button>
            )}
        </section>
    );
}
