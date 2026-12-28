import { Link, usePage } from '@inertiajs/react';
import LegalText, { legalLook, type LegalPageName, type LegalVersion } from '@/components/LegalText';
import AppLayout from '@/layouts/AppLayout';
import { language, t, type Text } from '@/lib/lang';
import type { SharedProps } from '@/types';

/** The privacy policy or the terms of use, open to everyone. Admins write them in Settings → Privacy policy and terms. */
export default function Legal({ page, text }: { page: LegalPageName; text: LegalVersion }) {
    const { site } = usePage<SharedProps>().props;
    // Until someone writes the Bangla, the whole page stays in English rather than half in each.
    const bangla = language === 'bn' && text.body_bn !== '';
    const say = (words: Text) => (bangla ? t(words) : words);
    const title = say(page === 'privacy' ? 'Privacy policy' : 'Terms of use');
    const updated = new Date(text.updated_at).toLocaleDateString(bangla ? 'bn-BD' : 'en-GB', {
        day: 'numeric',
        month: 'long',
        year: 'numeric',
        timeZone: 'Asia/Dhaka',
    });

    return (
        <AppLayout title={title}>
            <div className="mx-auto max-w-3xl py-4 sm:py-8">
                <article className={`card p-6 sm:p-10 ${legalLook}`}>
                    <h1 className="text-3xl font-bold">{title}</h1>
                    <p className="text-sm text-mute">
                        {say('Last updated')} {updated}
                    </p>
                    <LegalText text={bangla ? text.body_bn : text.body_en} bangla={bangla} />
                    <h2>{say('Contact')}</h2>
                    {site.support_form && (
                        <p>
                            {say('Questions or requests: sign in and write to us.')}{' '}
                            <Link href="/support">{say('Message support')}</Link>
                        </p>
                    )}
                    {site.contact_form && (
                        <p>
                            {say('Without an account, or if you cannot sign in, use the contact form.')}{' '}
                            <Link href="/contact">{say('Contact form')}</Link>
                        </p>
                    )}
                    {site.support_email && (
                        <p>
                            {say('Email')}: <a href={`mailto:${site.support_email}`}>{site.support_email}</a>
                        </p>
                    )}
                    {site.support_phone && (
                        <p>
                            {say('Phone')}: <a href={`tel:${site.support_phone}`}>{site.support_phone}</a>
                        </p>
                    )}
                </article>
            </div>
        </AppLayout>
    );
}
