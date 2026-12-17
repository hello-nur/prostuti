import StudyCardView from '@/components/StudyCardView';
import AdminLayout from '@/layouts/AdminLayout';
import type { StudyCard } from '@/types';

export default function Index({ bookmarks }: { bookmarks: StudyCard[] }) {
    return (
        <AdminLayout title="Saved questions">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Saved questions</h1>
                    <p className="mt-1 text-sm text-mute print:hidden">
                        {bookmarks.length} saved. Save single questions or a whole AI request from its page.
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
                    Nothing saved yet. Open an AI request and press ☆ Save on a question, or Save all.
                </p>
            ) : (
                <div className="mt-6 space-y-4">
                    {bookmarks.map((b, i) => (
                        <StudyCardView key={b.id} card={b} number={i + 1} open />
                    ))}
                </div>
            )}
        </AdminLayout>
    );
}
