import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import Icon from '@/components/Icon';
import { usePages } from '@/components/Pager';
import AdminLayout from '@/layouts/AdminLayout';

interface Counts {
    published: number;
    review: number;
}

interface ChapterRow extends Counts {
    id: ID;
    number: number;
    name: string;
    curriculum: string;
}

interface SubjectRow extends Counts {
    id: ID;
    slug: string;
    name_en: string;
    name_bn: string;
    curriculum: string;
    chapters: number;
    /** Chapters with enough questions. */
    full: number;
}

interface TrackRow {
    id: ID;
    name_en: string;
    name_bn: string;
    active: boolean;
    gaps: number;
    /** A hidden group can be opened when it has no gaps, or when students had it before. */
    can_open: boolean;
    subjects: SubjectRow[];
}

interface LevelRow {
    id: ID;
    name_en: string;
    name_bn: string;
    tracks: TrackRow[];
    /** A chapter shared by groups counts once. */
    chapters: number;
    full: number;
}

interface Props {
    levels: LevelRow[];
    total: { chapters: number; full: number };
    /** The chapters of the subject that is open. */
    chapters: ChapterRow[];
    target: number;
    curricula: string[] | null;
    filters: { curriculum: string; subject: ID };
    canSwitch?: boolean;
}

/** Green at the target, amber from half of it, red below half. */
function tone(published: number, target: number) {
    if (published >= target) return 'bg-ok/15 text-ok';
    if (published * 2 >= target) return 'bg-warn/15 text-warn';
    return 'bg-bad/15 text-bad';
}

export default function Coverage({ levels, total, chapters, target, curricula, filters, canSwitch = false }: Props) {
    const [open, setOpen] = useState<string | null>(null);
    const table = usePages(chapters, 20, `${filters.subject}`);
    const [levelsOpen, setLevelsOpen] = useState<ID[]>(levels.length === 1 ? [levels[0].id] : []);
    const show = (key: string, subject: ID) => {
        setOpen(open === key ? null : key);
        if (open !== key && filters.subject !== subject)
            router.reload({ data: { subject }, only: ['chapters', 'filters'] });
    };

    return (
        <AdminLayout title="Questions per chapter">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Questions per chapter · কোন অধ্যায়ে কত প্রশ্ন</h1>
                    <p className="mt-1 text-sm text-mute">
                        Published and in-review questions in each chapter. A chapter is green at {target} published
                        questions (set in Settings). {total.chapters - total.full} of {total.chapters} chapters are
                        short.{' '}
                        <Link href="/admin/coming-soon" className="font-semibold text-pri hover:underline">
                            Subjects students see as coming soon
                        </Link>
                    </p>
                </div>
                <select
                    className="field w-auto"
                    aria-label="Curriculum"
                    value={filters.curriculum ?? ''}
                    onChange={(e) => {
                        setOpen(null);
                        router.get('/admin/coverage', e.target.value ? { curriculum: e.target.value } : {}, {
                            preserveState: true,
                            replace: true,
                        });
                    }}
                >
                    <option value="">Every curriculum</option>
                    {(curricula ?? []).map((c) => (
                        <option key={c} value={c}>
                            {c} curriculum
                        </option>
                    ))}
                </select>
            </div>

            {levels.length === 0 && <p className="card mt-6 p-6 text-mute">No chapters to show.</p>}

            <div className="mt-6 space-y-3">
                {levels.map((level) => (
                    <details
                        key={level.id}
                        className="group"
                        open={levelsOpen.includes(level.id)}
                        onToggle={(e) => {
                            const on = e.currentTarget.open;
                            setLevelsOpen((ids) => [...ids.filter((id) => id !== level.id), ...(on ? [level.id] : [])]);
                        }}
                    >
                        <summary className="card flex min-h-14 list-none items-center gap-3 px-4 py-3 hover:border-pri">
                            <h2 className="flex-1 text-lg font-semibold">
                                {level.name_en}{' '}
                                <span className="block text-base font-normal text-mute sm:inline">{level.name_bn}</span>
                            </h2>
                            <span className="text-right text-sm text-mute">
                                {level.full} of {level.chapters} chapters full
                            </span>
                            <Icon
                                name="chevron"
                                className="size-5 text-mute transition-transform group-open:rotate-180"
                            />
                        </summary>
                        {levelsOpen.includes(level.id) && (
                            <div className="mt-3 space-y-3">
                                {level.tracks.map((track) => (
                                    <div key={track.id} className="card p-4">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <h3 className="font-medium">
                                                {track.name_en} <span className="text-mute">· {track.name_bn}</span>
                                            </h3>
                                            <span
                                                className={`chip ${track.active ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}
                                            >
                                                {track.active ? 'Open to students' : 'Hidden from students'}
                                            </span>
                                            {!track.active && track.gaps > 0 && (
                                                <span className="text-xs text-mute">
                                                    {track.gaps} chapters below target
                                                </span>
                                            )}
                                            {canSwitch && (
                                                <button
                                                    type="button"
                                                    className="btn-soft ml-auto px-3 py-1 text-xs"
                                                    disabled={!track.active && !track.can_open}
                                                    title={
                                                        !track.active && !track.can_open
                                                            ? 'Every chapter needs the target number of published questions first.'
                                                            : undefined
                                                    }
                                                    onClick={() =>
                                                        router.put(
                                                            `/admin/tracks/${track.id}/switch`,
                                                            { active: !track.active },
                                                            { preserveScroll: true },
                                                        )
                                                    }
                                                >
                                                    {track.active ? 'Hide' : 'Open to students'}
                                                </button>
                                            )}
                                        </div>
                                        <ul className="mt-2 divide-y divide-line">
                                            {track.subjects.map((s) => {
                                                const key = `${track.id}-${s.id}`;
                                                return (
                                                    <li key={key}>
                                                        <button
                                                            className="flex w-full flex-wrap items-center gap-x-3 gap-y-1 py-2 text-left text-sm"
                                                            onClick={() => show(key, s.id)}
                                                            aria-expanded={open === key}
                                                        >
                                                            <span className="basis-full sm:flex-1 sm:basis-0">
                                                                {s.name_en}{' '}
                                                                <span className="text-mute">
                                                                    · {s.name_bn} · {s.curriculum}
                                                                </span>
                                                            </span>
                                                            <span className="text-xs text-mute">
                                                                {s.full}/{s.chapters} chapters full · {s.published}{' '}
                                                                published · {s.review} in review
                                                            </span>
                                                            <span className="text-mute">
                                                                {open === key ? '−' : '+'}
                                                            </span>
                                                        </button>
                                                        {open === key && filters.subject !== s.id && (
                                                            <p className="pb-3 text-sm text-mute" role="status">
                                                                Loading chapters…
                                                            </p>
                                                        )}
                                                        {open === key && filters.subject === s.id && (
                                                            <div className="mb-3">
                                                                <table className="w-full text-sm">
                                                                    <thead className="text-left text-xs text-mute">
                                                                        <tr>
                                                                            <th className="p-1.5">Chapter</th>
                                                                            <th className="p-1.5">Curriculum</th>
                                                                            <th className="p-1.5 text-right">
                                                                                Published
                                                                            </th>
                                                                            <th className="p-1.5 text-right">
                                                                                In review
                                                                            </th>
                                                                        </tr>
                                                                    </thead>
                                                                    <tbody>
                                                                        {table.shown.map((c) => (
                                                                            <tr
                                                                                key={c.id}
                                                                                className="border-t border-line"
                                                                            >
                                                                                <td className="p-1.5">
                                                                                    <Link
                                                                                        className="hover:underline"
                                                                                        href={`/admin/questions?subject_id=${s.id}&chapter_id=${c.id}`}
                                                                                    >
                                                                                        {c.number}. {c.name}
                                                                                    </Link>
                                                                                </td>
                                                                                <td className="p-1.5 text-mute">
                                                                                    {c.curriculum}
                                                                                </td>
                                                                                <td className="p-1.5 text-right">
                                                                                    <span
                                                                                        className={`rounded-md px-2 py-0.5 font-medium ${tone(c.published, target)}`}
                                                                                    >
                                                                                        {c.published}
                                                                                    </span>
                                                                                </td>
                                                                                <td className="p-1.5 text-right text-mute">
                                                                                    {c.review}
                                                                                </td>
                                                                            </tr>
                                                                        ))}
                                                                    </tbody>
                                                                </table>
                                                                {table.pager}
                                                            </div>
                                                        )}
                                                    </li>
                                                );
                                            })}
                                        </ul>
                                    </div>
                                ))}
                            </div>
                        )}
                    </details>
                ))}
            </div>
        </AdminLayout>
    );
}
