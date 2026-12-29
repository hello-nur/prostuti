import { router, useForm, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useRef, useState } from 'react';
import Icon from '@/components/Icon';
import AdminLayout from '@/layouts/AdminLayout';
import AIParts from './AIParts';

const names = ['groq', 'gemini', 'claude'] as const;
type Name = (typeof names)[number];

interface Service {
    on: boolean;
    free: boolean;
    own_keys: boolean;
    students: boolean;
    teachers: boolean;
    people: ID[] | null;
    /** Whether "all students" means only those who are 18 or older. */
    adults_only: boolean;
    per_day: number;
    key_url: string;
    steps_en: string;
    steps_bn: string;
}

/** A service an admin added. A new one has no key until it is saved, and api_key and clear_key only go to the server. */
interface Added {
    key: string;
    /** What the page calls a new one until then. */
    ref: string;
    title: string;
    address: string;
    model: string;
    /** More models to ask when that one fails, one per line. */
    more_models: string;
    photos: boolean;
    input: number;
    output: number;
    monthly_dollars: number;
    /** Whether the service also answers without a key. */
    no_key: boolean;
    api_key: string;
    clear_key?: boolean;
    service: Service;
}

/** One person's own limit for the site's keys in 24 hours. */
interface PersonLimit {
    id: ID;
    per_day: number;
}

interface Limits {
    students: number;
    plus: number;
    teachers: number;
    people: PersonLimit[] | null;
}

interface Settings {
    student_ai: boolean;
    ai_limits: Limits;
    ai_text_only: boolean;
    ai_practice_per_day: number;
    tutor_per_day: number;
    ai_monthly_tokens: number;
    groq_models: string[] | null;
    gemini_models: string[] | null;
    claude_model: string;
    claude_monthly_dollars: number;
    taka_per_dollar: number;
    services: Record<Name, Service>;
    added: (Omit<Added, 'more_models' | 'ref'> & { more_models: string[] | null })[];
    ai_parts: Record<string, string[]> | null;
}

interface Person {
    id: ID;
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
    secrets: Record<string, string>;
    people: Person[];
    env: {
        groq: boolean;
        gemini: boolean;
        groq_models: string[] | null;
        gemini_models: string[] | null;
    };
    claudeModels: ClaudeModel[];
    /** What each paid service spent this month, and the tokens Groq and Gemini used. */
    month: { dollars: Record<string, number>; tokens: number };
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

const blank: Added = {
    key: '',
    ref: '',
    title: '',
    address: '',
    model: '',
    more_models: '',
    photos: false,
    input: 0,
    output: 0,
    monthly_dollars: 5,
    no_key: false,
    api_key: '',
    service: {
        on: true,
        free: false,
        own_keys: false,
        students: false,
        teachers: false,
        people: [],
        adults_only: false,
        per_day: 50,
        key_url: '',
        steps_en: '',
        steps_bn: '',
    },
};

/** Services with their details filled in. Any other one can be added by hand. Prices are in US dollars for a million tokens. */
const starters: { name: string; about: string; fill: Added }[] = [
    {
        name: 'ChatGPT',
        about: 'From OpenAI, paid',
        // https://developers.openai.com/api/docs/pricing
        fill: {
            ...blank,
            title: 'ChatGPT',
            address: 'https://api.openai.com/v1',
            model: 'gpt-6-luna',
            photos: true,
            input: 0.1,
            output: 0.5,
            service: {
                ...blank.service,
                key_url: 'https://platform.openai.com/api-keys',
                steps_en:
                    'Make an account and sign in.\nOpen Billing and buy credit. A ChatGPT Plus plan does not count.\nOpen API keys and click “Create new secret key”.\nCopy the key. It starts with sk-.',
                steps_bn:
                    'একটি অ্যাকাউন্ট খুলে সাইন ইন করো।\nBilling খুলে ক্রেডিট কেনো। ChatGPT Plus প্ল্যান দিয়ে হবে না।\nAPI keys খুলে “Create new secret key” চাপো।\nকী-টি কপি করো। এটি sk- দিয়ে শুরু হয়।',
            },
        },
    },
    {
        name: 'DeepSeek',
        about: 'Paid, low price',
        // The price at busy hours: https://api-docs.deepseek.com/quick_start/pricing
        fill: {
            ...blank,
            title: 'DeepSeek',
            address: 'https://api.deepseek.com',
            model: 'deepseek-flash',
            input: 0.3,
            output: 1.2,
            service: {
                ...blank.service,
                key_url: 'https://platform.deepseek.com/api_keys',
                steps_en:
                    'Make an account and sign in.\nOpen Top up and add credit.\nOpen API keys and make a new key.\nCopy the key.',
                steps_bn:
                    'একটি অ্যাকাউন্ট খুলে সাইন ইন করো।\nTop up খুলে ক্রেডিট যোগ করো।\nAPI keys খুলে নতুন কী বানাও।\nকী-টি কপি করো।',
            },
        },
    },
    {
        name: 'OpenRouter',
        about: 'Many models, some free',
        fill: {
            ...blank,
            title: 'OpenRouter',
            address: 'https://openrouter.ai/api/v1',
            model: 'openrouter/free',
            service: {
                ...blank.service,
                free: true,
                key_url: 'https://openrouter.ai/keys',
                steps_en:
                    'Make an account and sign in.\nMake a new API key and give it any name.\nCopy the key. It starts with sk-or-.',
                steps_bn:
                    'একটি অ্যাকাউন্ট খুলে সাইন ইন করো।\nনতুন API key বানাও এবং যেকোনো একটি নাম দাও।\nকী-টি কপি করো। এটি sk-or- দিয়ে শুরু হয়।',
            },
        },
    },
    {
        name: 'Kilo',
        about: 'Free models that change over time',
        // https://kilo.ai/docs/gateway/models-and-providers
        fill: {
            ...blank,
            title: 'Kilo',
            address: 'https://ai-gateway.kilo.ai/api/v1',
            // Kilo's own kilo-auto/free is not here: it also picks NVIDIA's free models, which are for trying out only.
            model: 'reflection/beam-contributor',
            no_key: true,
            more_models: 'particle-ai/particle-1:free',
            service: {
                ...blank.service,
                free: true,
                adults_only: true,
                key_url: 'https://app.kilo.ai/profile',
                steps_en:
                    'Make a free account and sign in.\nOpen “Personal access tokens” and make a new token.\nFor how long it works, choose 1 year.\nCopy it at once. It starts with kilo_pat_.',
                steps_bn:
                    'একটি ফ্রি অ্যাকাউন্ট খুলে সাইন ইন করো।\n“Personal access tokens” খুলে নতুন একটি টোকেন বানাও।\nমেয়াদ ১ বছর বেছে নাও।\nসঙ্গে সঙ্গে কপি করো। এটি kilo_pat_ দিয়ে শুরু হয়।',
            },
        },
    },
    { name: 'Another service', about: 'Fill in the details yourself', fill: blank },
];

/** What the companies of added services allow, by the end of their address. */
const addedRules: Record<string, { rule: string; url?: string }> = {
    'openai.com': {
        rule: 'OpenAI allows students under 18 only with safeguards: follow the law for children, filter and watch the answers, and say that AI is used. It does not allow personal data of children under 13. A ChatGPT plan cannot be used on a website, only an API key.',
        url: 'https://developers.openai.com/api/docs/guides/safety-checks/under-18-api-guidance',
    },
    'kilo.ai': {
        rule: 'Kilo says a person must be 18 or older, may have only one account, and that you answer for your students following its terms. The companies behind its free models may keep what is sent and use it to improve their services, so nobody should send personal details.',
        url: 'https://kilo.ai/terms',
    },
};

const hostOf = (address: string) => address.replace(/^https:\/\//, '').split('/')[0];
const sameHost = (a: string, b: string) => hostOf(a) === hostOf(b);

/** What stands for a service that is not added yet, in the lists of the parts. */
const toAdd = (name: string) => `add:${name}`;

function ruleOf(address: string) {
    const host = hostOf(address);
    const known = Object.keys(addedRules).find((end) => host === end || host.endsWith(`.${end}`));
    return known
        ? addedRules[known]
        : {
              rule: 'Read this company’s terms before you show it to students. Many AI companies ask that people are 18 or older.',
          };
}

/** Who uses a service, in one line, so the page can be read without opening each one. */
function summary(s: Service) {
    if (!s.on) return 'Nobody uses it now.';
    const people = s.people?.length ?? 0;
    const who = [
        s.students && (s.adults_only ? 'students who are 18 or older' : 'all students'),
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

/** What the form starts from, and goes back to after each save. */
const start = (settings: Settings) => ({
    ...settings,
    groq_models: lines(settings.groq_models),
    gemini_models: lines(settings.gemini_models),
    added: settings.added.map((a) => ({ ...a, ref: '', more_models: lines(a.more_models) })),
    ai_parts: settings.ai_parts ?? {},
    groq_key: '',
    gemini_key: '',
    claude_key: '',
    clear: [] as Name[],
    remove: [] as string[],
});

export default function AIServices({ settings, secrets, people, env, claudeModels, month, modelProblems }: Props) {
    const form = useForm(start(settings));
    const { data, setData } = form;
    const errors = {
        ...usePage<{ errors: Record<string, string> }>().props.errors,
        ...form.errors,
    } as Record<string, string>;
    const [savedAt, setSavedAt] = useState('');
    const [open, setOpen] = useState<Record<string, boolean>>({});
    const [adding, setAdding] = useState(false);
    const [known, setKnown] = useState(people);
    const change = (name: Name, patch: Partial<Service>) =>
        setData('services', {
            ...data.services,
            [name]: { ...data.services[name], ...patch },
        });
    const changeAdded = (at: number, patch: Partial<Added>) =>
        setData(
            'added',
            data.added.map((a, i) => (i === at ? { ...a, ...patch } : a)),
        );
    /** A new service has no key yet, so the page calls it by a name of its own. New ones are always at the end. */
    const made = useRef(0);
    const cardOf = (a: Added) => a.key || a.ref;
    const limits = data.ai_limits;
    const limitPeople = limits.people ?? [];
    const setLimits = (patch: Partial<Limits>) => setData('ai_limits', { ...limits, ...patch });
    const learn = (p: Person) => setKnown((k) => (k.some((x) => x.id === p.id) ? k : [...k, p]));

    const add = (fill: Added) => {
        const ref = `new-${++made.current}`;
        setData('added', [...data.added, { ...fill, ref }]);
        setOpen({ ...open, [ref]: true });
        setAdding(false);
    };
    /** Saves what was chosen for the parts. A service that was not added yet gets its card now. */
    const chooseParts = (chosen: Record<string, string[]>) => {
        const added = [...data.added];
        const opened: Record<string, boolean> = {};
        const ai_parts = Object.fromEntries(
            Object.entries(chosen).map(([part, keys]) => [
                part,
                keys.map((key) => {
                    const starter = starters.find((one) => key === toAdd(one.name));
                    if (!starter) return key;
                    const ref = `new-${++made.current}`;
                    added.push({ ...starter.fill, ref });
                    // Its card opens only where something is left to fill in.
                    opened[ref] = !starter.fill.no_key;
                    return ref;
                }),
            ]),
        );
        setData({ ...data, added, ai_parts });
        setOpen({ ...open, ...opened });
    };
    const remove = (at: number) => {
        const { key, title } = data.added[at];
        if (key && !window.confirm(`Remove ${title}? When you press Save, the keys students saved for it are deleted.`))
            return;
        setData({
            ...data,
            added: data.added.filter((_, i) => i !== at),
            remove: key ? [...data.remove, key] : data.remove,
        });
    };

    const save = () => {
        form.transform((d) => ({
            ...d,
            groq_models: list(d.groq_models),
            gemini_models: list(d.gemini_models),
            added: d.added.map((a) => ({ ...a, more_models: list(a.more_models) })),
        }));
        form.put('/admin/ai-services', {
            preserveScroll: true,
            preserveState: true,
            onError: (found) => {
                const wrong = names.filter((n) =>
                    Object.keys(found).some((k) => k.startsWith(`services.${n}.`) || k.startsWith(`${n}_`)),
                );
                const wrongAdded = data.added
                    .filter((_, i) => Object.keys(found).some((k) => k.startsWith(`added.${i}.`)))
                    .map(cardOf);
                setOpen((o) => ({
                    ...o,
                    ...Object.fromEntries([...wrong, ...wrongAdded].map((n) => [n, true])),
                }));
            },
            onSuccess: (page) => {
                // A service that was new now has its key.
                const fresh = start((page.props as unknown as Props).settings);
                form.setDefaults(fresh);
                form.setData(fresh);
                setOpen((o) => ({
                    ...o,
                    ...Object.fromEntries(
                        fresh.added.map((a, i) => [a.key, o[a.key] ?? o[data.added[i]?.ref] ?? false]),
                    ),
                }));
                setSavedAt(
                    new Date().toLocaleTimeString('en-US', {
                        hour: 'numeric',
                        minute: '2-digit',
                    }),
                );
            },
        });
    };

    /** The services as they are on the page now, and those that can still be added, for choosing one for a part of the site. */
    const choices = [
        ...names.map((name) => ({
            key: name as string,
            title: about[name].title,
            ...data.services[name],
            hasKey:
                !!data[`${name}_key`] ||
                (!!secrets[name] && !data.clear.includes(name)) ||
                (name !== 'claude' && env[name]),
            photos: true,
        })),
        ...data.added.map((a) => ({
            key: cardOf(a),
            title: a.title || 'New service',
            ...a.service,
            hasKey: !!a.api_key || (!!secrets[a.key] && !a.clear_key) || (a.no_key && a.service.free),
            photos: a.photos,
            unsaved: !a.key,
        })),
        ...starters
            .filter(({ fill }) => fill.address && !data.added.some((a) => sameHost(a.address, fill.address)))
            .map(({ name, fill }) => ({
                key: toAdd(name),
                title: fill.title,
                ...fill.service,
                hasKey: fill.no_key,
                photos: fill.photos,
                absent: true,
            })),
    ];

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
                    <Group title="Free AI each day" bn="প্রতিদিন ফ্রি এআই">
                        <p className="text-sm text-mute">
                            How many requests one person may send in 24 hours without a key of their own, for all AI on
                            the site together. One tutor question, practice set, photo or marked answer is one request.
                            A key of their own has no daily limit. 0 means no limit.
                        </p>
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="Each student" error={errors['ai_limits.students']}>
                                <NumberBox
                                    value={limits.students}
                                    max={10_000}
                                    onChange={(v) => setLimits({ students: v })}
                                />
                            </Field>
                            <Field label="Each student with Plus" error={errors['ai_limits.plus']}>
                                <NumberBox value={limits.plus} max={10_000} onChange={(v) => setLimits({ plus: v })} />
                                <span className="mt-1 block text-xs text-mute">
                                    0 or less than the free number gives them the free number. Read the terms of your AI
                                    company before you sell more AI: some do not allow it.
                                </span>
                            </Field>
                            <Field label="Each teacher or other staff" error={errors['ai_limits.teachers']}>
                                <NumberBox
                                    value={limits.teachers}
                                    max={10_000}
                                    onChange={(v) => setLimits({ teachers: v })}
                                />
                            </Field>
                        </div>
                        <Tick
                            label="Text only for students"
                            help="On: students without a key of their own cannot send photos, and speaking practice, which needs their voice, is closed to them. Teachers and other staff can still send both."
                            checked={data.ai_text_only}
                            onChange={(v) => setData('ai_text_only', v)}
                        />
                        <PeoplePicker
                            id="limit-people"
                            label="People with a limit of their own"
                            help="This number takes the place of every other daily limit for them. They still need a service below that they may use."
                            picked={limitPeople.map((p) => p.id)}
                            known={known}
                            onPick={(p) => {
                                learn(p);
                                setLimits({ people: [...limitPeople, { id: p.id, per_day: 50 }] });
                            }}
                            onRemove={(gone) => setLimits({ people: limitPeople.filter((p) => p.id !== gone) })}
                            extra={(id, name) => (
                                <input
                                    type="number"
                                    className="field w-24 py-1"
                                    min={0}
                                    max={10_000}
                                    aria-label={`Requests a day for ${name}`}
                                    value={limitPeople.find((p) => p.id === id)?.per_day ?? 0}
                                    onChange={(e) =>
                                        setLimits({
                                            people: limitPeople.map((p) =>
                                                p.id === id ? { ...p, per_day: Number(e.target.value) } : p,
                                            ),
                                        })
                                    }
                                />
                            )}
                        />
                        {Object.keys(errors).some((k) => k.startsWith('ai_limits.people')) && (
                            <p className="text-sm text-bad">Each person’s limit must be from 0 to 10,000.</p>
                        )}
                    </Group>
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field
                            label="AI practice sets per person per day"
                            error={errors.ai_practice_per_day}
                            help="Counted inside the number above. 0 means no separate limit."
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
                            help="Counted inside the number above. 0 means no separate limit."
                        >
                            <NumberBox
                                value={data.tutor_per_day}
                                max={1000}
                                onChange={(v) => setData('tutor_per_day', v)}
                            />
                        </Field>
                    </div>
                </section>

                <AIParts value={data.ai_parts} services={choices} errors={errors} onChange={chooseParts} />

                {names.map((name) => {
                    const keyName = `${name}_key` as const;
                    return (
                        <ServiceCard
                            key={name}
                            id={name}
                            {...about[name]}
                            s={data.services[name]}
                            set={(patch) => change(name, patch)}
                            errors={errors}
                            field={`services.${name}`}
                            keyError={errors[keyName]}
                            secret={secrets[name]}
                            fromEnv={name !== 'claude' && env[name]}
                            typed={data[keyName]}
                            onType={(v) => setData(keyName, v)}
                            removed={data.clear.includes(name)}
                            onRemoveKey={(v) =>
                                setData('clear', v ? [...data.clear, name] : data.clear.filter((c) => c !== name))
                            }
                            siteWork={name !== 'claude'}
                            open={!!open[name]}
                            onOpen={(v) => setOpen({ ...open, [name]: v })}
                            known={known}
                            onLearn={learn}
                            model={
                                name === 'claude' ? (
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
                                )
                            }
                            limit={
                                name === 'claude' && (
                                    <SpendLimit
                                        title="Claude"
                                        spent={month.dollars.claude ?? 0}
                                        taka={data.taka_per_dollar}
                                        value={data.claude_monthly_dollars}
                                        error={errors.claude_monthly_dollars}
                                        onChange={(v) => setData('claude_monthly_dollars', v)}
                                    />
                                )
                            }
                        />
                    );
                })}

                {data.added.map((a, at) => {
                    const card = cardOf(a);
                    const field = `added.${at}`;
                    const set = (patch: Partial<Added>) => changeAdded(at, patch);
                    const title = a.title || 'New service';
                    return (
                        <ServiceCard
                            key={card}
                            id={card}
                            title={title}
                            company={[a.model, a.address.replace(/^https:\/\//, '')].filter(Boolean).join(' · ')}
                            {...ruleOf(a.address)}
                            s={a.service}
                            set={(patch) => set({ service: { ...a.service, ...patch } })}
                            errors={errors}
                            field={`${field}.service`}
                            keyError={errors[`${field}.api_key`]}
                            secret={secrets[a.key]}
                            typed={a.api_key}
                            onType={(v) => set({ api_key: v })}
                            removed={!!a.clear_key}
                            onRemoveKey={(v) => set({ clear_key: v })}
                            isNew={!a.key}
                            noKey={
                                a.service.free
                                    ? {
                                          on: a.no_key,
                                          saved: !!settings.added.find((s) => s.key === a.key)?.no_key,
                                          set: (v) => set({ no_key: v }),
                                      }
                                    : undefined
                            }
                            open={!!open[card]}
                            onOpen={(v) => setOpen({ ...open, [card]: v })}
                            known={known}
                            onLearn={learn}
                            top={
                                <Group title="About the service" bn="সার্ভিসের তথ্য">
                                    <div className="grid gap-4 sm:grid-cols-2">
                                        <Field label="Name students see" error={errors[`${field}.title`]}>
                                            <input
                                                className="field"
                                                maxLength={40}
                                                placeholder="ChatGPT"
                                                value={a.title}
                                                onChange={(e) => set({ title: e.target.value })}
                                            />
                                        </Field>
                                        <Field
                                            label="Model ID"
                                            error={errors[`${field}.model`]}
                                            help="From the company’s list of models. Students’ own keys use it too."
                                        >
                                            <input
                                                className="field font-mono text-sm"
                                                maxLength={100}
                                                placeholder="gpt-6-luna"
                                                value={a.model}
                                                onChange={(e) => set({ model: e.target.value })}
                                            />
                                        </Field>
                                    </div>
                                    {a.service.free && (
                                        <Field
                                            label="More model IDs (optional)"
                                            error={
                                                errors[
                                                    Object.keys(errors).find((k) =>
                                                        k.startsWith(`${field}.more_models`),
                                                    ) ?? ''
                                                ]
                                            }
                                            help="Up to 4, one per line. They are asked in this order when the model above is busy, removed or fails. They do not raise the company’s free limit if it counts all models together, as Kilo does."
                                        >
                                            <textarea
                                                className="field font-mono text-xs"
                                                rows={3}
                                                value={a.more_models}
                                                onChange={(e) => set({ more_models: e.target.value })}
                                            />
                                        </Field>
                                    )}
                                    <Field
                                        label="API address"
                                        error={errors[`${field}.address`]}
                                        help={
                                            a.key
                                                ? 'This cannot change, because saved keys belong to it. To use another address, add a new service.'
                                                : 'The company’s API guide calls it the “base URL”. The service must be “OpenAI compatible”; most are.'
                                        }
                                    >
                                        <input
                                            className="field font-mono text-sm"
                                            type="url"
                                            placeholder="https://api.openai.com/v1"
                                            value={a.address}
                                            readOnly={!!a.key}
                                            onChange={(e) => set({ address: e.target.value })}
                                        />
                                    </Field>
                                    <Tick
                                        label="This model can read photos"
                                        help="Off: photo questions go to another service."
                                        checked={a.photos}
                                        onChange={(v) => set({ photos: v })}
                                    />
                                    {!a.service.free && (
                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <Field
                                                label="Price of what is sent (US dollars)"
                                                error={errors[`${field}.input`]}
                                                help="For a million tokens, called “input” on the price page."
                                            >
                                                <NumberBox
                                                    value={a.input}
                                                    max={1000}
                                                    step="any"
                                                    onChange={(v) => set({ input: v })}
                                                />
                                            </Field>
                                            <Field
                                                label="Price of what is written (US dollars)"
                                                error={errors[`${field}.output`]}
                                                help="For a million tokens, called “output”. The spending limit is counted with these prices."
                                            >
                                                <NumberBox
                                                    value={a.output}
                                                    max={1000}
                                                    step="any"
                                                    onChange={(v) => set({ output: v })}
                                                />
                                            </Field>
                                        </div>
                                    )}
                                </Group>
                            }
                            limit={
                                !a.service.free && (
                                    <SpendLimit
                                        title={title}
                                        spent={month.dollars[a.key] ?? 0}
                                        taka={data.taka_per_dollar}
                                        value={a.monthly_dollars}
                                        error={errors[`${field}.monthly_dollars`]}
                                        onChange={(v) => set({ monthly_dollars: v })}
                                    />
                                )
                            }
                            bottom={
                                <button type="button" className="btn-soft text-bad" onClick={() => remove(at)}>
                                    Remove {title}
                                </button>
                            }
                        />
                    );
                })}

                <section className="card p-5 sm:p-6" aria-labelledby="add-title">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div>
                            <h2 id="add-title" className="text-lg font-bold">
                                Add another service{' '}
                                <span lang="bn" className="text-base font-normal text-mute">
                                    নতুন সার্ভিস
                                </span>
                            </h2>
                            <p className="mt-1 text-sm text-mute">ChatGPT, DeepSeek, Kilo or any other.</p>
                        </div>
                        <button
                            type="button"
                            className="btn-soft"
                            aria-expanded={adding}
                            onClick={() => setAdding(!adding)}
                        >
                            {adding ? 'Close' : 'Add a service'}
                        </button>
                    </div>
                    {errors.added && <p className="mt-2 text-sm text-bad">{errors.added}</p>}
                    {adding && (
                        <div className="mt-4 grid gap-3 border-t border-line pt-4 sm:grid-cols-2">
                            {starters.map((one) => (
                                <button
                                    key={one.name}
                                    type="button"
                                    className="rounded-xl border border-line p-3 text-left hover:bg-pri-soft"
                                    onClick={() => add(one.fill)}
                                >
                                    <span className="block font-semibold">{one.name}</span>
                                    <span className="text-sm text-mute">{one.about}</span>
                                </button>
                            ))}
                        </div>
                    )}
                </section>

                <section className="card p-5 sm:p-6">
                    <Field
                        label="Monthly token budget for Groq and Gemini together"
                        error={errors.ai_monthly_tokens}
                        help={`Used this month: ${month.tokens.toLocaleString('en-US')} tokens. The site's keys stop when the budget is reached. Students' own keys go on working. 0 means no budget. Paid services have their own limits in dollars.`}
                    >
                        <NumberBox
                            value={data.ai_monthly_tokens}
                            max={2_000_000_000}
                            onChange={(v) => setData('ai_monthly_tokens', v)}
                        />
                    </Field>
                    <div className="mt-4">
                        <Field
                            label="Taka for one US dollar"
                            error={errors.taka_per_dollar}
                            help="Used to show the cost of paid services in taka. Change it when the rate changes."
                        >
                            <NumberBox
                                value={data.taka_per_dollar}
                                min={1}
                                max={10_000}
                                step="0.01"
                                onChange={(v) => setData('taka_per_dollar', v)}
                            />
                        </Field>
                    </div>
                </section>

                <div
                    data-bottom-bar
                    className="sticky bottom-[var(--tabbar)] z-10 flex items-center justify-end gap-3 bg-bg/90 py-3 backdrop-blur"
                >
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

function SpendLimit({
    title,
    spent,
    taka,
    value,
    error,
    onChange,
}: {
    title: string;
    spent: number;
    taka: number;
    value: number;
    error?: string;
    onChange: (v: number) => void;
}) {
    return (
        <Field
            label="Most to spend in a month (US dollars)"
            error={error}
            help={`Spent this month: $${spent.toFixed(2)}, about ৳${Math.round(spent * taka)}. ${title} stops when the limit is reached. Set a limit on the company’s website too.`}
        >
            <NumberBox value={value} min={1} max={10_000} step="0.5" onChange={onChange} />
        </Field>
    );
}

/** One AI service: on or off, free or paid, students' own keys, the site's key, and who may use it. */
function ServiceCard({
    id,
    title,
    company,
    rule,
    url,
    s,
    set,
    errors,
    field,
    keyError,
    secret,
    fromEnv = false,
    typed,
    onType,
    removed,
    onRemoveKey,
    siteWork = false,
    isNew = false,
    noKey,
    open,
    onOpen,
    known,
    onLearn,
    top,
    model,
    limit,
    bottom,
}: {
    id: string;
    title: string;
    company: string;
    rule: string;
    url?: string;
    s: Service;
    set: (patch: Partial<Service>) => void;
    errors: Record<string, string>;
    /** Where the service is in the form, for its errors. */
    field: string;
    keyError?: string;
    /** The end of the saved key, and the new one being typed. */
    secret?: string;
    fromEnv?: boolean;
    typed: string;
    onType: (v: string) => void;
    removed: boolean;
    onRemoveKey: (v: boolean) => void;
    /** Whether the site's own work, such as writing questions, uses it too. */
    siteWork?: boolean;
    isNew?: boolean;
    /** For a free service: whether it is used without a key, now and as saved. */
    noKey?: { on: boolean; saved: boolean; set: (v: boolean) => void };
    open: boolean;
    onOpen: (v: boolean) => void;
    known: Person[];
    onLearn: (p: Person) => void;
    top?: ReactNode;
    model?: ReactNode;
    limit?: ReactNode;
    bottom?: ReactNode;
}) {
    const hasKey = !!typed || (!!secret && !removed) || fromEnv || !!noKey?.on;
    const someone = s.students || s.teachers || (s.people ?? []).length > 0;

    return (
        <section className="card p-5 sm:p-6" aria-labelledby={`${id}-title`}>
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0 flex-1">
                    <h2 id={`${id}-title`} className="flex flex-wrap items-center gap-2 text-lg font-bold">
                        {title}
                        <span className={`chip ${s.on ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}>
                            {s.on ? 'On' : 'Off'}
                        </span>
                        <span className={`chip ${s.free ? 'bg-pri-soft text-pri' : 'bg-warn-soft text-warn'}`}>
                            {s.free ? 'Free' : 'Paid'}
                        </span>
                        {isNew && <span className="chip bg-warn-soft text-warn">Not saved yet</span>}
                    </h2>
                    <p className="mt-1 break-words text-sm text-mute">{company}</p>
                    <p className="mt-1 text-sm">{summary(s)}</p>
                </div>
                <button type="button" className="btn-soft" aria-expanded={open} onClick={() => onOpen(!open)}>
                    {open ? 'Close' : 'Change'}
                </button>
            </div>

            {open && (
                <div className="mt-4 space-y-6 border-t border-line pt-4">
                    <div className="space-y-3">
                        <Tick
                            label={`Use ${title}`}
                            help="Off: nothing on the site uses it."
                            checked={s.on}
                            onChange={(v) => set({ on: v })}
                        />
                        <fieldset className="flex flex-wrap items-center gap-x-5 gap-y-2 text-sm">
                            <legend className="sr-only">Free or paid</legend>
                            {([true, false] as const).map((free) => (
                                <label key={String(free)} className="flex min-h-11 items-center gap-2 sm:min-h-0">
                                    <input
                                        type="radio"
                                        name={`${id}-free`}
                                        checked={s.free === free}
                                        onChange={() => set({ free })}
                                    />
                                    {free ? 'Free: a key costs nothing' : 'Paid: the owner of the key pays'}
                                </label>
                            ))}
                        </fieldset>
                        <p className="rounded-xl bg-warn-soft p-3 text-sm">
                            <b>Age rule.</b> {rule}{' '}
                            {url && (
                                <a
                                    href={url}
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    className="font-medium text-pri underline"
                                >
                                    Read the rule
                                </a>
                            )}
                        </p>
                    </div>

                    {top}

                    <Group title="Your key, shared by the site" bn="সাইটের কী">
                        {noKey && (
                            <Tick
                                label="Works without a key"
                                help="Tick this only when the company answers without one, as Kilo does for its free models. It then counts everyone on your site as one user, because all requests come from your server’s address. When that limit is reached, the next service answers. A key you add below is used instead and has a limit of its own."
                                checked={noKey.on}
                                onChange={noKey.set}
                            />
                        )}
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field
                                label={`${title} API key`}
                                error={keyError}
                                help={
                                    fromEnv && !secret
                                        ? 'Now from the server’s .env file. A key saved here is used instead.'
                                        : 'Kept encrypted, and never shown again.'
                                }
                            >
                                <input
                                    type="password"
                                    autoComplete="off"
                                    className="field"
                                    placeholder={
                                        secret
                                            ? `Saved (${secret}). Leave empty to keep it.`
                                            : noKey?.on
                                              ? 'Not needed'
                                              : 'Not set'
                                    }
                                    value={typed}
                                    disabled={removed}
                                    onChange={(e) => onType(e.target.value)}
                                />
                            </Field>
                            {model}
                        </div>
                        {secret && (
                            <label className="flex items-center gap-2 text-sm text-mute">
                                <input
                                    type="checkbox"
                                    checked={removed}
                                    onChange={(e) => onRemoveKey(e.target.checked)}
                                />
                                Remove the saved key
                            </label>
                        )}
                        {(secret || fromEnv || (typed && !isNew) || (noKey?.on && noKey.saved)) && (
                            <TestKey name={id} typed={removed ? '' : typed} saved={!!secret || fromEnv} />
                        )}
                    </Group>

                    <Group title="Who may use it without a key of their own" bn="নিজের কী ছাড়াই কে ব্যবহার করবে">
                        <p className="text-sm text-mute">
                            {siteWork
                                ? 'A student with a key of their own uses that instead. The site’s own work, such as writing questions, always uses this key.'
                                : `People you choose here get ${title} first. Automatic work, such as filling question pools, uses it only where you choose it under “Which AI does which part”.`}
                        </p>
                        <Tick label="All students" checked={s.students} onChange={(v) => set({ students: v })} />
                        <Tick
                            label="Only students who are 18 or older"
                            help="On: a student gives their birth date first, and must be 18. Students of school classes up to SSC never count. People you pick by name below may always use it. Off: age is not checked."
                            checked={s.adults_only}
                            onChange={(v) => set({ adults_only: v })}
                        />
                        <Tick
                            label="All teachers and other staff"
                            checked={s.teachers}
                            onChange={(v) => set({ teachers: v })}
                        />
                        <PeoplePicker
                            id={`${id}-people`}
                            picked={s.people ?? []}
                            known={known}
                            onPick={(p) => {
                                onLearn(p);
                                set({ people: [...(s.people ?? []), p.id] });
                            }}
                            onRemove={(gone) => set({ people: (s.people ?? []).filter((x) => x !== gone) })}
                        />
                        {s.on && someone && !hasKey && (
                            <p className="text-sm text-warn">
                                Add the site's key above, or the people you chose cannot use it.
                            </p>
                        )}
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field
                                label={`Most requests to ${title} per person in 24 hours`}
                                error={errors[`${field}.per_day`]}
                                help="A practice set takes a few of these. After that, their AI moves to the next service they may use. 0 means no limit."
                            >
                                <NumberBox value={s.per_day} max={10_000} onChange={(v) => set({ per_day: v })} />
                            </Field>
                            {limit}
                        </div>
                    </Group>

                    <Group title="Students may also add their own key" bn="শিক্ষার্থীর নিজের কী">
                        <Tick
                            label="Show it to students, with the steps below"
                            help="Each student who adds a key uses it for their own account only."
                            checked={s.own_keys}
                            onChange={(v) => set({ own_keys: v })}
                        />
                        <Field label="Page where a key is made" error={errors[`${field}.key_url`]}>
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
                                error={errors[`${field}.steps_en`]}
                                help="One step a line. The site adds the link before them, and “Paste the key here and press Save” after them."
                            >
                                <textarea
                                    className="field"
                                    rows={6}
                                    value={s.steps_en}
                                    onChange={(e) => set({ steps_en: e.target.value })}
                                />
                            </Field>
                            <Field label="Steps in Bangla · বাংলায় ধাপ" error={errors[`${field}.steps_bn`]}>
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

                    {bottom}
                </div>
            )}
        </section>
    );
}

function TestKey({ name, typed, saved }: { name: string; typed: string; saved: boolean }) {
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
                        { service: name, key: typed },
                        {
                            preserveScroll: true,
                            preserveState: true,
                            onStart: () => setTesting(true),
                            onFinish: () => setTesting(false),
                        },
                    )
                }
            >
                {testing
                    ? 'Testing…'
                    : typed
                      ? 'Test the typed key'
                      : saved
                        ? 'Test the saved key'
                        : 'Test without a key'}
            </button>
            <span className="text-xs text-mute">
                {typed
                    ? 'This key is not saved yet. Press Save at the bottom to use it.'
                    : 'Sends one tiny request, also while the service is off.'}
            </span>
        </div>
    );
}

/** Finds people by name, email or phone, and lists those who may use a service. */
function PeoplePicker({
    id,
    label = 'And these people',
    help,
    extra,
    picked,
    known,
    onPick,
    onRemove,
}: {
    id: string;
    label?: string;
    help?: string;
    /** What to show beside each picked person. */
    extra?: (id: ID, name: string) => ReactNode;
    picked: ID[];
    known: Person[];
    onPick: (person: Person) => void;
    onRemove: (id: ID) => void;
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
                {label}
            </label>
            {help && <p className="mb-2 text-xs text-mute">{help}</p>}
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
                                {extra?.(userID, p?.name ?? `#${userID}`)}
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
