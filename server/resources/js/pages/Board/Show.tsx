import { Link } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import ItemCard from '@/components/board/ItemCard';
import type { BoardItem } from '@/components/board/types';
import { useWritingRefresh } from '@/components/board/useWritingRefresh';

export default function BoardShow({ item }: { item: BoardItem }) {
    useWritingRefresh([item]);

    return (
        <AppLayout title="Ask a question">
            <Link href={`/ask?subject=${item.subject_slug}`} className="text-sm text-pri hover:underline">
                ← {item.subject} questions
            </Link>
            <div className="mt-3">
                <ItemCard item={item} link={false} />
            </div>
        </AppLayout>
    );
}
