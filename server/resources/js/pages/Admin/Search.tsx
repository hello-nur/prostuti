import { useForm } from '@inertiajs/react';
import { useState } from 'react';
import SearchOverrides, { type Override } from '@/components/admin/SearchOverrides';
import SearchResults, { type Announced, type Arrival, type RobotVisit } from '@/components/admin/SearchResults';
import SearchRules, { type Robot, type Rules } from '@/components/admin/SearchRules';
import AdminLayout from '@/layouts/AdminLayout';
import { siteName, siteNameBn } from '@/lib/brand';

interface Words {
    title_bn: string;
    title_en: string;
    description_bn: string;
    description_en: string;
    intro_bn: string;
    intro_en: string;
}

interface Page {
    key: string;
    name: string;
    example: string;
    blanks: string[] | null;
    intro: boolean;
    words: Words;
    built_in: Words;
    edited: boolean;
}

type Counts = Record<'questions' | 'chapters' | 'subjects', string>;

interface Props {
    pages: Page[];
    address: string;
    share: string;
    share_built_in: string;
    counts: Counts;
    rules: Rules;
    robots: Robot[];
    overrides: Override[];
    chapter_sizes: number[];
    arrivals: Arrival[];
    arrival_days: number;
    robot_visits: RobotVisit[];
    announced: Announced;
}

const tabs = [
    ['words', 'Words of the pages'],
    ['one', 'One page'],
    ['rules', 'Rules and robots'],
    ['results', 'Results'],
] as const;

/** What the preview puts into the blanks, [English, Bangla]. */
const examples: Record<string, [string, string]> = {
    class: ['SSC', 'এসএসসি'],
    group: ['SSC Science', 'এসএসসি বিজ্ঞান'],
    subject: ['Physics', 'পদার্থবিজ্ঞান'],
    chapter: ['Motion', 'গতি'],
    number: ['2', '2'],
    shown: ['10', '10'],
    circular: ['Dhaka University admission', 'ঢাকা বিশ্ববিদ্যালয় ভর্তি'],
    organisation: ['University of Dhaka', 'University of Dhaka'],
    deadline: ['Thu 15 Jan 2026, 11:59 PM', 'Thu 15 Jan 2026, 11:59 PM'],
    questions: ['150', '150'],
    chapters: ['13', '13'],
    subjects: ['12', '12'],
    lessons: ['9', '9'],
    paper: ['SSC Physics, Dhaka Board 2024', 'এসএসসি পদার্থবিজ্ঞান, ঢাকা বোর্ড 2024'],
    papers: ['24', '24'],
    minutes: ['30', '30'],
    guide: ['BCS exam guide', 'বিসিএস পরীক্ষার গাইড'],
    summary: ['Marks, time and how to prepare.', 'নম্বর, সময় ও প্রস্তুতি।'],
    unit: ['University of Dhaka A Unit', 'University of Dhaka A Unit'],
    university: ['University of Dhaka', 'University of Dhaka'],
};

/** What each blank stands for, for the list under the boxes. */
const meanings: Record<string, string> = {
    site: 'the site’s name',
    site_bn: 'its Bangla name',
    class: 'SSC, Class 6…',
    group: 'SSC Science…',
    subject: 'Physics…',
    chapter: 'the chapter’s name',
    number: 'the chapter’s number',
    shown: 'questions shown on the page',
    questions: 'how many questions',
    chapters: 'how many chapters',
    subjects: 'how many subjects',
    circular: 'the circular’s title',
    organisation: 'who published it',
    deadline: 'the last day to apply',
    lessons: 'how many lessons',
    paper: 'the paper’s name',
    papers: 'how many papers',
    minutes: 'how many minutes',
    guide: 'the guide’s title',
    summary: 'the guide’s description',
    unit: 'the unit’s name',
    university: 'its university',
};

/** The same as Fill in server/seo/seo.go. */
function fill(text: string, key: string, bangla: boolean, counts: Counts): string {
    const value = (name: string): string => {
        if (name === 'site') return siteName;
        if (name === 'site_bn') return siteNameBn;
        if (key === 'home' && name in counts) return counts[name as keyof Counts];
        const english = name.endsWith('_en');

        return examples[name.replace(/_en$/, '')]?.[bangla && !english ? 1 : 0] ?? '';
    };

    return text
        .replace(/\(\{([a-z]+)_en\}\)/g, (all, name: string) => (value(name) === value(`${name}_en`) ? '' : all))
        .replace(/\{([a-z_]+)\}/g, (_, name: string) => value(name))
        .replace(/\s*\(\s*\)/g, '')
        .replace(/[ \t]{2,}/g, ' ')
        .trim();
}

export default function Search({
    pages,
    address,
    share,
    share_built_in,
    counts,
    rules,
    robots,
    overrides,
    chapter_sizes,
    arrivals,
    arrival_days,
    robot_visits,
    announced,
}: Props) {
    const [open, setOpen] = useState(pages[0].key);
    const [tab, setTab] = useState<(typeof tabs)[number][0]>('words');

    return (
        <AdminLayout title="Search and AI">
            <h1 className="text-2xl font-bold">
                Search and AI <span className="font-normal text-mute">সার্চ ও AI</span>
            </h1>
            <p className="mt-1 max-w-3xl text-sm text-mute">
                These words are what Google, ChatGPT, Gemini and Claude read first, and what shows when someone shares a
                link. Updates of the website never change words you have edited.
            </p>
            <div className="mt-4 flex flex-wrap gap-2">
                {tabs.map(([key, label]) => (
                    <button
                        key={key}
                        type="button"
                        aria-pressed={tab === key}
                        className={tab === key ? 'btn-pri' : 'btn-soft'}
                        onClick={() => setTab(key)}
                    >
                        {label}
                    </button>
                ))}
            </div>
            {/* All stay on the page, so changing tabs loses nothing. */}
            <div hidden={tab !== 'words'}>
                <SharePicture saved={share} builtIn={share_built_in} />
                <div className="mt-4 grid gap-4 lg:grid-cols-[15rem_minmax(0,1fr)]">
                    <nav aria-label="Pages" className="card h-fit p-2 max-lg:flex max-lg:overflow-x-auto">
                        {pages.map((page) => (
                            <button
                                key={page.key}
                                type="button"
                                aria-pressed={open === page.key}
                                className={`flex w-full items-center gap-2 rounded-lg px-3 py-2.5 text-left text-sm whitespace-nowrap ${open === page.key ? 'bg-pri-soft font-semibold text-pri' : 'hover:bg-bg'}`}
                                onClick={() => setOpen(page.key)}
                            >
                                {page.name}
                                {page.edited && <span className="ml-auto text-xs font-normal text-mute">edited</span>}
                            </button>
                        ))}
                    </nav>
                    {/* All stay on the page, so opening another one loses nothing. */}
                    {pages.map((page) => (
                        <div key={page.key} hidden={open !== page.key}>
                            <Editor page={page} address={address} counts={counts} />
                        </div>
                    ))}
                </div>
            </div>
            <div hidden={tab !== 'one'} className="mt-5">
                <SearchOverrides overrides={overrides} />
            </div>
            <div hidden={tab !== 'rules'} className="mt-5">
                <SearchRules rules={rules} robots={robots} chapterSizes={chapter_sizes} />
            </div>
            <div hidden={tab !== 'results'} className="mt-5">
                <SearchResults arrivals={arrivals} days={arrival_days} robots={robot_visits} announced={announced} />
            </div>
        </AdminLayout>
    );
}

function Editor({ page, address, counts }: { page: Page; address: string; counts: Counts }) {
    const only = ({ title_bn, title_en, description_bn, description_en, intro_bn, intro_en }: Words): Words => ({
        title_bn,
        title_en,
        description_bn,
        description_en,
        intro_bn,
        intro_en,
    });
    const form = useForm({ key: page.key, ...only(page.words) });
    const { data, setData, errors } = form;
    const [bangla, setBangla] = useState(true);
    const side = bangla ? 'bn' : 'en';
    const names = Object.keys(only(page.words)) as (keyof Words)[];
    const changed = names.some((name) => data[name].trim() !== page.words[name]);
    const original = names.every((name) => data[name].trim() === page.built_in[name]);
    const shown = (text: string) => fill(text, page.key, bangla, counts);
    const title = shown(data[`title_${side}`]);
    const description = shown(data[`description_${side}`]);
    const blanks = ['site', 'site_bn', ...(page.blanks ?? [])];
    const other = bangla ? 'en' : 'bn';
    const elsewhere = names.some((name) => name.endsWith(other) && errors[name]);

    const box = (name: 'title' | 'description' | 'intro', label: string, hint: string, rows: number, max: number) => {
        const field = `${name}_${side}` as const;
        return (
            <label className="block text-sm">
                <span className="font-medium">{label}</span>
                <textarea
                    className="field mt-1"
                    lang={side}
                    rows={rows}
                    maxLength={max}
                    aria-invalid={!!errors[field]}
                    value={data[field]}
                    onChange={(e) => setData(field, e.target.value)}
                />
                <span className="mt-1 block text-xs text-mute">{hint}</span>
                {errors[field] && <span className="mt-1 block text-bad">{errors[field]}</span>}
            </label>
        );
    };
    const length = (text: string, best: number) =>
        `${text.length} letters in the preview. ${text.length > best ? `Google may cut it: aim for ${best} or fewer.` : 'Good length.'}`;

    return (
        <form
            className="space-y-4"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/admin/search', { preserveScroll: true });
            }}
        >
            <div className="card flex flex-wrap items-center gap-3 p-4">
                <h2 className="text-lg font-semibold">{page.name}</h2>
                <a href={page.example} target="_blank" rel="noreferrer" className="text-sm text-pri">
                    Open {page.blanks?.length && page.key !== 'home' ? 'an example' : 'the page'} ↗
                </a>
                <div className="ml-auto flex flex-wrap items-center gap-3">
                    {changed && <span className="text-sm text-warn">Not saved yet</span>}
                    {!original && (
                        <button
                            type="button"
                            className="btn-soft"
                            onClick={() => setData({ key: page.key, ...only(page.built_in) })}
                        >
                            Use the original words
                        </button>
                    )}
                    <button className="btn-pri" disabled={form.processing || !changed}>
                        Save
                    </button>
                </div>
            </div>

            <section className="card space-y-5 p-5">
                <div className="flex gap-2">
                    {[true, false].map((bn) => (
                        <button
                            key={String(bn)}
                            type="button"
                            aria-pressed={bangla === bn}
                            className={`${bangla === bn ? 'btn-pri' : 'btn-soft'} py-1.5`}
                            onClick={() => setBangla(bn)}
                        >
                            {bn ? 'বাংলা' : 'English'}
                        </button>
                    ))}
                </div>
                {elsewhere && (
                    <p className="text-sm text-bad">
                        The {bangla ? 'English' : 'Bangla'} words need a change too. Open them to see what.
                    </p>
                )}
                <div className="rounded-xl border border-line bg-white p-4 text-[#202124]" lang={side}>
                    <p className="text-xs text-[#5f6368]">{address.replace(/^https?:\/\//, '') + page.example}</p>
                    <p className="mt-1 text-lg leading-snug text-[#1a0dab]">{title}</p>
                    <p className="mt-1 text-sm text-[#4d5156]">{description}</p>
                </div>
                <p className="!mt-2 text-xs text-mute">
                    About how Google shows it. Names and numbers here are examples, and Google may choose other words
                    from the page.
                </p>
                {box('title', 'Title', length(title, 60), 2, 150)}
                {box('description', 'Description', length(description, 160), 3, 400)}
                {page.intro &&
                    box(
                        'intro',
                        page.key === 'home' ? 'About the site, near the end of the page' : 'Opening words on the page',
                        'Leave an empty line between paragraphs. Leave the box empty to show nothing.',
                        page.key === 'home' ? 9 : 3,
                        5000,
                    )}
                <div className="text-xs text-mute">
                    <p>The site fills these in for you. Write them as they are, with the brackets:</p>
                    <ul className="mt-2 flex flex-wrap gap-2">
                        {blanks.map((name) => (
                            <li key={name} className="rounded-md bg-bg px-2 py-1">
                                <code className="text-ink">{`{${name}}`}</code>{' '}
                                {meanings[name] ?? `${meanings[name.replace(/_en$/, '')]}, in English`}
                            </li>
                        ))}
                    </ul>
                </div>
            </section>
        </form>
    );
}

function SharePicture({ saved, builtIn }: { saved: string; builtIn: string }) {
    const form = useForm<{ picture: File | null }>({ picture: null });
    // A new key empties the file box after the picture is saved.
    const [round, setRound] = useState(0);
    const send = (picture: File | null) => {
        form.transform(() => ({ picture }));
        form.post('/admin/search/picture', {
            forceFormData: true,
            preserveScroll: true,
            onFinish: () => setRound((n) => n + 1),
        });
    };

    return (
        <section className="card mt-5 flex flex-wrap items-center gap-5 p-5">
            <img
                src={saved || builtIn}
                alt="The share picture now"
                className="aspect-[1200/630] w-60 rounded-lg border border-line object-cover"
            />
            <div className="min-w-0 flex-1 basis-72">
                <h2 className="font-semibold">Share picture</h2>
                <p className="mt-1 text-sm text-mute">
                    Shows with a link to the site in Facebook, WhatsApp and other apps. Best at 1200 by 630 pixels; a
                    larger picture is cut to that shape.
                </p>
                <div className="mt-3 flex flex-wrap items-center gap-3">
                    <input
                        key={round}
                        type="file"
                        accept="image/png,image/jpeg,image/webp"
                        aria-label="Choose a share picture"
                        className="field min-w-0 flex-1 basis-60 cursor-pointer file:mr-3 file:cursor-pointer file:rounded-md file:border-0 file:bg-pri-soft file:px-3 file:py-1.5 file:font-medium file:text-pri"
                        disabled={form.processing}
                        onChange={(e) => e.target.files?.[0] && send(e.target.files[0])}
                    />
                    {saved && (
                        <button
                            type="button"
                            className="btn-soft"
                            disabled={form.processing}
                            onClick={() => send(null)}
                        >
                            Use the original
                        </button>
                    )}
                </div>
                {form.errors.picture && <p className="mt-1 text-sm text-bad">{form.errors.picture}</p>}
            </div>
        </section>
    );
}
