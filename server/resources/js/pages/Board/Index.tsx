import { Link, useForm } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import ItemCard from '@/components/board/ItemCard';
import type { BoardItem } from '@/components/board/types';
import { useWritingRefresh } from '@/components/board/useWritingRefresh';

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
    items: BoardItem[];
    left: number;
    per_day: number;
    /** Whether the AI tutor answers new questions right now. */
    ai: boolean;
}

export default function BoardIndex({ board }: { board: Page }) {
    const current = board.subjects.find((s) => s.slug === board.subject);
    const form = useForm<{ subject_id: number | ''; chapter_id: number | null; body: string }>({
        subject_id: current?.id ?? board.subjects[0]?.id ?? '',
        chapter_id: null,
        body: '',
    });
    const chosen = board.subjects.find((s) => s.id === form.data.subject_id);

    useWritingRefresh(board.items);

    return (
        <AppLayout title="Ask a question">
            <h1 className="text-2xl font-bold">Ask a question · প্রশ্ন করো</h1>
            <p className="mt-1 text-sm text-mute">
                {board.ai
                    ? 'Stuck on something? The AI tutor answers in a minute or two, and a second reading checks the answer first. Everyone who studies the subject can read it, and teachers can correct it. · আটকে গেলে প্রশ্ন করো; এআই টিউটর উত্তর লিখে যাচাই করে দেখাবে, শিক্ষক চাইলে সংশোধন করবেন।'
                    : 'Stuck on something? Ask about any of your subjects. A moderator checks each question, then an approved teacher answers it here for everyone. · আটকে গেলে প্রশ্ন করো; যাচাইয়ের পর শিক্ষক উত্তর দেবেন।'}
            </p>

            {board.subjects.length === 0 ? (
                <p className="card mt-4 p-4 text-sm">Choose your class or exam on your profile first.</p>
            ) : board.per_day === 0 ? (
                <p className="card mt-4 p-4 text-sm">
                    The board is not taking new questions just now. · এখন নতুন প্রশ্ন নেওয়া হচ্ছে না।
                </p>
            ) : (
                <form
                    className="card mt-4 grid gap-3 p-4 text-sm"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/ask', { preserveScroll: true, onSuccess: () => form.reset('body') });
                    }}
                >
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label className="block">
                            Subject · বিষয়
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
                                        {s.name_en} · {s.name_bn}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <label className="block">
                            Chapter (optional) · অধ্যায়
                            <select
                                className="field mt-1"
                                value={form.data.chapter_id ?? ''}
                                onChange={(e) =>
                                    form.setData('chapter_id', e.target.value ? Number(e.target.value) : null)
                                }
                            >
                                <option value="">Any chapter</option>
                                {chosen?.chapters.map((c) => (
                                    <option key={c.id} value={c.id}>
                                        {c.number}. {c.name}
                                    </option>
                                ))}
                            </select>
                        </label>
                    </div>
                    <label className="block">
                        Your question · তোমার প্রশ্ন
                        <textarea
                            className="field mt-1"
                            rows={4}
                            maxLength={1000}
                            value={form.data.body}
                            onChange={(e) => form.setData('body', e.target.value)}
                            placeholder="Write the question and what you tried. · প্রশ্ন আর তুমি কী চেষ্টা করেছ লেখো।"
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
                            Ask · পাঠাও
                        </button>
                        <span className="text-xs text-mute">
                            {board.left} of {board.per_day} left today · আজ বাকি {board.left}
                        </span>
                    </div>
                </form>
            )}

            {board.subjects.length > 1 && (
                <nav className="mt-6 flex flex-wrap gap-2 text-sm" aria-label="Subjects">
                    <Link href="/ask" className={`chip ${board.subject ? '' : 'bg-pri text-white'}`}>
                        All subjects
                    </Link>
                    {board.subjects.map((s) => (
                        <Link
                            key={s.id}
                            href={`/ask?subject=${s.slug}`}
                            className={`chip ${board.subject === s.slug ? 'bg-pri text-white' : ''}`}
                        >
                            {s.name_en}
                        </Link>
                    ))}
                </nav>
            )}

            <div className="mt-4 space-y-3">
                {board.items.length === 0 ? (
                    <p className="text-sm text-mute">No questions yet. Be the first to ask. · এখনো কোনো প্রশ্ন নেই।</p>
                ) : (
                    board.items.map((item) => <ItemCard key={item.id} item={item} />)
                )}
            </div>
        </AppLayout>
    );
}
