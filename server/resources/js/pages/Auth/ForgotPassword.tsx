import { Form, Link, usePage } from '@inertiajs/react';
import AuthShell from '@/components/AuthShell';
import { t } from '@/lib/lang';
import { SubmitButton, TextField } from '@/components/AuthFields';
import Icon from '@/components/Icon';
import type { SharedProps } from '@/types';

export default function ForgotPassword({ bySMS, byEmail }: { bySMS: boolean; byEmail: boolean }) {
    const { site } = usePage<SharedProps>().props;
    const shown = site.support_phone || site.support_email;
    const back = (
        <div className="space-y-3">
            <Link
                href="/login"
                className="inline-flex items-center gap-1.5 font-medium text-pri underline-offset-4 hover:underline"
            >
                <Icon name="arrow" className="size-4 rotate-180" />
                {t('Back to sign in')}
            </Link>
            {site.contact_form && (
                <p>
                    {t('Can’t sign in?')}{' '}
                    <Link href="/contact" className="font-medium text-pri underline-offset-4 hover:underline">
                        {t('Contact us')}
                    </Link>
                </p>
            )}
        </div>
    );

    if (!bySMS && !byEmail) {
        return (
            <AuthShell title={t('Forgot password')} footer={back}>
                <div className="rounded-2xl border border-line bg-card p-5">
                    <p className="font-semibold">
                        {shown
                            ? t('Ask Prostuti support to reset it.')
                            : t('We cannot reset passwords here right now.')}
                    </p>
                    {shown && (
                        <p className="mt-1 text-sm text-mute">
                            {t('Tell them the mobile number you registered with.')}
                        </p>
                    )}
                    {!shown && site.contact_form && (
                        <p className="mt-1 text-sm text-mute">
                            {t(
                                'Send us a message with the contact form and tell us the mobile number you registered with.',
                            )}
                        </p>
                    )}
                    {!shown && !site.contact_form && site.support_form && (
                        <p className="mt-1 text-sm text-mute">
                            {t('If you are still signed in on another device, message support from there.')}
                        </p>
                    )}
                    {shown && (
                        <ul className="mt-4 space-y-2 text-sm">
                            {site.support_phone && (
                                <li>
                                    <a
                                        href={`tel:${site.support_phone}`}
                                        className="inline-flex items-center gap-2 font-medium text-pri"
                                    >
                                        <Icon name="phone" className="size-4" />
                                        {site.support_phone}
                                    </a>
                                </li>
                            )}
                            {site.support_email && (
                                <li>
                                    <a
                                        href={`mailto:${site.support_email}`}
                                        className="inline-flex items-center gap-2 font-medium text-pri"
                                    >
                                        <Icon name="mail" className="size-4" />
                                        {site.support_email}
                                    </a>
                                </li>
                            )}
                        </ul>
                    )}
                </div>
            </AuthShell>
        );
    }

    const what = bySMS && byEmail ? t('Mobile number or email') : bySMS ? t('Mobile number') : t('Email');
    const lead =
        bySMS && byEmail
            ? t('Enter your mobile number and we will text a code, or your email and we will send a link.')
            : bySMS
              ? t('Enter your mobile number and we will text you a 6-digit code.')
              : t('Enter your email and we will send you a link to choose a new password.');

    return (
        <AuthShell title={t('Forgot password')} lead={lead} footer={back}>
            <Form action="/forgot-password" method="post" className="space-y-5">
                {({ errors, processing }) => (
                    <>
                        <TextField
                            name="login"
                            label={what}
                            autoComplete="username"
                            inputMode={bySMS ? 'text' : 'email'}
                            placeholder={bySMS ? '01XXXXXXXXX' : 'you@example.com'}
                            error={errors.login}
                            autoFocus
                        />
                        <SubmitButton processing={processing}>
                            {bySMS ? t('Send me a code') : t('Send me a link')}
                        </SubmitButton>
                    </>
                )}
            </Form>
        </AuthShell>
    );
}
