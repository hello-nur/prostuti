import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import Icon from '@/components/Icon';
import AdminLayout from '@/layouts/AdminLayout';

interface Counts {
    published: number;
    review: number;
}

interface ChapterRow extends Counts {
    id: number;
    number: number;
    name: string;
    curriculum: string;
}

interface SubjectRow extends Counts {
    id: number;
    slug: string;
    name_en: string;
    name_bn: string;
    curriculum: string;
    chapters: ChapterRow[];
}

interface TrackRow {
    id: number;
    name_en: string;
    name_bn: string;
    active: boolean;
    gaps: number;
    subjects: SubjectRow[];
}

interface LevelRow {
    id: number;
    name_en: string;
    name_bn: string;
    tracks: TrackRow[];
}

interface Props {
    levels: LevelRow[];
    target: number;
    curricula: string[] | null;
    filters: { curriculum: string };
    canSwitch?: boolean;
}

/** Green at the target, amber from half of it, red below half. */
function tone(published: number, target: number) {
    if (published >= target) return 'bg-ok/15 text-ok';
    if (published * 2 >= target) return 'bg-warn/15 text-warn';
    return 'bg-bad/15 text-bad';
}

/** How many of a level's chapters have enough questions; a chapter shared by groups counts once. */
function LevelCount({ level, target }: { level: LevelRow; target: number }) {
    const chapters = new Map(level.tracks.flatMap((t) => t.subjects.flatMap((s) => s.chapters)).map((c) => [c.id, c]));
    const full = [...chapters.values()].filter((c) => c.published >= target).length;
    return (
        <span className="text-right text-sm text-mute">
            {full} of {chapters.size} chapters full
        </span>
    );
}

export default function Coverage({ levels, target, curricula, filters, canSwitch = false }: Props) {
    const [open, setOpen] = useState<string | null>(null);
    const chapters = levels.flatMap((l) => l.tracks.flatMap((t) => t.subjects.flatMap((s) => s.chapters)));
    const unique = new Map(chapters.map((c) => [c.id, c]));
    const short = [...unique.values()].filter((c) => c.published < target).length;

    return (
        <AdminLayout title="Questions per chapter">
            <div className="flex flex-wrap items-end justify-between gap-3">
                <div>
                    <h1 className="text-2xl font-bold">Questions per chapter · কোন অধ্যায়ে কত প্রশ্ন</h1>
                    <p className="mt-1 text-sm text-mute">
                        Published and in-review questions in each chapter. A chapter is green at {target} published
                        questions (set in Settings). {short} of {unique.size} chapters are short.{' '}
                        <Link href="/admin/coming-soon" className="font-semibold text-pri hover:underline">
                            Subjects students see as coming soon
                        </Link>
                    </p>
                </div>
                <select
                    className="field w-auto"
                    aria-label="Curriculum"
                    value={filters.curriculum ?? ''}
                    onChange={(e) =>
                        router.get('/admin/coverage', e.target.value ? { curriculum: e.target.value } : {}, {
                            preserveState: true,
                            replace: true,
                        })
                    }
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
                    <details key={level.id} className="group" open={levels.length === 1}>
                        <summary className="card flex min-h-14 list-none items-center gap-3 px-4 py-3 hover:border-pri">
                            <h2 className="flex-1 text-lg font-semibold">
                                {level.name_en}{' '}
                                <span className="block text-base font-normal text-mute sm:inline">{level.name_bn}</span>
                            </h2>
                            <LevelCount level={level} target={target} />
                            <Icon
                                name="chevron"
                                className="size-5 text-mute transition-transform group-open:rotate-180"
                            />
                        </summary>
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
                                                disabled={!track.active && track.gaps > 0}
                                                title={
                                                    !track.active && track.gaps > 0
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
                                            const full = s.chapters.filter((c) => c.published >= target).length;
                                            return (
                                                <li key={key}>
                                                    <button
                                                        className="flex w-full items-center gap-3 py-2 text-left text-sm"
                                                        onClick={() => setOpen(open === key ? null : key)}
                                                        aria-expanded={open === key}
                                                    >
                                                        <span className="flex-1">
                                                            {s.name_en}{' '}
                                                            <span className="text-mute">
                                                                · {s.name_bn} · {s.curriculum}
                                                            </span>
                                                        </span>
                                                        <span className="text-xs text-mute">
                                                            {full}/{s.chapters.length} chapters full · {s.published}{' '}
                                                            published · {s.review} in review
                                                        </span>
                                                        <span className="text-mute">{open === key ? '−' : '+'}</span>
                                                    </button>
                                                    {open === key && (
                                                        <table className="mb-3 w-full text-sm">
                                                            <thead className="text-left text-xs text-mute">
                                                                <tr>
                                                                    <th className="p-1.5">Chapter</th>
                                                                    <th className="p-1.5">Curriculum</th>
                                                                    <th className="p-1.5 text-right">Published</th>
                                                                    <th className="p-1.5 text-right">In review</th>
                                                                </tr>
                                                            </thead>
                                                            <tbody>
                                                                {s.chapters.map((c) => (
                                                                    <tr key={c.id} className="border-t border-line">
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
                                                    )}
                                                </li>
                                            );
                                        })}
                                    </ul>
                                </div>
                            ))}
                        </div>
                    </details>
                ))}
            </div>
        </AdminLayout>
    );
}
