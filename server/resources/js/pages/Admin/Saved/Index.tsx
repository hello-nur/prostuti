import StudyCardView from '@/components/StudyCardView';
import Pager from '@/components/Pager';
import { printAll } from '@/components/printAll';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated, StudyCard } from '@/types';

export default function Index({ bookmarks }: { bookmarks: Paginated<StudyCard> }) {
    return (
        <AdminLayout title="Saved questions">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Saved questions</h1>
                    <p className="mt-1 text-sm text-mute print:hidden">
                        {bookmarks.total} saved. Save single questions or a whole AI request from its page.
                    </p>
                </div>
                {bookmarks.data.length > 0 && (
                    <button className="btn-soft py-2 print:hidden" onClick={() => printAll(bookmarks)}>
                        Print or save as PDF
                    </button>
                )}
            </div>

            {bookmarks.data.length === 0 ? (
                <p className="card mt-6 p-6 text-center text-mute">
                    Nothing saved yet. Open an AI request and press ☆ Save on a question, or Save all.
                </p>
            ) : (
                <div className="mt-6 space-y-4">
                    {bookmarks.data.map((b, i) => (
                        <StudyCardView key={b.id} card={b} number={(bookmarks.current_page - 1) * 20 + i + 1} open />
                    ))}
                </div>
            )}
            <Pager page={bookmarks} />
        </AdminLayout>
    );
}
