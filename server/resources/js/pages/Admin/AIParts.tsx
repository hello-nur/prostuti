/** A service that can be chosen for a part of the site. */
export interface Choice {
    key: string;
    title: string;
    on: boolean;
    free: boolean;
    students: boolean;
    adults_only: boolean;
    hasKey: boolean;
    photos: boolean;
    /** Its card is on the page and not saved yet. */
    unsaved?: boolean;
    /** It is not added yet. Choosing it adds its card. */
    absent?: boolean;
}

interface Part {
    key: string;
    title: string;
    bn: string;
    help: string;
    photos?: boolean;
}

/** What people ask AI for themselves. The keys are those of ai.Parts on the server. */
const asked: Part[] = [
    { key: 'tutor', title: 'AI tutor', bn: 'এআই টিউটর', help: 'Answers what students type in the tutor.' },
    {
        key: 'sets',
        title: 'Practice sets',
        bn: 'প্র্যাকটিস সেট',
        help: 'Writes and checks AI practice, and the question drafts staff ask for.',
    },
    {
        key: 'photos',
        title: 'Photo questions',
        bn: 'ছবি তুলে প্রশ্ন',
        help: 'Reads the photo, then solves the question.',
        photos: true,
    },
    {
        key: 'marking',
        title: 'Marking written answers',
        bn: 'লিখিত উত্তরের নম্বর',
        help: 'Marks creative answers, typed or on a photo.',
        photos: true,
    },
    {
        key: 'board',
        title: 'Ask board',
        bn: 'প্রশ্ন বোর্ড',
        help: 'Answers new questions on the board and checks the answer.',
    },
    { key: 'ielts', title: 'IELTS scores', bn: 'IELTS স্কোর', help: 'Scores writing, and speaking once it is text.' },
];

/** What the site does by itself or for staff. */
const site: Part[] = [
    { key: 'pool-write', title: 'Writing new questions', bn: 'নতুন প্রশ্ন লেখা', help: 'Fills the question pools.' },
    {
        key: 'pool-check',
        title: 'Checking new questions',
        bn: 'নতুন প্রশ্ন যাচাই',
        help: 'Solves each new question before it is saved. A different AI than the writer finds more mistakes.',
    },
    { key: 'packs', title: 'Pack checks', bn: 'প্যাকের প্রশ্ন যাচাই', help: 'Checks the answers of uploaded packs.' },
    {
        key: 'fix-first',
        title: 'Fix wrong answers: first look',
        bn: 'ভুল উত্তর ঠিক করা: প্রথম দেখা',
        help: 'Solves the questions you send from the Fix wrong answers page.',
    },
    {
        key: 'fix-second',
        title: 'Fix wrong answers: second look',
        bn: 'ভুল উত্তর ঠিক করা: দ্বিতীয় দেখা',
        help: 'An answer changes only when both looks agree, so choose a different AI than for the first look.',
    },
    { key: 'explain', title: 'Explanations', bn: 'উত্তরের ব্যাখ্যা', help: 'Explains questions students got wrong.' },
    {
        key: 'lessons',
        title: 'Writing lessons',
        bn: 'পাঠ লেখা',
        help: 'Writes chapter lessons and their moving pictures.',
    },
    { key: 'translate', title: 'Translations', bn: 'অনুবাদ', help: 'Translates a question between Bangla and English.' },
];

const fixed = [
    ['Searching the web for board papers', 'Groq'],
    ['Turning speech into text', 'Groq'],
    ['Reading textbook pages', 'Gemini'],
];

/** Parts where a wrong answer reaches many students. */
const exact = ['pool-check', 'packs', 'fix-first', 'fix-second'];

/** What to know about a choice before it is saved. */
function notes(
    part: Part,
    first: Choice | undefined,
    all: Choice[],
    chosen: Record<string, string[]>,
    forPeople: boolean,
) {
    const found: string[] = [];
    for (const c of all) {
        if (c.unsaved) found.push(`${c.title} is new: its card is below. Press Save at the bottom to start using it.`);
        if (!c.on) found.push(`${c.title} is off, so it is skipped.`);
        else if (!c.hasKey) found.push(`${c.title} has no key of the site, so it is skipped.`);
        else {
            if (forPeople && !c.students)
                found.push(`${c.title} is not ticked for all students. Those who may not use it get another service.`);
            if (forPeople && c.students && c.adults_only)
                found.push(`${c.title} is only for students who are 18 or older. The others get another service.`);
            if (part.photos && !c.photos) found.push(`${c.title} cannot read photos, so another service reads them.`);
            if (!c.free) found.push(`${c.title} is paid: each request costs money, up to its monthly limit.`);
        }
    }
    if (first && exact.includes(part.key) && first.free && !['groq', 'gemini'].includes(first.key))
        found.push('Free models change often and make more mistakes. Try a few questions before you trust it here.');
    const pair = { 'fix-second': 'fix-first', 'pool-check': 'pool-write' }[part.key];
    if (first && pair && chosen[pair]?.[0] === first.key)
        found.push('The same AI does both, so it can repeat its own mistake.');
    return found;
}

/** The services to choose from, and after them the ones that are not added yet. */
function Options({ services }: { services: Choice[] }) {
    const option = (s: Choice) => (
        <option key={s.key} value={s.key}>
            {s.title}
        </option>
    );
    const absent = services.filter((s) => s.absent);
    return (
        <>
            {services.filter((s) => !s.absent).map(option)}
            {absent.length > 0 && <optgroup label="Not added yet">{absent.map(option)}</optgroup>}
        </>
    );
}

/** Which AI does which part of the site: one service, and another for when that one cannot answer. */
export default function AIParts({
    value,
    services,
    errors,
    onChange,
}: {
    value: Record<string, string[]>;
    services: Choice[];
    errors: Record<string, string>;
    onChange: (value: Record<string, string[]>) => void;
}) {
    const set = (part: string, picked: string[]) => {
        const { [part]: _, ...rest } = value;
        onChange(picked.length > 0 ? { ...rest, [part]: picked } : rest);
    };
    const find = (key: string) => services.find((s) => s.key === key);

    const rows = (parts: Part[], forPeople: boolean) => (
        <ul className="divide-y divide-line">
            {parts.map((part) => {
                const [first = '', then = ''] = (value[part.key] ?? []).filter(find);
                const picked = [first, then].map(find).filter((c): c is Choice => !!c);
                const warnings = notes(part, find(first), picked, value, forPeople);
                return (
                    <li key={part.key} className="grid gap-3 py-3 sm:grid-cols-[1fr_11rem_11rem] sm:items-start">
                        <div className="min-w-0">
                            <p className="font-medium">
                                {part.title}{' '}
                                <span lang="bn" className="text-sm font-normal text-mute">
                                    {part.bn}
                                </span>
                            </p>
                            <p className="text-xs text-mute">{part.help}</p>
                        </div>
                        <label className="block">
                            <span className="mb-1 block text-xs text-mute">
                                Use<span className="sr-only"> for {part.title}</span>
                            </span>
                            <select
                                className="field"
                                value={first}
                                onChange={(e) => {
                                    const key = e.target.value;
                                    set(part.key, key ? [key, ...(then && then !== key ? [then] : [])] : []);
                                }}
                            >
                                <option value="">Automatic</option>
                                <Options services={services} />
                            </select>
                        </label>
                        {first && (
                            <label className="block">
                                <span className="mb-1 block text-xs text-mute">
                                    If it cannot answer<span className="sr-only"> for {part.title}</span>
                                </span>
                                <select
                                    className="field"
                                    value={then}
                                    onChange={(e) => set(part.key, [first, e.target.value].filter(Boolean))}
                                >
                                    <option value="">Nobody else</option>
                                    <Options services={services.filter((s) => s.key !== first)} />
                                </select>
                            </label>
                        )}
                        {(warnings.length > 0 || errors[`ai_parts.${part.key}`]) && (
                            <div className="space-y-1 text-sm sm:col-span-3">
                                {warnings.map((w) => (
                                    <p key={w} className="text-warn">
                                        {w}
                                    </p>
                                ))}
                                {errors[`ai_parts.${part.key}`] && (
                                    <p className="text-bad">{errors[`ai_parts.${part.key}`]}</p>
                                )}
                            </div>
                        )}
                    </li>
                );
            })}
        </ul>
    );

    return (
        <section className="card space-y-5 p-5 sm:p-6" aria-labelledby="parts-title">
            <div>
                <h2 id="parts-title" className="text-lg font-bold">
                    Which AI does which part{' '}
                    <span lang="bn" className="text-base font-normal text-mute">
                        কোন এআই কোন কাজ করবে
                    </span>
                </h2>
                <p className="mt-1 text-sm text-mute">
                    Automatic means the site picks: Groq and Gemini do its own work, and people get the services they
                    may use. The end of each list has services you have not added yet, such as Kilo. Choosing one adds
                    its card below. Then press Save at the bottom.
                </p>
            </div>
            <div>
                <h3 className="font-semibold">What students and staff ask for</h3>
                <p className="text-xs text-mute">
                    A person still needs to be allowed to use the service. Someone with a key of their own uses that key
                    when the chosen service does not answer.
                </p>
                {rows(asked, true)}
            </div>
            <div>
                <h3 className="font-semibold">What the site does by itself</h3>
                <p className="text-xs text-mute">
                    This uses the site’s keys. Work done by another service does not use up Groq’s free limit for
                    students.
                </p>
                {rows(site, false)}
            </div>
            <div className="text-sm">
                <h3 className="font-semibold">Only one company can do these</h3>
                <ul className="mt-1 space-y-1 text-mute">
                    {fixed.map(([work, who]) => (
                        <li key={work}>
                            {work}: {who}
                        </li>
                    ))}
                </ul>
            </div>
        </section>
    );
}
