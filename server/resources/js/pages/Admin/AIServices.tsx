import { router, useForm, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useState } from 'react';
import Icon from '@/components/Icon';
import AdminLayout from '@/layouts/AdminLayout';

const names = ['groq', 'gemini', 'claude'] as const;
type Name = (typeof names)[number];

interface Service {
    on: boolean;
    free: boolean;
    own_keys: boolean;
    students: boolean;
    teachers: boolean;
    people: number[] | null;
    per_day: number;
    key_url: string;
    steps_en: string;
    steps_bn: string;
}

interface Settings {
    student_ai: boolean;
    ai_practice_per_day: number;
    tutor_per_day: number;
    ai_monthly_tokens: number;
    groq_models: string[] | null;
    gemini_models: string[] | null;
    claude_model: string;
    claude_monthly_dollars: number;
    taka_per_dollar: number;
    services: Record<Name, Service>;
}

interface Person {
    id: number;
    name: string;
    role: string;
    contact: string;
}

interface ClaudeModel {
    id: string;
    name: string;
    input: number;
    output: number;
}

interface Props {
    settings: Settings;
    /** The end of each saved key, or nothing. The keys themselves never reach the page. */
    secrets: Record<Name, string>;
    people: Person[];
    env: {
        groq: boolean;
        gemini: boolean;
        groq_models: string[] | null;
        gemini_models: string[] | null;
    };
    claudeModels: ClaudeModel[];
    month: { dollars: number; tokens: number };
    modelProblems: { groq_models: string; gemini_models: string };
}

/** What each company allows. An admin can read the rule before turning a service on for students. */
const about: Record<Name, { title: string; company: string; rule: string; url: string }> = {
    groq: {
        title: 'Groq',
        company: 'Fast, with a free plan. Speaking practice needs it, because only Groq turns speech into text here.',
        rule: 'Groq says a person must be 18 or older to use it. If younger students use it through your site, following the law for children is your job.',
        url: 'https://console.groq.com/docs/legal/services-agreement',
    },
    gemini: {
        title: 'Gemini',
        company: 'From Google, with a free plan. It also reads book pages for the question pools.',
        rule: 'Google says 18 or older, and does not allow it on a website that people under 18 are likely to use. On the free plan, Google may use what is sent to improve its products, and people may read it.',
        url: 'https://ai.google.dev/gemini-api/terms',
    },
    claude: {
        title: 'Claude',
        company: 'From Anthropic. Every request costs money, so nobody uses it until you choose who.',
        rule: 'Anthropic allows students under 18 only with safeguards: check ages, filter and watch the answers, teach safe use, follow the privacy law for children and say so on the site. It works with an API key only. A Claude plan or a Gmail sign-in cannot be used on a website.',
        url: 'https://support.claude.com/en/articles/9307344-responsible-use-of-anthropic-s-models-guidelines-for-organizations-serving-minors',
    },
};

/** Who uses a service, in one line, so the page can be read without opening each one. */
function summary(s: Service) {
    if (!s.on) return 'Nobody uses it now.';
    const people = s.people?.length ?? 0;
    const who = [
        s.students && 'all students',
        s.teachers && 'all teachers and staff',
        people > 0 && (people === 1 ? '1 person' : `${people} people`),
    ].filter(Boolean);
    return `Students’ own keys: ${s.own_keys ? 'yes' : 'no'}. The site’s key: ${who.join(', ') || 'no one you chose'}.`;
}

const lines = (list: string[] | null) => (list ?? []).join('\n');
const list = (text: string) =>
    text
        .split('\n')
        .map((l) => l.trim())
        .filter(Boolean);

export default function AIServices({ settings, secrets, people, env, claudeModels, month, modelProblems }: Props) {
    const form = useForm({
        ...settings,
        groq_models: lines(settings.groq_models),
        gemini_models: lines(settings.gemini_models),
        groq_key: '',
        gemini_key: '',
        claude_key: '',
        clear: [] as Name[],
    });
    const { data, setData } = form;
    const errors = {
        ...usePage<{ errors: Record<string, string> }>().props.errors,
        ...form.errors,
    } as Record<string, string>;
    const [savedAt, setSavedAt] = useState('');
    const [open, setOpen] = useState<Record<string, boolean>>({});
    const [known, setKnown] = useState(people);
    const change = (name: Name, patch: Partial<Service>) =>
        setData('services', {
            ...data.services,
            [name]: { ...data.services[name], ...patch },
        });

    const save = () => {
        form.transform((d) => ({
            ...d,
            groq_models: list(d.groq_models),
            gemini_models: list(d.gemini_models),
        }));
        form.put('/admin/ai-services', {
            preserveScroll: true,
            preserveState: true,
            onError: (found) => {
                const wrong = names.filter((n) =>
                    Object.keys(found).some((k) => k.startsWith(`services.${n}.`) || k.startsWith(`${n}_`)),
                );
                setOpen((o) => ({
                    ...o,
                    ...Object.fromEntries(wrong.map((n) => [n, true])),
                }));
            },
            onSuccess: () => {
                form.setData({
                    ...form.data,
                    groq_key: '',
                    gemini_key: '',
                    claude_key: '',
                    clear: [],
                });
                setSavedAt(
                    new Date().toLocaleTimeString('en-US', {
                        hour: 'numeric',
                        minute: '2-digit',
                    }),
                );
            },
        });
    };

    /** The error for a list of models: from this save, or for a wrong name saved before that is still there. */
    const modelError = (name: 'groq_models' | 'gemini_models') =>
        errors[name] || (data[name] === lines(settings[name]) ? modelProblems[name] : '');

    return (
        <AdminLayout title="AI services">
            <h1 className="text-2xl font-bold">AI services · এআই সার্ভিস</h1>
            <p className="mt-1 max-w-3xl text-sm text-mute">
                Choose which AI services the site uses, who uses them, and how students get a key of their own. Press
                Save at the bottom. Changes work within a minute.
            </p>

            <form
                className="mt-5 max-w-4xl space-y-5"
                onSubmit={(e) => {
                    e.preventDefault();
                    save();
                }}
            >
                <section className="card space-y-4 p-5 sm:p-6">
                    <h2 className="text-lg font-bold">
                        For everyone{' '}
                        <span lang="bn" className="text-base font-normal text-mute">
                            সবার জন্য
                        </span>
                    </h2>
                    <Tick
                        label="AI for students"
                        help="The tutor, AI practice, photo questions, marking and IELTS scores. Off: no student can use any of them, not even with a key of their own."
                        checked={data.student_ai}
                        onChange={(v) => setData('student_ai', v)}
                    />
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field
                            label="AI practice sets per person per day"
                            error={errors.ai_practice_per_day}
                            help="On the site's keys. 0 means no limit."
                        >
                            <NumberBox
                                value={data.ai_practice_per_day}
                                max={1000}
                                onChange={(v) => setData('ai_practice_per_day', v)}
                            />
                        </Field>
                        <Field
                            label="Tutor questions per person per day"
                            error={errors.tutor_per_day}
                            help="On the site's keys. 0 means no limit."
                        >
                            <NumberBox
                                value={data.tutor_per_day}
                                max={1000}
                                onChange={(v) => setData('tutor_per_day', v)}
                            />
                        </Field>
                    </div>
                </section>

                {names.map((name) => {
                    const s = data.services[name];
                    const keyName = `${name}_key` as const;
                    const removed = data.clear.includes(name);
                    const fromEnv = name !== 'claude' && env[name];
                    const hasKey = !!data[keyName] || (!!secrets[name] && !removed) || fromEnv;
                    const someone = s.students || s.teachers || (s.people ?? []).length > 0;
                    const set = (patch: Partial<Service>) => change(name, patch);

                    return (
                        <section key={name} className="card p-5 sm:p-6" aria-labelledby={`${name}-title`}>
                            <div className="flex flex-wrap items-start justify-between gap-3">
                                <div className="min-w-0 flex-1">
                                    <h2
                                        id={`${name}-title`}
                                        className="flex flex-wrap items-center gap-2 text-lg font-bold"
                                    >
                                        {about[name].title}
                                        <span className={`chip ${s.on ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}>
                                            {s.on ? 'On' : 'Off'}
                                        </span>
                                        <span
                                            className={`chip ${s.free ? 'bg-pri-soft text-pri' : 'bg-warn-soft text-warn'}`}
                                        >
                                            {s.free ? 'Free' : 'Paid'}
                                        </span>
                                    </h2>
                                    <p className="mt-1 text-sm text-mute">{about[name].company}</p>
                                    <p className="mt-1 text-sm">{summary(s)}</p>
                                </div>
                                <button
                                    type="button"
                                    className="btn-soft"
                                    aria-expanded={!!open[name]}
                                    onClick={() => setOpen({ ...open, [name]: !open[name] })}
                                >
                                    {open[name] ? 'Close' : 'Change'}
                                </button>
                            </div>

                            {open[name] && (
                                <div className="mt-4 space-y-6 border-t border-line pt-4">
                                    <div className="space-y-3">
                                        <Tick
                                            label={`Use ${about[name].title}`}
                                            help="Off: nothing on the site uses it."
                                            checked={s.on}
                                            onChange={(v) => set({ on: v })}
                                        />
                                        <fieldset className="flex flex-wrap items-center gap-x-5 gap-y-2 text-sm">
                                            <legend className="sr-only">Free or paid</legend>
                                            {([true, false] as const).map((free) => (
                                                <label
                                                    key={String(free)}
                                                    className="flex min-h-11 items-center gap-2 sm:min-h-0"
                                                >
                                                    <input
                                                        type="radio"
                                                        name={`${name}-free`}
                                                        checked={s.free === free}
                                                        onChange={() => set({ free })}
                                                    />
                                                    {free
                                                        ? 'Free: a key costs nothing'
                                                        : 'Paid: the owner of the key pays'}
                                                </label>
                                            ))}
                                        </fieldset>
                                        <p className="rounded-xl bg-warn-soft p-3 text-sm">
                                            <b>Age rule.</b> {about[name].rule}{' '}
                                            <a
                                                href={about[name].url}
                                                target="_blank"
                                                rel="noopener noreferrer"
                                                className="font-medium text-pri underline"
                                            >
                                                Read the rule
                                            </a>
                                        </p>
                                    </div>

                                    <Group title="Students add their own key" bn="শিক্ষার্থীর নিজের কী">
                                        <Tick
                                            label="Show it to students, with the steps below"
                                            help="Each student who adds a key uses it for their own account only."
                                            checked={s.own_keys}
                                            onChange={(v) => set({ own_keys: v })}
                                        />
                                        <Field
                                            label="Page where a key is made"
                                            error={errors[`services.${name}.key_url`]}
                                        >
                                            <input
                                                className="field"
                                                type="url"
                                                value={s.key_url}
                                                onChange={(e) => set({ key_url: e.target.value })}
                                            />
                                        </Field>
                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <Field
                                                label="Steps in English"
                                                error={errors[`services.${name}.steps_en`]}
                                                help="One step a line. The site adds the link before them, and “Paste the key here and press Save” after them."
                                            >
                                                <textarea
                                                    className="field"
                                                    rows={6}
                                                    value={s.steps_en}
                                                    onChange={(e) => set({ steps_en: e.target.value })}
                                                />
                                            </Field>
                                            <Field
                                                label="Steps in Bangla · বাংলায় ধাপ"
                                                error={errors[`services.${name}.steps_bn`]}
                                            >
                                                <textarea
                                                    lang="bn"
                                                    className="field"
                                                    rows={6}
                                                    value={s.steps_bn}
                                                    onChange={(e) => set({ steps_bn: e.target.value })}
                                                />
                                            </Field>
                                        </div>
                                    </Group>

                                    <Group title="The site's key" bn="সাইটের কী">
                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <Field
                                                label={`${about[name].title} API key`}
                                                error={errors[keyName]}
                                                help={
                                                    fromEnv && !secrets[name]
                                                        ? 'Now from the server’s .env file. A key saved here is used instead.'
                                                        : 'Kept encrypted, and never shown again.'
                                                }
                                            >
                                                <input
                                                    type="password"
                                                    autoComplete="off"
                                                    className="field"
                                                    placeholder={
                                                        secrets[name]
                                                            ? `Saved (${secrets[name]}). Leave empty to keep it.`
                                                            : 'Not set'
                                                    }
                                                    value={data[keyName]}
                                                    disabled={removed}
                                                    onChange={(e) => setData(keyName, e.target.value)}
                                                />
                                            </Field>
                                            {name === 'claude' ? (
                                                <Field
                                                    label="Claude model"
                                                    error={errors.claude_model}
                                                    help="Prices are in US dollars for a million tokens: what is sent, then what is written. Haiku is the cheapest. Students’ own Claude keys use this model too."
                                                >
                                                    <select
                                                        className="field"
                                                        value={data.claude_model}
                                                        onChange={(e) => setData('claude_model', e.target.value)}
                                                    >
                                                        {claudeModels.map((m) => (
                                                            <option key={m.id} value={m.id}>
                                                                {m.name} (${m.input} / ${m.output})
                                                            </option>
                                                        ))}
                                                    </select>
                                                </Field>
                                            ) : (
                                                <Field
                                                    label={`${about[name].title} model IDs (optional)`}
                                                    error={modelError(`${name}_models`)}
                                                    help={`One per line, best first. Students’ own keys use these too. Empty uses: ${env[`${name}_models`]?.join(', ') || 'the defaults'}`}
                                                >
                                                    <textarea
                                                        className="field font-mono text-xs"
                                                        rows={2}
                                                        value={data[`${name}_models`]}
                                                        onChange={(e) => setData(`${name}_models`, e.target.value)}
                                                    />
                                                </Field>
                                            )}
                                        </div>
                                        {secrets[name] && (
                                            <label className="flex items-center gap-2 text-sm text-mute">
                                                <input
                                                    type="checkbox"
                                                    checked={removed}
                                                    onChange={(e) =>
                                                        setData(
                                                            'clear',
                                                            e.target.checked
                                                                ? [...data.clear, name]
                                                                : data.clear.filter((c) => c !== name),
                                                        )
                                                    }
                                                />
                                                Remove the saved key
                                            </label>
                                        )}
                                        {(secrets[name] || fromEnv) && <TestKey name={name} />}
                                    </Group>

                                    <Group title="Who may use the site's key" bn="সাইটের কী কে ব্যবহার করবে">
                                        <p className="text-sm text-mute">
                                            {name === 'claude'
                                                ? 'People you choose here get Claude first. Automatic work, such as filling question pools, never uses it.'
                                                : 'A student with a key of their own uses that instead. The site’s own work, such as writing questions, always uses this key.'}
                                        </p>
                                        <Tick
                                            label="All students"
                                            checked={s.students}
                                            onChange={(v) => set({ students: v })}
                                        />
                                        <Tick
                                            label="All teachers and other staff"
                                            checked={s.teachers}
                                            onChange={(v) => set({ teachers: v })}
                                        />
                                        <PeoplePicker
                                            id={`${name}-people`}
                                            picked={s.people ?? []}
                                            known={known}
                                            onPick={(p) => {
                                                setKnown((k) => (k.some((x) => x.id === p.id) ? k : [...k, p]));
                                                set({ people: [...(s.people ?? []), p.id] });
                                            }}
                                            onRemove={(id) =>
                                                set({
                                                    people: (s.people ?? []).filter((x) => x !== id),
                                                })
                                            }
                                        />
                                        {s.on && someone && !hasKey && (
                                            <p className="text-sm text-warn">
                                                Add the site's key above, or the people you chose cannot use it.
                                            </p>
                                        )}
                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <Field
                                                label="Requests per person in 24 hours"
                                                error={errors[`services.${name}.per_day`]}
                                                help="0 means no limit. One tutor answer is one request. A practice set takes a few."
                                            >
                                                <NumberBox
                                                    value={s.per_day}
                                                    max={10_000}
                                                    onChange={(v) => set({ per_day: v })}
                                                />
                                            </Field>
                                            {name === 'claude' && (
                                                <>
                                                    <Field
                                                        label="Most to spend in a month (US dollars)"
                                                        error={errors.claude_monthly_dollars}
                                                        help={`Spent this month: $${month.dollars.toFixed(2)}, about ৳${Math.round(month.dollars * data.taka_per_dollar)}. Claude stops when the limit is reached. Set a limit in the Claude Console too.`}
                                                    >
                                                        <NumberBox
                                                            value={data.claude_monthly_dollars}
                                                            min={1}
                                                            max={10_000}
                                                            step="0.5"
                                                            onChange={(v) => setData('claude_monthly_dollars', v)}
                                                        />
                                                    </Field>
                                                    <Field
                                                        label="Taka for one US dollar"
                                                        error={errors.taka_per_dollar}
                                                        help="Used to show the cost in taka. Change it when the rate changes."
                                                    >
                                                        <NumberBox
                                                            value={data.taka_per_dollar}
                                                            min={1}
                                                            max={10_000}
                                                            step="0.01"
                                                            onChange={(v) => setData('taka_per_dollar', v)}
                                                        />
                                                    </Field>
                                                </>
                                            )}
                                        </div>
                                    </Group>
                                </div>
                            )}
                        </section>
                    );
                })}

                <section className="card p-5 sm:p-6">
                    <Field
                        label="Monthly token budget for Groq and Gemini together"
                        error={errors.ai_monthly_tokens}
                        help={`Used this month: ${month.tokens.toLocaleString('en-US')} tokens. The site's keys stop when the budget is reached. Students' own keys go on working. 0 means no budget. Claude has its own limit in dollars.`}
                    >
                        <NumberBox
                            value={data.ai_monthly_tokens}
                            max={2_000_000_000}
                            onChange={(v) => setData('ai_monthly_tokens', v)}
                        />
                    </Field>
                </section>

                <div className="sticky bottom-[var(--tabbar)] z-10 flex items-center justify-end gap-3 bg-bg/90 py-3 backdrop-blur">
                    <span role="status" className="text-sm">
                        {form.processing ? (
                            <span className="text-mute">Saving…</span>
                        ) : form.hasErrors ? (
                            <span className="text-bad">Not saved. Fix what is marked in red.</span>
                        ) : form.isDirty ? (
                            <span className="text-warn">Not saved yet</span>
                        ) : (
                            savedAt && (
                                <span className="flex items-center gap-1.5 rounded-full bg-pri-soft px-3 py-1.5 font-semibold text-pri">
                                    <Icon name="check" className="size-5" />
                                    Saved at {savedAt}
                                </span>
                            )
                        )}
                    </span>
                    <button className="btn-pri shrink-0" disabled={form.processing}>
                        Save
                    </button>
                </div>
            </form>
        </AdminLayout>
    );
}

function TestKey({ name }: { name: Name }) {
    const [testing, setTesting] = useState(false);
    return (
        <div className="flex flex-wrap items-center gap-3">
            <button
                type="button"
                className="btn-soft"
                disabled={testing}
                onClick={() =>
                    router.post(
                        '/admin/ai-services/test',
                        { service: name },
                        {
                            preserveScroll: true,
                            preserveState: true,
                            onStart: () => setTesting(true),
                            onFinish: () => setTesting(false),
                        },
                    )
                }
            >
                {testing ? 'Testing…' : 'Test the saved key'}
            </button>
            <span className="text-xs text-mute">Sends one tiny request, also while the service is off.</span>
        </div>
    );
}

/** Finds people by name, email or phone, and lists those who may use a service. */
function PeoplePicker({
    id,
    picked,
    known,
    onPick,
    onRemove,
}: {
    id: string;
    picked: number[];
    known: Person[];
    onPick: (person: Person) => void;
    onRemove: (id: number) => void;
}) {
    const [q, setQ] = useState('');
    const [found, setFound] = useState<Person[] | null>(null);
    useEffect(() => {
        setFound(null);
        if (q.trim().length < 2) return;
        const stop = new AbortController();
        const timer = setTimeout(() => {
            fetch(`/admin/ai-services/people?q=${encodeURIComponent(q)}`, {
                headers: { Accept: 'application/json' },
                signal: stop.signal,
            })
                .then((r) => r.json())
                .then((d) => setFound(d.people ?? []))
                .catch(() => {});
        }, 250);
        return () => {
            clearTimeout(timer);
            stop.abort();
        };
    }, [q]);
    const line = (p: Person) => [p.role.replace('_', ' '), p.contact].filter(Boolean).join(', ');
    const choices = found?.filter((p) => !picked.includes(p.id));

    return (
        <div>
            <label className="label" htmlFor={id}>
                And these people
            </label>
            {picked.length > 0 && (
                <ul className="mb-2 flex flex-wrap gap-2">
                    {picked.map((userID) => {
                        const p = known.find((k) => k.id === userID);
                        return (
                            <li
                                key={userID}
                                className="flex items-center gap-2 rounded-full bg-pri-soft py-1 pl-3 pr-1 text-sm"
                            >
                                <span>
                                    {p?.name ?? `#${userID}`}
                                    {p && <span className="text-mute"> ({line(p)})</span>}
                                </span>
                                <button
                                    type="button"
                                    className="grid size-8 place-items-center rounded-full hover:bg-bad-soft hover:text-bad"
                                    aria-label={`Remove ${p?.name ?? userID}`}
                                    onClick={() => onRemove(userID)}
                                >
                                    <Icon name="close" className="size-4" />
                                </button>
                            </li>
                        );
                    })}
                </ul>
            )}
            <input
                id={id}
                className="field"
                type="search"
                placeholder="Search by name, email or phone"
                value={q}
                onChange={(e) => setQ(e.target.value)}
                // Enter searches here; it must not save the page.
                onKeyDown={(e) => e.key === 'Enter' && e.preventDefault()}
            />
            {choices && (
                <ul className="card mt-1 max-h-60 divide-y divide-line overflow-auto text-sm">
                    {choices.length === 0 && <li className="p-3 text-mute">Nobody else found.</li>}
                    {choices.map((p) => (
                        <li key={p.id}>
                            <button
                                type="button"
                                className="min-h-11 w-full px-3 py-2 text-left hover:bg-pri-soft"
                                onClick={() => {
                                    onPick(p);
                                    setQ('');
                                }}
                            >
                                {p.name} <span className="text-xs text-mute">{line(p)}</span>
                            </button>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}

function Group({ title, bn, children }: { title: string; bn: string; children: ReactNode }) {
    return (
        <div className="space-y-4">
            <h3 className="font-semibold">
                {title}{' '}
                <span lang="bn" className="text-sm font-normal text-mute">
                    {bn}
                </span>
            </h3>
            {children}
        </div>
    );
}

function Field({
    label,
    error,
    help,
    children,
}: {
    label: string;
    error?: string;
    help?: string;
    children: ReactNode;
}) {
    return (
        <label className="block">
            <span className="label">{label}</span>
            {children}
            {help && <span className="mt-1 block text-xs text-mute">{help}</span>}
            {error && <span className="mt-1 block text-sm text-bad">{error}</span>}
        </label>
    );
}

function Tick({
    label,
    help,
    checked,
    onChange,
}: {
    label: string;
    help?: string;
    checked: boolean;
    onChange: (v: boolean) => void;
}) {
    return (
        <label className="flex items-start gap-3">
            <input
                type="checkbox"
                role="switch"
                checked={checked}
                onChange={(e) => onChange(e.target.checked)}
                className="size-5 shrink-0 accent-[var(--color-pri)]"
            />
            <span className="text-sm font-medium">
                {label}
                {help && <span className="mt-0.5 block text-xs font-normal text-mute">{help}</span>}
            </span>
        </label>
    );
}

function NumberBox({
    value,
    min = 0,
    max,
    step,
    onChange,
}: {
    value: number;
    min?: number;
    max: number;
    step?: string;
    onChange: (v: number) => void;
}) {
    return (
        <input
            type="number"
            className="field"
            min={min}
            max={max}
            step={step}
            value={value}
            onChange={(e) => onChange(Number(e.target.value))}
        />
    );
}
