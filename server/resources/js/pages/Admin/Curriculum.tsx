import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Subject } from '@/types';

interface TrackRow {
    id: number;
    slug: string;
    name_en: string;
    level: string;
    curriculum: string;
    version: string | null;
    moves_on: string | null;
    students: number;
    is_version: boolean;
    gaps: number;
}

interface ChapterRow {
    id: number;
    subject_id: number;
    number: number;
    name: string;
    published: number;
    in_review: number;
    mapped_from: number[];
}

interface SubjectPair {
    old: Subject;
    new: Subject;
    old_chapters: ChapterRow[];
    new_chapters: ChapterRow[];
}

export default function Curriculum({
    tracks,
    curricula,
    chosen,
    pairs,
    target,
}: {
    tracks: TrackRow[];
    curricula: string[];
    chosen: TrackRow | null;
    pairs: SubjectPair[] | null;
    target: number;
}) {
    const versions = new Map(tracks.map((t) => [t.slug, t]));

    return (
        <AdminLayout title="Curriculum versions">
            <h1 className="text-2xl font-bold">Curriculum versions · শিক্ষাক্রম</h1>
            <p className="mt-1 text-sm text-mute">
                Give a group a parallel version for a new curriculum, copy the old chapters’ questions that still apply,
                then set the day its new students start on it. Students already in the group stay on their version, so
                each class moves in the year its students start it. Students only ever see their own version.
            </p>

            <div className="card mt-6 overflow-x-auto">
                <table className="w-full text-sm">
                    <thead className="text-left text-xs text-mute">
                        <tr>
                            <th className="p-3">Group</th>
                            <th className="p-3">Curriculum</th>
                            <th className="p-3">Students</th>
                            <th className="p-3">New version</th>
                            <th className="p-3">New students move on</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {tracks
                            .filter((t) => !t.is_version)
                            .map((t) => (
                                <TrackLine
                                    key={t.id}
                                    track={t}
                                    version={t.version ? versions.get(t.version) : undefined}
                                    curricula={curricula}
                                    target={target}
                                />
                            ))}
                    </tbody>
                </table>
            </div>

            {chosen && pairs && <Mapping track={chosen} pairs={pairs} />}
        </AdminLayout>
    );
}

function TrackLine({
    track,
    version,
    curricula,
    target,
}: {
    track: TrackRow;
    version?: TrackRow;
    curricula: string[];
    target: number;
}) {
    const add = useForm({ curriculum: curricula.filter((c) => c > track.curriculum).at(-1) ?? '' });
    const move = useForm({ moves_on: track.moves_on ?? '' });
    const later = curricula.filter((c) => c > track.curriculum);

    return (
        <tr className="align-top">
            <td className="p-3">
                <p className="font-medium">{track.name_en}</p>
                <p className="text-xs text-mute">{track.level}</p>
            </td>
            <td className="p-3">{track.curriculum}</td>
            <td className="p-3">{track.students}</td>
            <td className="p-3">
                {version ? (
                    <div>
                        <Link
                            href={`/admin/curriculum?track=${track.slug}`}
                            className="font-medium text-pri hover:underline"
                        >
                            {version.name_en}
                        </Link>
                        <p className="text-xs text-mute">
                            {version.students} students ·{' '}
                            {version.gaps > 0 ? (
                                <span className="text-warn">
                                    {version.gaps} chapters under {target} questions
                                </span>
                            ) : (
                                <span className="text-ok">every chapter has {target}+ questions</span>
                            )}
                        </p>
                    </div>
                ) : later.length > 0 ? (
                    <form
                        className="flex gap-2"
                        onSubmit={(e) => {
                            e.preventDefault();
                            add.post(`/admin/tracks/${track.id}/versions`);
                        }}
                    >
                        <select
                            className="field py-1"
                            aria-label="Curriculum"
                            value={add.data.curriculum}
                            onChange={(e) => add.setData('curriculum', e.target.value)}
                        >
                            {later.map((c) => (
                                <option key={c}>{c}</option>
                            ))}
                        </select>
                        <button className="btn-soft py-1" disabled={add.processing}>
                            Add version
                        </button>
                        {add.errors.curriculum && <p className="text-xs text-bad">{add.errors.curriculum}</p>}
                    </form>
                ) : (
                    <span className="text-xs text-mute">No later curriculum in Settings</span>
                )}
            </td>
            <td className="p-3">
                {version && (
                    <form
                        className="flex flex-wrap items-center gap-2"
                        onSubmit={(e) => {
                            e.preventDefault();
                            move.put(`/admin/tracks/${track.id}/move`, { preserveScroll: true });
                        }}
                    >
                        <input
                            type="date"
                            className="field py-1"
                            aria-label="Move day"
                            value={move.data.moves_on}
                            onChange={(e) => move.setData('moves_on', e.target.value)}
                        />
                        <button className="btn-soft py-1" disabled={move.processing}>
                            Save
                        </button>
                        {move.errors.moves_on && <p className="text-xs text-bad">{move.errors.moves_on}</p>}
                        {!track.moves_on && <p className="w-full text-xs text-mute">Not set: nobody moves yet.</p>}
                    </form>
                )}
            </td>
        </tr>
    );
}

function Mapping({ track, pairs }: { track: TrackRow; pairs: SubjectPair[] }) {
    return (
        <section className="mt-8">
            <h2 className="text-xl font-semibold">Map chapters: {track.name_en}</h2>
            <p className="mt-1 text-sm text-mute">
                For each new chapter, pick the old chapter whose questions still apply. Its published questions are
                copied with their topics and concept cards; copies go to the review queue unless you publish them
                straight away. Mapping again copies only questions added since.
            </p>
            <div className="mt-4 space-y-4">
                {pairs.map((p) => (
                    <div key={p.new.id} className="card p-4">
                        <h3 className="font-semibold">
                            {p.new.name_en} <span className="text-xs font-normal text-mute">{p.new.curriculum}</span>
                        </h3>
                        <ul className="mt-2 divide-y divide-line text-sm">
                            {p.new_chapters.map((c) => (
                                <ChapterLine key={c.id} chapter={c} old={p.old_chapters} />
                            ))}
                        </ul>
                        {p.new_chapters.length === 0 && (
                            <p className="text-sm text-mute">Add the new chapters on the Syllabus screen first.</p>
                        )}
                    </div>
                ))}
            </div>
        </section>
    );
}

function ChapterLine({ chapter, old }: { chapter: ChapterRow; old: ChapterRow[] }) {
    const guess = old.find((o) => o.name === chapter.name) ?? old.find((o) => o.number === chapter.number);
    const [from, setFrom] = useState(guess?.id ?? old[0]?.id ?? 0);
    const [publish, setPublish] = useState(false);
    const [busy, setBusy] = useState(false);
    const mapped = old.filter((o) => chapter.mapped_from.includes(o.id));

    return (
        <li className="flex flex-wrap items-center gap-3 py-2">
            <span className="min-w-48 flex-1">
                {chapter.number}. {chapter.name}
                <span className="ml-2 text-xs text-mute">
                    {chapter.published} published · {chapter.in_review} in review
                    {mapped.length > 0 && ` · from ${mapped.map((m) => m.number).join(', ')}`}
                </span>
            </span>
            <select
                className="field w-auto py-1"
                aria-label={`Old chapter for ${chapter.name}`}
                value={from}
                onChange={(e) => setFrom(Number(e.target.value))}
            >
                {old.map((o) => (
                    <option key={o.id} value={o.id}>
                        Old {o.number}. {o.name} ({o.published})
                    </option>
                ))}
            </select>
            <label className="flex items-center gap-1 text-xs">
                <input type="checkbox" checked={publish} onChange={(e) => setPublish(e.target.checked)} />
                Publish now
            </label>
            <button
                className="btn-soft py-1"
                disabled={busy || !from}
                onClick={() =>
                    router.post(
                        '/admin/chapter-maps',
                        { from_chapter_id: from, to_chapter_id: chapter.id, publish },
                        { preserveScroll: true, onStart: () => setBusy(true), onFinish: () => setBusy(false) },
                    )
                }
            >
                Copy questions
            </button>
        </li>
    );
}
