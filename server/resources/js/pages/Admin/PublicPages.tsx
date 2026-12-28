import { siteName } from '@/lib/brand';
import { useForm } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';

interface Section {
    on: boolean;
    title: string;
    description: string;
}

interface Trial {
    on: boolean;
    rounds: number;
    questions: number;
    sprint_questions: number;
    sprint_seconds: number;
}

type Pages = { learn: Section; routines: Section; circulars: Section };

const limits: { key: Exclude<keyof Trial, 'on'>; label: string; min: number; max: number }[] = [
    { key: 'rounds', label: 'Rounds a visitor gets each day', min: 1, max: 20 },
    { key: 'questions', label: 'Questions in a normal round', min: 3, max: 10 },
    { key: 'sprint_questions', label: 'Questions in the timed challenge', min: 5, max: 20 },
    { key: 'sprint_seconds', label: 'Seconds in the timed challenge', min: 20, max: 180 },
];

const sections: { key: keyof Pages; label: string; help: string; href: string }[] = [
    {
        key: 'learn',
        label: 'Syllabus pages (/learn)',
        help: 'Levels, groups, subjects and chapters with 10 sample questions each.',
        href: '/learn',
    },
    {
        key: 'routines',
        label: 'Exam routine pages',
        help: 'Each group’s upcoming papers, from Exam routines.',
        href: '/learn',
    },
    {
        key: 'circulars',
        label: 'Circular pages (/circulars)',
        help: 'Open admission and job circulars, each with its own page.',
        href: '/circulars',
    },
];

export default function PublicPages({ pages, defaults, trial }: { pages: Pages; defaults: Pages; trial: Trial }) {
    const form = useForm<Pages & { trial: Trial }>({ ...pages, trial });
    const { data, setData, errors } = form;
    const err = errors as Record<string, string>;

    return (
        <AdminLayout title="Public pages">
            <form
                className="max-w-3xl space-y-6"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/admin/public-pages', { preserveScroll: true });
                }}
            >
                <div className="flex flex-wrap items-end justify-between gap-3">
                    <div>
                        <h1 className="text-2xl font-bold">Public pages · পাবলিক পেজ</h1>
                        <p className="mt-1 text-sm text-mute">
                            Pages anyone can read without signing in, so students find {siteName} on Google. Only
                            published questions ever appear. The sitemap at /sitemap.xml follows these switches.
                        </p>
                    </div>
                    <button className="btn-pri" disabled={form.processing}>
                        Save
                    </button>
                </div>
                <section className="card space-y-4 p-5">
                    <label className="flex items-center gap-3">
                        <input
                            type="checkbox"
                            className="size-4 accent-[var(--color-pri)]"
                            checked={data.trial.on}
                            onChange={(e) => setData('trial', { ...data.trial, on: e.target.checked })}
                        />
                        <span>
                            <span className="font-semibold">Practice on the home page without an account</span>
                            <span className="block text-xs text-mute">
                                Visitors answer real questions for their class. When they make an account, their answers
                                are saved in it. Uses no AI.
                            </span>
                        </span>
                        <a
                            href="/"
                            target="_blank"
                            rel="noreferrer"
                            className="ml-auto text-sm whitespace-nowrap text-pri"
                        >
                            Open ↗
                        </a>
                    </label>
                    {data.trial.on && (
                        <div className="grid gap-4 sm:grid-cols-2">
                            {limits.map((l) => (
                                <label key={l.key} className="block text-sm">
                                    <span className="font-medium">{l.label}</span>
                                    <input
                                        type="number"
                                        className="field mt-1"
                                        min={l.min}
                                        max={l.max}
                                        required
                                        value={data.trial[l.key]}
                                        onChange={(e) =>
                                            setData('trial', { ...data.trial, [l.key]: Number(e.target.value) })
                                        }
                                    />
                                    {err[`trial.${l.key}`] && <span className="text-bad">{err[`trial.${l.key}`]}</span>}
                                </label>
                            ))}
                        </div>
                    )}
                </section>
                {sections.map((s) => (
                    <section key={s.key} className="card space-y-3 p-5">
                        <label className="flex items-center gap-3">
                            <input
                                type="checkbox"
                                className="size-4 accent-[var(--color-pri)]"
                                checked={data[s.key].on}
                                onChange={(e) => setData(s.key, { ...data[s.key], on: e.target.checked })}
                            />
                            <span>
                                <span className="font-semibold">{s.label}</span>
                                <span className="block text-xs text-mute">{s.help}</span>
                            </span>
                            <a
                                href={s.href}
                                target="_blank"
                                rel="noreferrer"
                                className="ml-auto text-sm whitespace-nowrap text-pri"
                            >
                                Open ↗
                            </a>
                        </label>
                        <label className="block text-sm">
                            <span className="font-medium">Title in search results</span>
                            <input
                                className="field mt-1"
                                maxLength={70}
                                value={data[s.key].title}
                                placeholder={defaults[s.key].title}
                                onChange={(e) => setData(s.key, { ...data[s.key], title: e.target.value })}
                            />
                            {err[`${s.key}.title`] && <span className="text-bad">{err[`${s.key}.title`]}</span>}
                        </label>
                        <label className="block text-sm">
                            <span className="font-medium">Description in search results</span>
                            <textarea
                                className="field mt-1"
                                rows={2}
                                maxLength={170}
                                value={data[s.key].description}
                                placeholder={defaults[s.key].description}
                                onChange={(e) => setData(s.key, { ...data[s.key], description: e.target.value })}
                            />
                            <span className="text-xs text-mute">{data[s.key].description.length}/170</span>
                            {err[`${s.key}.description`] && (
                                <span className="block text-bad">{err[`${s.key}.description`]}</span>
                            )}
                        </label>
                    </section>
                ))}
            </form>
        </AdminLayout>
    );
}
