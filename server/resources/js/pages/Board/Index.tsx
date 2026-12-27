import { Link, useForm } from '@inertiajs/react';
import Pager from '@/components/Pager';
import Icon from '@/components/Icon';
import AppLayout from '@/layouts/AppLayout';
import { say, t } from '@/lib/lang';
import ItemCard from '@/components/board/ItemCard';
import type { BoardItem } from '@/components/board/types';
import { useWritingRefresh } from '@/components/board/useWritingRefresh';
import type { Paginated } from '@/types';

interface Chapter {
    id: number;
    number: number;
    name: string;
}

interface SubjectOption {
    id: number;
    slug: string;
    name_en: string;
    name_bn: string;
    chapters: Chapter[];
}

interface Page {
    subjects: SubjectOption[];
    subject: string | null;
    left: number;
    per_day: number;
    /** Whether the AI tutor answers new questions right now. */
    ai: boolean;
    /** The AI tutor would answer this student's questions if they had a key of their own. */
    needs_key: boolean;
}

export default function BoardIndex({ board, items }: { board: Page; items: Paginated<BoardItem> }) {
    const current = board.subjects.find((s) => s.slug === board.subject);
    const form = useForm<{
        subject_id: number | '';
        chapter_id: number | null;
        body: string;
    }>({
        subject_id: current?.id ?? board.subjects[0]?.id ?? '',
        chapter_id: null,
        body: '',
    });
    const chosen = board.subjects.find((s) => s.id === form.data.subject_id);

    useWritingRefresh(items.data);

    return (
        <AppLayout title={t('Ask a question')}>
            <h1 className="text-2xl font-bold">{t('Ask a question')}</h1>
            <p className="mt-1 text-sm text-mute">
                {board.ai
                    ? t(
                          'Stuck on something? The AI tutor answers in a minute or two, and a second reading checks the answer first. Everyone who studies the subject can read it, and teachers can correct it.',
                      )
                    : t(
                          'Stuck on something? Ask about any of your subjects. A moderator checks each question, then an approved teacher answers it here for everyone.',
                      )}
            </p>
            {board.needs_key && (
                <p className="mt-2 text-sm">
                    <Icon name="key" className="mr-1 inline size-4 align-[-3px] text-warn" />
                    {t(
                        'Want an answer in a minute or two? With your own free Groq key, the AI tutor answers you here.',
                    )}{' '}
                    <Link href="/profile?section=ai" className="font-medium text-pri underline">
                        {t('Add my key')}
                    </Link>
                </p>
            )}

            {board.subjects.length === 0 ? (
                <p className="card mt-4 p-4 text-sm">{t('Choose your class or exam on your profile first.')}</p>
            ) : board.per_day === 0 ? (
                <p className="card mt-4 p-4 text-sm">{t('The board is not taking new questions just now.')}</p>
            ) : (
                <form
                    className="card mt-4 grid gap-3 p-4 text-sm"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/ask', {
                            preserveScroll: true,
                            onSuccess: () => form.reset('body'),
                        });
                    }}
                >
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label className="block">
                            {t('Subject')}
                            <select
                                className="field mt-1"
                                value={form.data.subject_id}
                                onChange={(e) => {
                                    form.setData((d) => ({
                                        ...d,
                                        subject_id: Number(e.target.value),
                                        chapter_id: null,
                                    }));
                                }}
                            >
                                {board.subjects.map((s) => (
                                    <option key={s.id} value={s.id}>
                                        {say(s.name_en, s.name_bn)}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <label className="block">
                            {t('Chapter (optional)')}
                            <select
                                className="field mt-1"
                                value={form.data.chapter_id ?? ''}
                                onChange={(e) =>
                                    form.setData('chapter_id', e.target.value ? Number(e.target.value) : null)
                                }
                            >
                                <option value="">{t('Any chapter')}</option>
                                {chosen?.chapters.map((c) => (
                                    <option key={c.id} value={c.id}>
                                        {c.number}. {c.name}
                                    </option>
                                ))}
                            </select>
                        </label>
                    </div>
                    <label className="block">
                        {t('Your question')}
                        <textarea
                            className="field mt-1"
                            rows={4}
                            maxLength={1000}
                            value={form.data.body}
                            onChange={(e) => form.setData('body', e.target.value)}
                            placeholder={t('Write the question and what you tried.')}
                        />
                    </label>
                    {Object.values(form.errors).map((e) => (
                        <p key={e} className="text-bad">
                            {e}
                        </p>
                    ))}
                    <div className="flex items-center gap-3">
                        <button
                            className="btn-pri"
                            disabled={form.processing || board.left === 0 || form.data.body.length < 15}
                        >
                            {t('Ask')}
                        </button>
                        <span className="text-xs text-mute">
                            {t('{0} of {1} left today', board.left, board.per_day, board.left)}
                        </span>
                    </div>
                </form>
            )}

            {board.subjects.length > 1 && (
                <nav className="mt-6 flex flex-wrap gap-2 text-sm" aria-label={t('Subjects')}>
                    <Link href="/ask" className={`chip ${board.subject ? '' : 'bg-pri text-white'}`}>
                        {t('All subjects')}
                    </Link>
                    {board.subjects.map((s) => (
                        <Link
                            key={s.id}
                            href={`/ask?subject=${s.slug}`}
                            className={`chip ${board.subject === s.slug ? 'bg-pri text-white' : ''}`}
                        >
                            {say(s.name_en, s.name_bn)}
                        </Link>
                    ))}
                </nav>
            )}

            <section data-list>
                <div className="mt-4 space-y-3">
                    {items.data.length === 0 ? (
                        <p className="text-sm text-mute">{t('No questions yet. Be the first to ask.')}</p>
                    ) : (
                        items.data.map((item) => <ItemCard key={item.id} item={item} />)
                    )}
                </div>
                <Pager page={items} />
            </section>
        </AppLayout>
    );
}
