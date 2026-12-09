import { router } from '@inertiajs/react';
import { useState } from 'react';
import StudyCardView from '@/components/StudyCardView';
import AppLayout from '@/layouts/AppLayout';
import type { StudyCard } from '@/types';

type Saved = StudyCard & { note: string | null };

export default function Index({ bookmarks }: { bookmarks: Saved[] }) {
    return (
        <AppLayout title="Saved questions">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Saved questions</h1>
                    <p className="mt-1 text-sm text-mute">
                        {bookmarks.length} saved. Add a note to remember why, then print them for revision.
                    </p>
                </div>
                {bookmarks.length > 0 && (
                    <button className="btn-soft py-2 print:hidden" onClick={() => window.print()}>
                        Print or save as PDF
                    </button>
                )}
            </div>

            {bookmarks.length === 0 ? (
                <p className="card mt-6 p-6 text-center text-mute">
                    Tap ☆ Save on any question in a test, the board questions or the creative questions to keep it here.
                </p>
            ) : (
                <div className="mt-6 space-y-4">
                    {bookmarks.map((b, i) => (
                        <StudyCardView key={b.id} card={b} number={i + 1}>
                            <Note id={b.bookmark_id!} note={b.note} />
                        </StudyCardView>
                    ))}
                </div>
            )}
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
                    {note ? 'Edit note' : 'Add note'}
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
                aria-label="Note"
                onChange={(e) => setText(e.target.value)}
            />
            <button className="btn-pri py-1.5">Save</button>
        </form>
    );
}
