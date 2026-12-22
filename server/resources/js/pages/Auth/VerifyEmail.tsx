import { Form, Link } from '@inertiajs/react';
import AuthShell from '@/components/AuthShell';
import { t } from '@/lib/lang';
import Icon from '@/components/Icon';

export default function VerifyEmail({ email }: { email: string }) {
    return (
        <AuthShell
            title={t('Check your email')}

            lead={
                <>
                    {t('We sent a link to')} <span className="font-semibold text-ink">{email}</span>
                    {t(
                        '. Open it on this device to confirm your email and start studying. The link works for 60 minutes.',
                    )}
                </>
            }
            footer={
                <Link href="/logout" method="post" as="button" className="hover:text-ink">
                    {t('Wrong email? Sign out')}
                </Link>
            }
        >
            <div className="flex items-center gap-4 rounded-2xl border border-line bg-card p-5">
                <span className="grid size-12 shrink-0 place-items-center rounded-full bg-pri-soft text-pri">
                    <Icon name="mail" className="size-6" />
                </span>
                <p className="text-sm text-mute">{t('Can’t find it? Look in your spam or promotions folder.')}</p>
            </div>
            <Form action="/email/verification-notification" method="post" className="mt-5">
                {({ processing }) => (
                    <button className="btn-soft w-full py-3" disabled={processing}>
                        <Icon name="refresh" className="size-4" />
                        {t('Send a new link')}
                    </button>
                )}
            </Form>
        </AuthShell>
    );
}
