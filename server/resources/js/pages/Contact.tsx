import { Form, Link, usePage } from '@inertiajs/react';
import { FieldError, SubmitButton, TextField } from '@/components/AuthFields';
import AuthShell from '@/components/AuthShell';
import { t } from '@/lib/lang';
import type { SharedProps } from '@/types';

/** The public contact form, for people who cannot sign in. */
export default function Contact() {
    const { site } = usePage<SharedProps>().props;

    return (
        <AuthShell
            title={t('Contact us')}
            lead={t('Write to us if you have no account or cannot sign in.')}
            footer={
                site.support_form && (
                    <p>
                        {t('Have an account?')}{' '}
                        <Link href="/support" className="font-medium text-pri underline-offset-4 hover:underline">
                            {t('Sign in and message support')}
                        </Link>
                    </p>
                )
            }
        >
            {site.contact_form ? (
                <Form action="/contact" method="post" className="space-y-5" resetOnSuccess>
                    {({ errors, processing }) => (
                        <>
                            <TextField name="name" label={t('Name')} autoComplete="name" error={errors.name} />
                            <TextField
                                name="contact"
                                label={t('Mobile number or email')}
                                placeholder={t('01XXXXXXXXX')}
                                hint={t('We reply to this number or email.')}
                                error={errors.contact}
                            />
                            <div>
                                <label htmlFor="contact-message" className="mb-1.5 block text-sm font-medium text-ink">
                                    {t('Your message')}
                                </label>
                                <textarea
                                    id="contact-message"
                                    name="message"
                                    rows={5}
                                    maxLength={3000}
                                    className="field"
                                    aria-invalid={!!errors.message}
                                />
                                <FieldError message={errors.message} />
                            </div>
                            <input
                                name="website"
                                tabIndex={-1}
                                autoComplete="off"
                                aria-hidden="true"
                                className="hidden"
                            />
                            <SubmitButton processing={processing}>{t('Send message')}</SubmitButton>
                        </>
                    )}
                </Form>
            ) : (
                <p className="card p-5 text-sm text-mute">
                    {t('Support is not taking new messages right now. Please try again later.')}
                </p>
            )}
        </AuthShell>
    );
}
