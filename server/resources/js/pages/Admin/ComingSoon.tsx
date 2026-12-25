import { Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import { can, type SharedProps } from '@/types';

type Need = 'chapters' | 'review' | 'translate' | 'english' | 'pages' | 'ai' | 'writing';

interface Row {
    id: number;
    slug: string;
    name_en: string;
    name_bn: string;
    groups: { level: string; level_bn: string; track: string }[];
    chapters: number;
    sourced: number;
    students: number;
    waiting: number;
    other: number;
    need: Need;
}

interface List {
    version: 'bn' | 'en';
    total: number;
    subjects: Row[];
}

const versionName = { bn: 'Bangla version', en: 'English version' };

/** What is missing, and the page that fixes it for staff who may open it. */
function nextStep(s: Row, version: List['version']): { text: string; link: string; href: string; needs: string } {
    const other = version === 'bn' ? 'English' : 'Bangla';
    const own = version === 'bn' ? 'Bangla' : 'English';

    switch (s.need) {
        case 'review':
            return {
                text: `${s.waiting} ${s.waiting === 1 ? 'question waits' : 'questions wait'} for review. Publish one to open the subject.`,
                link: 'Review questions',
                href: `/admin/review?subject_id=${s.id}`,
                needs: 'questions.publish',
            };
        case 'chapters':
            return {
                text: 'It has no chapters yet.',
                link: 'Add chapters',
                href: '/admin/syllabus',
                needs: 'syllabus.edit',
            };
        case 'translate':
            return {
                text: `Its ${s.other.toLocaleString()} published questions are only in ${other}. They need ${own} text.`,
                link: 'See these questions',
                href: `/admin/questions?subject_id=${s.id}&missing=${version}`,
                needs: 'questions.view',
            };
        case 'english':
            return {
                text: 'It has no questions in any version. The AI writes this subject only in Bangla, so staff must write the English ones.',
                link: 'Write a question',
                href: '/admin/questions/create',
                needs: 'questions.edit',
            };
        case 'pages':
            return {
                text: 'It has no questions, and the AI has no textbook pages or chapter text to write from.',
                link: 'Set textbook pages',
                href: `/admin/subjects/${s.id}/pages`,
                needs: 'syllabus.edit',
            };
        case 'ai':
            return {
                text: 'It has no questions yet. The textbook is ready, but AI writing is off for this subject.',
                link: 'Switch it on in Question pools',
                href: '/admin/question-pools',
                needs: 'ai.settings',
            };
        case 'writing':
            return {
                text: 'AI writing is on, but no question has been saved yet.',
                link: 'See how far it is',
                href: '/admin/question-pools',
                needs: 'ai.settings',
            };
    }
}

export default function ComingSoon({ lists }: { lists: List[] }) {
    const user = usePage<SharedProps>().props.auth.user!;
    const [version, setVersion] = useState<List['version']>('bn');
    const list = lists.find((l) => l.version === version)!;
    // A subject shared by levels stands under the first one that has it.
    const levels = [...new Set(list.subjects.map((s) => s.groups[0].level))].map((name) => ({
        name,
        subjects: list.subjects.filter((s) => s.groups[0].level === name),
    }));

    return (
        <AdminLayout title="Coming soon subjects">
            <h1 className="text-2xl font-bold">Coming soon subjects · শিগগিরই আসছে</h1>
            <p className="mt-1 max-w-3xl text-sm text-mute">
                Students see “Coming soon” on a subject until it has one published multiple-choice question in their
                version. Only classes and groups that are open to students count here.
            </p>

            <div className="mt-4 flex flex-wrap gap-2" role="group" aria-label="Version">
                {lists.map((l) => (
                    <button
                        key={l.version}
                        type="button"
                        aria-pressed={l.version === version}
                        onClick={() => setVersion(l.version)}
                        className={l.version === version ? 'btn-pri' : 'btn-soft'}
                    >
                        {versionName[l.version]} ({l.subjects.length})
                    </button>
                ))}
            </div>

            <p className="card mt-4 p-4">
                <span className="text-3xl font-bold">{list.subjects.length}</span>{' '}
                <span className="text-mute">
                    of {list.total} subjects {list.subjects.length === 1 ? 'is' : 'are'} coming soon in the{' '}
                    {versionName[version]}.
                </span>
            </p>

            {levels.map((level) => (
                <section key={level.name} className="mt-6" aria-label={level.name}>
                    <h2 className="mb-2 text-lg font-semibold">
                        {level.name} <span className="font-normal text-mute">({level.subjects.length})</span>
                    </h2>
                    <ul className="card divide-y divide-line">
                        {level.subjects.map((s) => (
                            <Subject key={s.id} subject={s} step={nextStep(s, version)} user={user} />
                        ))}
                    </ul>
                </section>
            ))}
        </AdminLayout>
    );
}

function Subject({
    subject: s,
    step,
    user,
}: {
    subject: Row;
    step: ReturnType<typeof nextStep>;
    user: Parameters<typeof can>[0];
}) {
    const groups = [...new Set(s.groups.map((g) => g.level))].map(
        (level) =>
            `${level}: ${s.groups
                .filter((g) => g.level === level)
                .map((g) => g.track)
                .join(', ')}`,
    );

    return (
        <li className="flex flex-wrap items-center gap-x-6 gap-y-2 p-4 text-sm">
            <div className="min-w-60 flex-1">
                <p className="text-base font-medium">
                    {s.name_en} <span className="font-normal text-mute">· {s.name_bn}</span>
                </p>
                <p className="mt-0.5 text-xs text-mute">{groups.join(' · ')}</p>
                <p className="mt-1.5">{step.text}</p>
            </div>
            <div className="flex flex-col gap-1 text-mute sm:w-56 sm:text-right">
                {s.chapters > 0 && (
                    <span>
                        {s.sourced} of {s.chapters} chapters have a text or book pages
                    </span>
                )}
                {s.students > 0 && (
                    <span>
                        {s.students.toLocaleString()} {s.students === 1 ? 'student has' : 'students have'} it
                    </span>
                )}
                {can(user, step.needs) && (
                    <Link href={step.href} className="font-semibold text-pri hover:underline">
                        {step.link}
                    </Link>
                )}
            </div>
        </li>
    );
}
