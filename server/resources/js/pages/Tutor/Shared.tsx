import { Link, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import AIText from '@/components/AIText';
import { dateLocale, t } from '@/lib/lang';
import Icon from '@/components/Icon';
import MathText from '@/components/MathText';
import AppLayout from '@/layouts/AppLayout';

interface SharedMessage {
    role: 'user' | 'assistant';
    content: string;
}

export default function Shared({
    token,
    title,
    subject,
    topic,
    sharedBy,
    sharedAt,
    mine,
    messages,
}: {
    token: string;
    title: string;
    subject: string;
    topic: string | null;
    sharedBy: string;
    sharedAt: string | null;
    mine: boolean;
    messages: SharedMessage[];
}) {
    const [saving, setSaving] = useState(false);
    const [printing, setPrinting] = useState(false);

    useEffect(() => {
        if (!printing) return;
        const done = () => setPrinting(false);
        window.addEventListener('afterprint', done);
        const id = window.setTimeout(() => window.print(), 50);
        return () => {
            window.clearTimeout(id);
            window.removeEventListener('afterprint', done);
        };
    }, [printing]);

    const about = [subject || t('General chat'), topic].filter((part) => part && part !== title).join(' · ');

    return (
        <AppLayout title={t('{0} · Shared tutor chat', title)}>
            <div className="mx-auto max-w-3xl">
                <p className="text-sm text-mute">
                    <Icon name="chat" className="mr-1 inline size-4 align-[-3px] text-pri" />
                    {mine ? t('You shared this chat') : t('{0} shared this AI tutor chat with you', sharedBy)}
                    {sharedAt &&
                        ` · ${new Date(sharedAt).toLocaleDateString(dateLocale, { day: 'numeric', month: 'short', year: 'numeric' })}`}
                </p>
                <h1 className="mt-1 text-2xl font-bold break-words">{title}</h1>
                {about && <p className="mt-1 text-sm text-mute">{about}</p>}

                <div className="mt-4 flex flex-wrap gap-2 print:hidden">
                    {mine ? (
                        <Link href="/tutor" className="btn-soft">
                            {t('Back to my chats')}
                        </Link>
                    ) : (
                        <button
                            type="button"
                            className="btn-pri"
                            disabled={saving}
                            onClick={() =>
                                router.post(
                                    `/tutor/shared/${token}/copy`,
                                    {},
                                    { onStart: () => setSaving(true), onFinish: () => setSaving(false) },
                                )
                            }
                        >
                            <Icon name="plus" className="size-4" />
                            {saving ? t('Saving…') : t('Save a copy to my chats')}
                        </button>
                    )}
                    <button
                        type="button"
                        className="btn-soft"
                        disabled={messages.length === 0}
                        onClick={() => setPrinting(true)}
                    >
                        <Icon name="upload" className="size-4 rotate-180" />
                        {t('Save as PDF')}
                    </button>
                </div>
                {mine ? (
                    <p className="mt-2 text-xs text-mute print:hidden">
                        {t('This is how friends see your chat. Stop sharing from the chat’s Share button.')}
                    </p>
                ) : (
                    <p className="mt-2 text-xs text-mute print:hidden">
                        {t(
                            'A copy goes to your own AI tutor chats, so you can keep asking about it. {0} never sees what you ask.',
                            sharedBy,
                        )}
                    </p>
                )}

                <div className="mt-6 space-y-4">
                    {messages.length === 0 && (
                        <p className="card p-6 text-center text-sm text-mute">{t('This chat has no messages yet.')}</p>
                    )}
                    {messages.map((m, i) =>
                        m.role === 'user' ? (
                            <div
                                key={i}
                                className="ml-auto w-fit max-w-[85%] rounded-2xl bg-pri px-4 py-3 text-sm leading-relaxed text-pri-ink print:max-w-full print:border print:border-black print:bg-transparent print:text-black"
                            >
                                <MathText text={m.content} />
                            </div>
                        ) : (
                            <article
                                key={i}
                                className="card max-w-[92%] px-4 py-3 text-sm leading-relaxed print:max-w-full print:break-inside-avoid print:shadow-none"
                            >
                                <AIText text={m.content} />
                            </article>
                        ),
                    )}
                </div>

                <p className="mt-6 hidden border-t border-black pt-2 text-xs print:block">
                    {t('Made with Prostuti. AI answers may contain mistakes — check with your textbook.')}
                </p>
            </div>
        </AppLayout>
    );
}
