import { useForm } from '@inertiajs/react';
import { Field } from '@/components/ProfileParts';

export interface Rules {
    samples: number;
    min_questions: number;
    free_lessons: number;
    blocked: string[] | null;
    google_code: string;
    bing_code: string;
    announce: boolean;
}

export interface Robot {
    key: string;
    name: string;
    training: boolean;
    agents: string[];
    note: string;
}

const kinds = [
    {
        training: false,
        title: 'Robots that find pages for answers',
        text: 'They let an assistant suggest the site and link to it. Keep them allowed to be suggested.',
    },
    {
        training: true,
        title: 'Robots that collect pages to teach AI',
        text: 'An AI that learned from the site may know it without searching. Blocking these does not change Google Search.',
    },
];

/** What robots may read, and the codes that show Google and Bing whose site it is. */
export default function SearchRules({
    rules,
    robots,
    chapterSizes,
}: {
    rules: Rules;
    robots: Robot[];
    chapterSizes: number[];
}) {
    const form = useForm({
        samples: rules.samples,
        min_questions: rules.min_questions,
        free_lessons: rules.free_lessons,
        blocked: rules.blocked ?? [],
        google_code: rules.google_code,
        bing_code: rules.bing_code,
        announce: rules.announce,
    });
    const { data, setData, errors } = form;
    const allow = (key: string, on: boolean) =>
        setData('blocked', on ? data.blocked.filter((k) => k !== key) : [...data.blocked, key]);
    const number = (
        name: 'samples' | 'min_questions' | 'free_lessons',
        label: string,
        hint: string,
        min: number,
        max: number,
    ) => (
        <Field id={name} label={label} error={errors[name]}>
            <input
                id={name}
                type="number"
                className="field"
                min={min}
                max={max}
                required
                value={data[name]}
                onChange={(e) => setData(name, Number(e.target.value))}
            />
            <p className="mt-1 text-xs text-mute">{hint}</p>
        </Field>
    );
    const code = (name: 'google_code' | 'bing_code', label: string, where: string, href: string) => (
        <Field id={name} label={label} error={errors[name]}>
            <input
                id={name}
                className="field"
                maxLength={300}
                value={data[name]}
                onChange={(e) => setData(name, e.target.value)}
            />
            <p className="mt-1 text-xs text-mute">
                Add the site in{' '}
                <a href={href} target="_blank" rel="noreferrer" className="text-pri hover:underline">
                    {where}
                </a>
                , choose the HTML tag, and paste it here.
            </p>
        </Field>
    );

    return (
        <form
            className="max-w-4xl space-y-4"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/admin/search/rules', { preserveScroll: true });
            }}
        >
            <section className="card p-5">
                <h2 className="text-lg font-semibold">Chapter pages</h2>
                <div className="mt-3 grid gap-4 sm:grid-cols-2">
                    {number(
                        'samples',
                        'Free questions on each chapter page',
                        'Anyone can read these with answers, without an account.',
                        3,
                        50,
                    )}
                    {number(
                        'min_questions',
                        'Fewest questions a chapter needs for search',
                        `Pages with fewer stay open but are not sent to Google, because nearly empty pages hurt the others. This keeps ${chapterSizes.filter((n) => n >= data.min_questions).length} of ${chapterSizes.length} chapters in search.`,
                        1,
                        100,
                    )}
                    {number(
                        'free_lessons',
                        'Free lessons of each chapter',
                        'Anyone can read the opening and this many lessons of the chapters you published in Reading. The rest needs a free account. 0 closes these pages.',
                        0,
                        20,
                    )}
                </div>
            </section>

            <section className="card p-5">
                <h2 className="text-lg font-semibold">Google and Bing</h2>
                <p className="mt-1 text-sm text-mute">
                    These free tools show what people searched for before they opened the site. ChatGPT and others also
                    use Bing’s results.
                </p>
                <div className="mt-3 grid gap-4 sm:grid-cols-2">
                    {code(
                        'google_code',
                        'Google code',
                        'Google Search Console',
                        'https://search.google.com/search-console',
                    )}
                    {code('bing_code', 'Bing code', 'Bing Webmaster Tools', 'https://www.bing.com/webmasters')}
                </div>
                <label className="mt-4 flex items-start gap-3 text-sm">
                    <input
                        type="checkbox"
                        className="size-5 accent-[var(--color-pri)]"
                        checked={data.announce}
                        onChange={(e) => setData('announce', e.target.checked)}
                    />
                    <span>
                        Tell Bing about new and changed pages every hour
                        <span className="block text-xs text-mute">
                            Bing passes this on to other search engines, such as Yandex. Google does not take part and
                            reads the sitemap instead.
                        </span>
                    </span>
                </label>
            </section>

            <section className="card p-5">
                <h2 className="text-lg font-semibold">AI robots</h2>
                <p className="mt-1 text-sm text-mute">
                    Google Search and Bing can always read the site. The rules are in{' '}
                    <a href="/robots.txt" target="_blank" rel="noreferrer" className="text-pri hover:underline">
                        robots.txt
                    </a>
                    . A robot follows them because its company says it does; nothing forces it to.
                </p>
                {kinds.map((kind) => (
                    <fieldset key={kind.title} className="mt-5">
                        <legend className="font-semibold">{kind.title}</legend>
                        <p className="text-sm text-mute">{kind.text}</p>
                        <ul className="mt-2 divide-y divide-line">
                            {robots
                                .filter((robot) => robot.training === kind.training)
                                .map((robot) => (
                                    <li key={robot.key}>
                                        <label className="flex items-start gap-3 py-3">
                                            <input
                                                type="checkbox"
                                                className="mt-0.5 size-5 accent-[var(--color-pri)]"
                                                checked={!data.blocked.includes(robot.key)}
                                                onChange={(e) => allow(robot.key, e.target.checked)}
                                            />
                                            <span className="min-w-0 flex-1">
                                                <span className="font-medium">{robot.name}</span>
                                                <span className="block text-xs text-mute">
                                                    {robot.agents.join(', ')}
                                                    {robot.note && `. ${robot.note}`}
                                                </span>
                                            </span>
                                            <span
                                                className={`text-sm ${data.blocked.includes(robot.key) ? 'text-bad' : 'text-ok'}`}
                                            >
                                                {data.blocked.includes(robot.key) ? 'Blocked' : 'Allowed'}
                                            </span>
                                        </label>
                                    </li>
                                ))}
                        </ul>
                    </fieldset>
                ))}
            </section>
            <button className="btn-pri" disabled={form.processing || !form.isDirty}>
                Save
            </button>
        </form>
    );
}
