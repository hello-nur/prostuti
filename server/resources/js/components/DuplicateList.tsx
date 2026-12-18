import { Link, router } from '@inertiajs/react';
import MathText from '@/components/MathText';
import type { Duplicate } from '@/types/admin';

// Lists questions that read like this one, with Merge (this one becomes the duplicate) and Keep both.
export default function DuplicateList({
    questionId,
    duplicates,
    canReview,
}: {
    questionId: number;
    duplicates: Duplicate[];
    canReview: boolean;
}) {
    if (duplicates.length === 0) return null;

    return (
        <div className="rounded-xl border border-warn bg-warn-soft/40 p-3 text-sm">
            <p className="font-semibold text-warn">Possible duplicates · সম্ভাব্য একই প্রশ্ন</p>
            <ul className="mt-2 space-y-2">
                {duplicates.map((d) => (
                    <li key={d.id} className="rounded-lg bg-card p-2">
                        <p className="text-xs text-mute">
                            <Link href={`/admin/questions/${d.id}/edit`} className="text-pri hover:underline">
                                #{d.id}
                            </Link>{' '}
                            · {d.status} · {Math.round(d.score * 100)}% alike
                        </p>
                        <p className="mt-1">
                            <MathText text={d.stem} />
                        </p>
                        {canReview && (
                            <div className="mt-2 flex flex-wrap gap-2">
                                <button
                                    type="button"
                                    className="btn-soft py-1 text-xs"
                                    onClick={() =>
                                        router.post(
                                            `/admin/questions/${questionId}/merge`,
                                            { into: d.id },
                                            { preserveScroll: true },
                                        )
                                    }
                                >
                                    Merge into #{d.id}
                                </button>
                                <button
                                    type="button"
                                    className="btn-soft py-1 text-xs"
                                    onClick={() =>
                                        router.post(
                                            `/admin/questions/${questionId}/keep`,
                                            { other: d.id },
                                            { preserveScroll: true },
                                        )
                                    }
                                >
                                    Keep both
                                </button>
                            </div>
                        )}
                    </li>
                ))}
            </ul>
        </div>
    );
}
