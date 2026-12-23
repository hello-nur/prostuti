import { useForm } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';

type Mode = 'auto' | 'show' | 'hide';

interface Wording {
    en: string;
    bn: string;
}

interface Portal {
    getting_started: boolean;
    step_group: Wording;
    step_placement: Wording;
    step_dose: Wording;
    step_school: Wording;
    pages: Record<string, Mode>;
    league_min: number;
    language: string;
    theme: string;
}

interface MenuPage {
    path: string;
    en: string;
    bn: string;
    who: string;
    rule: string;
    hidden_from: string[];
}

const steps = [
    { key: 'step_group', about: 'Ticks itself once a group is picked.' },
    { key: 'step_placement', about: 'Optional. Ticks after the level test.' },
    { key: 'step_dose', about: 'Ticks after the first finished Daily Dose.' },
    { key: 'step_school', about: 'Not shown to job, IELTS and English groups.' },
] as const;

const modes: [Mode, string][] = [
    ['auto', 'Automatic'],
    ['show', 'Always show'],
    ['hide', 'Always hide'],
];

/** Says where the page is missing from the menu now, from what was last saved. */
function status(page: MenuPage, groups: number) {
    const n = page.hidden_from.length;
    if (n === 0) return { text: 'Shown now', tone: 'text-ok' };
    if (n === groups) return { text: 'Hidden from every group now', tone: 'text-warn' };
    return { text: `Hidden from ${n} of ${groups} groups now`, tone: 'text-warn' };
}

export default function StudentPortal({
    portal,
    defaults,
    pages,
    groups,
}: {
    portal: Portal;
    defaults: Portal;
    pages: MenuPage[];
    groups: number;
}) {
    const form = useForm({ ...portal });
    const { data, setData } = form;
    const errors = form.errors as Record<string, string>;

    return (
        <AdminLayout title="Student portal">
            <form
                className="max-w-4xl space-y-6"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/admin/student-portal', { preserveScroll: true });
                }}
            >
                <div className="flex flex-wrap items-end justify-between gap-3">
                    <div>
                        <h1 className="text-2xl font-bold">Student portal · শিক্ষার্থীর পাতা</h1>
                        <p className="mt-1 text-sm text-mute">
                            Choose what students see in their menu and on Home. Changes show within a minute.
                        </p>
                    </div>
                    <button className="btn-pri" disabled={form.processing}>
                        Save
                    </button>
                </div>

                <section className="card p-5">
                    <label className="block text-sm">
                        <span className="block font-medium">Language for new students · নতুন শিক্ষার্থীর ভাষা</span>
                        <select
                            className="field mt-1 max-w-60"
                            value={data.language}
                            onChange={(e) => setData('language', e.target.value)}
                        >
                            <option value="bn">বাংলা (Bangla)</option>
                            <option value="en">English</option>
                        </select>
                        <span className="mt-1 block text-mute">
                            Student, parent and sign-in pages open in this language until the person picks one
                            themselves, on the sign-in page, in the account menu or on their profile. The admin panel
                            stays in English.
                        </span>
                        {errors.language && <span className="block text-bad">{errors.language}</span>}
                    </label>
                    <label className="mt-4 block text-sm">
                        <span className="block font-medium">Light or dark for new students · নতুন শিক্ষার্থীর থিম</span>
                        <select
                            className="field mt-1 max-w-60"
                            value={data.theme || 'auto'}
                            onChange={(e) => setData('theme', e.target.value)}
                        >
                            <option value="auto">Same as their phone or computer</option>
                            <option value="light">Light</option>
                            <option value="dark">Dark</option>
                        </select>
                        <span className="mt-1 block text-mute">
                            Used until the person presses the light or dark button or picks a theme on their profile.
                        </span>
                        {errors.theme && <span className="block text-bad">{errors.theme}</span>}
                    </label>
                </section>

                <section className="card p-5" aria-labelledby="menu-pages">
                    <h2 id="menu-pages" className="font-semibold">
                        Menu pages · মেনুর পাতা
                    </h2>
                    <p className="mt-1 text-sm text-mute">
                        Automatic hides a page while it has nothing for the student&apos;s group, and shows it by itself
                        once it does. The page still opens by its address. Each page also keeps to the students named
                        under it.
                    </p>
                    {errors.pages && <p className="mt-2 text-sm text-bad">{errors.pages}</p>}
                    <ul className="mt-4 divide-y divide-line">
                        {pages.map((p) => {
                            const now = status(p, groups);

                            return (
                                <li key={p.path} className="flex flex-wrap items-center gap-x-4 gap-y-2 py-3">
                                    <div className="min-w-60 flex-1">
                                        <a
                                            href={p.path}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="font-medium hover:text-pri hover:underline"
                                        >
                                            {p.en} · {p.bn}
                                        </a>
                                        <p className="text-sm text-mute">
                                            {p.who}. Automatic shows it when: {p.rule}.
                                        </p>
                                        <p className={`text-sm ${now.tone}`} title={p.hidden_from.join(', ')}>
                                            {now.text}
                                        </p>
                                    </div>
                                    <select
                                        className="field w-auto"
                                        aria-label={`Show ${p.en}`}
                                        value={data.pages[p.path] ?? 'auto'}
                                        onChange={(e) =>
                                            setData('pages', { ...data.pages, [p.path]: e.target.value as Mode })
                                        }
                                    >
                                        {modes.map(([key, label]) => (
                                            <option key={key} value={key}>
                                                {label}
                                            </option>
                                        ))}
                                    </select>
                                </li>
                            );
                        })}
                    </ul>
                </section>

                <section className="card p-5" aria-labelledby="first-visit">
                    <h2 id="first-visit" className="font-semibold">
                        First visit checklist · শুরুর ধাপ
                    </h2>
                    <label className="mt-3 flex items-start gap-2 text-sm">
                        <input
                            type="checkbox"
                            className="mt-0.5 size-4"
                            checked={data.getting_started}
                            onChange={(e) => setData('getting_started', e.target.checked)}
                        />
                        <span>
                            Show the checklist on Home
                            <span className="block text-mute">
                                It goes away when the student finishes the steps or closes it.
                            </span>
                        </span>
                    </label>
                    <div className="mt-4 space-y-4">
                        {steps.map((s, i) => (
                            <fieldset key={s.key} disabled={!data.getting_started} className="disabled:opacity-60">
                                <legend className="text-sm font-medium">
                                    Step {i + 1}: {defaults[s.key].en}
                                </legend>
                                <p className="text-sm text-mute">{s.about}</p>
                                <div className="mt-1.5 grid gap-2 sm:grid-cols-2">
                                    <input
                                        className="field"
                                        aria-label={`Step ${i + 1} in English`}
                                        maxLength={120}
                                        required
                                        value={data[s.key].en}
                                        onChange={(e) => setData(s.key, { ...data[s.key], en: e.target.value })}
                                    />
                                    <input
                                        className="field"
                                        lang="bn"
                                        aria-label={`Step ${i + 1} in Bangla`}
                                        maxLength={120}
                                        required
                                        value={data[s.key].bn}
                                        onChange={(e) => setData(s.key, { ...data[s.key], bn: e.target.value })}
                                    />
                                </div>
                                {errors[s.key] && <p className="mt-1 text-sm text-bad">{errors[s.key]}</p>}
                            </fieldset>
                        ))}
                    </div>
                </section>

                <section className="card p-5">
                    <label className="block text-sm">
                        <span className="block font-medium">Smallest league to show · সবচেয়ে ছোট লিগ</span>
                        <input
                            type="number"
                            className="field mt-1 max-w-40"
                            min={1}
                            max={50}
                            value={data.league_min}
                            onChange={(e) => setData('league_min', Number(e.target.value))}
                        />
                        <span className="mt-1 block text-mute">
                            Until a weekly league has this many students, the Leaderboard shows the national board
                            instead of a table of one or two. Default {defaults.league_min}.
                        </span>
                        {errors.league_min && <span className="block text-bad">{errors.league_min}</span>}
                    </label>
                </section>
            </form>
        </AdminLayout>
    );
}
