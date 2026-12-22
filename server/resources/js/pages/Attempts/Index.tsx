import { Link } from '@inertiajs/react';
import { dateText, scoreText } from '@/components/format';
import EmptyState from '@/components/EmptyState';
import AppLayout from '@/layouts/AppLayout';
import type { Attempt, Paginated } from '@/types';

const modeText: Record<Attempt['mode'], string> = {
    practice: 'Practice',
    mock: 'Mock',
    exam: 'Exam',
    ai: 'AI',
    daily: 'Daily Dose',
    placement: 'Placement',
};
const chip: Record<Attempt['mode'], string> = {
    practice: 'bg-pri-soft text-pri',
    mock: 'bg-warn-soft text-warn',
    exam: 'bg-ok-soft text-ok',
    ai: 'bg-pri-soft text-pri',
    daily: 'bg-ok-soft text-ok',
    placement: 'bg-warn-soft text-warn',
};

export default function Index({ attempts }: { attempts: Paginated<Attempt> }) {
    return (
        <AppLayout title="My tests">
            <div className="flex items-center justify-between">
                <h1 className="text-2xl font-bold">My tests</h1>
                <Link href="/tests/new" className="btn-pri">
                    New mock test
                </Link>
            </div>
            {attempts.data.length === 0 ? (
                <EmptyState
                    icon="timer"
                    text="You have not taken a test yet. Your scores will be kept here."
                    bn="এখনো কোনো পরীক্ষা দাওনি। তোমার ফলাফল এখানে থাকবে।"
                    href="/tests/new"
                    action="Start a mock test · মডেল টেস্ট দাও"
                />
            ) : (
                <ul className="card mt-6 divide-y divide-line">
                    {attempts.data.map((a) => (
                        <li key={a.id}>
                            <Link href={`/tests/${a.id}`} className="flex items-center gap-3 p-4 hover:bg-pri-soft/40">
                                <span className={`chip ${chip[a.mode]}`}>{modeText[a.mode]}</span>
                                <span className="min-w-0 flex-1">
                                    <span className="block truncate text-sm font-medium">{a.title}</span>
                                    <span className="text-xs text-mute">{dateText(a.created_at)}</span>
                                </span>
                                <span className="shrink-0 text-sm font-semibold">{scoreText(a)}</span>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
            {attempts.last_page > 1 && (
                <div className="mt-4 flex justify-between text-sm">
                    {attempts.prev_page_url ? <Link href={attempts.prev_page_url}>← Newer</Link> : <span />}
                    <span className="text-mute">
                        Page {attempts.current_page} of {attempts.last_page}
                    </span>
                    {attempts.next_page_url ? <Link href={attempts.next_page_url}>Older →</Link> : <span />}
                </div>
            )}
        </AppLayout>
    );
}
