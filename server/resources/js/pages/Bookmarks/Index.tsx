import { router } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { printAll } from '@/components/printAll';
import HelpLink from '@/components/HelpLink';
import { useState } from 'react';
import StudyCardView from '@/components/StudyCardView';
import { t } from '@/lib/lang';
import EmptyState from '@/components/EmptyState';
import AppLayout from '@/layouts/AppLayout';
import type { Paginated, StudyCard } from '@/types';

type Saved = StudyCard & { note: string | null };

export default function Index({ bookmarks }: { bookmarks: Paginated<Saved> }) {
    return (
        <AppLayout title={t('Saved questions')}>
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="flex items-center gap-1 text-2xl font-bold">
                        {t('Saved questions')}
                        <HelpLink article="saving-questions" />
                    </h1>
                    <p className="mt-1 text-sm text-mute">
                        {t('{0} saved. Add a note to remember why, then print them for revision.', bookmarks.total)}
                    </p>
                </div>
                {bookmarks.data.length > 0 && (
                    <button className="btn-soft py-2 print:hidden" onClick={() => printAll(bookmarks)}>
                        {t('Print or save as PDF')}
                    </button>
                )}
            </div>

            {bookmarks.data.length === 0 ? (
                <EmptyState
                    icon="bookmark"
                    text={t('Nothing saved yet. Tap ☆ Save on any question to keep it here.')}
                    href="/dashboard#subjects"
                    action={t('Practise a chapter')}
                />
            ) : (
                <div className="mt-6 space-y-4">
                    {bookmarks.data.map((b, i) => (
                        <StudyCardView key={b.id} card={b} number={(bookmarks.current_page - 1) * 20 + i + 1}>
                            <Note id={b.bookmark_id!} note={b.note} />
                        </StudyCardView>
                    ))}
                </div>
            )}
            <Pager page={bookmarks} />
        </AppLayout>
    );
}

function Note({ id, note }: { id: number; note: string | null }) {
    const [editing, setEditing] = useState(false);
    const [text, setText] = useState(note ?? '');

    if (!editing) {
        return (
            <span className="flex min-w-0 flex-1 items-center gap-2 text-sm">
                {note && <span className="truncate text-mute">📝 {note}</span>}
                <button
                    type="button"
                    className="text-pri hover:underline print:hidden"
                    onClick={() => setEditing(true)}
                >
                    {note ? t('Edit note') : t('Add note')}
                </button>
            </span>
        );
    }

    return (
        <form
            className="flex flex-1 gap-2 print:hidden"
            onSubmit={(e) => {
                e.preventDefault();
                router.put(
                    `/bookmarks/${id}`,
                    { note: text || null },
                    { preserveScroll: true, onSuccess: () => setEditing(false) },
                );
            }}
        >
            <input
                className="field py-1.5"
                value={text}
                maxLength={2000}
                autoFocus
                aria-label={t('Note')}
                onChange={(e) => setText(e.target.value)}
            />
            <button className="btn-pri py-1.5">{t('Save')}</button>
        </form>
    );
}
