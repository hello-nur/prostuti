import { Link } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import { useState } from 'react';
import EmptyState from '@/components/EmptyState';
import Icon from '@/components/Icon';
import {
    type AdmissionExam,
    type AdmissionUnit,
    ExamSteps,
    FollowButton,
    StatusChip,
    Tabs,
    banglaDay,
    banglaTime,
    daysText,
    statusOf,
    useTab,
} from '@/components/admission';
import { daysTo } from '@/components/examDates';
import AppLayout from '@/layouts/AppLayout';

interface ListedUnit extends AdmissionUnit {
    subject_names: string[];
    fits: boolean;
    papers_count: number;
}

const chip = (on: boolean) =>
    `min-h-10 shrink-0 rounded-full border px-4 text-sm font-semibold outline-none focus-visible:ring-2 focus-visible:ring-pri/40 ${
        on ? 'border-pri bg-pri text-pri-ink' : 'border-line bg-card text-ink hover:border-pri/60'
    }`;

// Other names students type for a unit.
const other: Record<string, string> = { medical: 'mbbs bds dental afmc এমবিবিএস বিডিএস ডেন্টাল' };

const found = (query: string, ...texts: (string | null)[]) => {
    const all = texts.join(' ').toLowerCase();
    return query
        .toLowerCase()
        .split(/\s+/)
        .every((word) => all.includes(word));
};

export default function Index({
    units,
    exams,
    today,
    details,
}: {
    units: ListedUnit[];
    exams: AdmissionExam[];
    today: string;
    details: boolean;
}) {
    const [tab, setTab] = useTab(['units', 'calendar'] as const);
    const ahead = exams.filter((e) => e.exam_on && daysTo(e.exam_on, today) >= 0);
    const fitting = new Set(units.filter((u) => u.fits).map((u) => u.id));
    const next =
        ahead.find((e) => e.following) ??
        ahead.find((e) => e.admission_unit_id !== null && fitting.has(e.admission_unit_id));

    return (
        <AppLayout title="ভর্তি প্রস্তুতি">
            <div lang="bn">
                <h1 className="text-2xl font-bold">ভর্তি প্রস্তুতি</h1>
                <p className="mt-1 text-mute">
                    ইউনিট বেছে নাও, বিষয় ধরে অনুশীলন করো, বিগত প্রশ্ন দেখো আর নিজের মতো মক টেস্ট দাও। সবই ফ্রি।
                </p>

                {next && <NextExam exam={next} today={today} />}

                <div className="mt-6">
                    <Tabs
                        label="ভর্তি প্রস্তুতির অংশ"
                        now={tab}
                        pick={setTab}
                        tabs={[
                            ['units', 'ইউনিট'],
                            ['calendar', 'ভর্তি ক্যালেন্ডার'],
                        ]}
                    />
                </div>
                {tab === 'units' ? (
                    <Units units={units} exams={exams} today={today} />
                ) : (
                    <Calendar units={units} exams={exams} today={today} details={details} />
                )}
            </div>
        </AppLayout>
    );
}

function NextExam({ exam, today }: { exam: AdmissionExam; today: string }) {
    const days = daysTo(exam.exam_on!, today);
    return (
        <section
            aria-label="সামনের পরীক্ষা"
            className="mt-5 flex items-center gap-4 rounded-2xl bg-band p-5 text-band-ink"
        >
            <span className="grid min-w-20 shrink-0 place-items-center rounded-2xl bg-white/10 px-3 py-3 text-center">
                <b className="font-display text-4xl leading-none tabular-nums">{days}</b>
                <span className="mt-1 text-sm">দিন বাকি</span>
            </span>
            <span className="min-w-0">
                <span className="block text-sm text-band-mute">
                    {exam.following ? 'তোমার সামনের পরীক্ষা' : 'তোমার বিভাগের সামনের পরীক্ষা'}
                </span>
                <span className="block text-lg leading-snug font-semibold">{exam.title_bn}</span>
                <span className="block text-sm text-band-mute">
                    {banglaDay(exam.exam_on!, {
                        weekday: 'long',
                        day: 'numeric',
                        month: 'long',
                    })}
                    {exam.exam_time && `, ${banglaTime(exam.exam_time)}`}
                </span>
            </span>
        </section>
    );
}

function Search({ value, set, label }: { value: string; set: (v: string) => void; label: string }) {
    return (
        <label className="relative mt-4 block">
            <span className="sr-only">{label}</span>
            <Icon
                name="search"
                className="pointer-events-none absolute top-1/2 left-3 size-5 -translate-y-1/2 text-mute"
            />
            <input
                type="search"
                className="field pl-10"
                placeholder={label}
                value={value}
                onChange={(e) => set(e.target.value)}
            />
        </label>
    );
}

function Units({ units, exams, today }: { units: ListedUnit[]; exams: AdmissionExam[]; today: string }) {
    const [query, setQuery] = useState('');
    const [filter, setFilter] = useState(units.some((u) => u.fits) ? 'fits' : 'all');
    const shorts = [...new Set(units.map((u) => u.short))];
    const matching = units.filter((u) =>
        found(query, u.university, u.short, u.name, u.institution, u.unit, `${u.short} ${u.unit}`, other[u.slug] ?? ''),
    );
    // A search looks in every unit, so a student who types another group's unit still finds it.
    const shown = query.trim()
        ? matching
        : units.filter((u) => filter === 'all' || (filter === 'fits' ? u.fits : u.short === filter));
    const groups = new Map<string, ListedUnit[]>();
    for (const u of shown) groups.set(u.university, [...(groups.get(u.university) ?? []), u]);

    return (
        <>
            <Search value={query} set={setQuery} label="বিশ্ববিদ্যালয় বা ইউনিট খোঁজো, যেমন ঢাবি A" />
            {!query.trim() && (
                <div role="group" aria-label="কোন ইউনিটগুলো দেখবে" className="mt-3 flex flex-wrap gap-2">
                    {units.some((u) => u.fits) && (
                        <button
                            type="button"
                            className={chip(filter === 'fits')}
                            aria-pressed={filter === 'fits'}
                            onClick={() => setFilter('fits')}
                        >
                            তোমার বিভাগের
                        </button>
                    )}
                    {['all', ...shorts].map((s) => (
                        <button
                            key={s}
                            type="button"
                            className={chip(filter === s)}
                            aria-pressed={filter === s}
                            onClick={() => setFilter(s)}
                        >
                            {s === 'all' ? 'সব' : s}
                        </button>
                    ))}
                </div>
            )}
            {!query.trim() && filter === 'fits' && (
                <p className="mt-3 text-sm text-mute">
                    তোমার বিভাগের বিষয় থেকে যেসব ইউনিটে প্রশ্ন হয়। কারা আবেদন করতে পারবে তা বিশ্ববিদ্যালয়ের বিজ্ঞপ্তিতে দেখে নাও।
                </p>
            )}
            {shown.length === 0 && <EmptyState icon="search" text="এই নামে কোনো ইউনিট পাওয়া যায়নি।" />}
            {[...groups].map(([university, list]) => (
                <section key={university} className="mt-7" aria-label={university}>
                    <h2 className="mb-3 text-lg font-semibold">{university}</h2>
                    <ul className="grid gap-3 sm:grid-cols-2">
                        {list.map((u) => (
                            <UnitCard
                                key={u.id}
                                unit={u}
                                exam={exams.find((e) => e.admission_unit_id === u.id)}
                                today={today}
                            />
                        ))}
                    </ul>
                </section>
            ))}
        </>
    );
}

function UnitCard({ unit, exam, today }: { unit: ListedUnit; exam?: AdmissionExam; today: string }) {
    const days = exam?.exam_on ? daysTo(exam.exam_on, today) : -1;
    return (
        <li>
            <Link
                href={`/admission/${unit.slug}`}
                className="card flex h-full items-start gap-3 p-4 outline-none hover:border-pri/60 focus-visible:ring-2 focus-visible:ring-pri/40"
            >
                <span className="grid size-13 shrink-0 place-items-center rounded-2xl bg-pri-soft font-display text-2xl font-bold text-pri">
                    {unit.unit ?? <Icon name="award" className="size-7" />}
                </span>
                <span className="min-w-0 flex-1">
                    <span className="block leading-snug font-semibold">
                        {unit.short} {unit.name}
                    </span>
                    <span className="mt-0.5 block text-sm text-mute">{unit.subject_names.join(', ')}</span>
                    <span className="mt-2 flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
                        {exam && <StatusChip exam={exam} today={today} />}
                        {exam && days >= 0 && (
                            <span className="font-semibold">
                                {banglaDay(exam.exam_on!, { day: 'numeric', month: 'long' })}, {daysText(days)}
                            </span>
                        )}
                        {unit.papers_count > 0 && <span className="text-mute">বিগত প্রশ্ন {unit.papers_count}টি</span>}
                    </span>
                </span>
                <Icon name="chevron" className="mt-4 size-5 shrink-0 -rotate-90 text-mute" />
            </Link>
        </li>
    );
}

const filters = [
    ['all', 'সব'],
    ['mine', 'আমার তালিকা'],
    ['open', 'আবেদন চলছে'],
    ['ahead', 'পরীক্ষা সামনে'],
    ['waiting', 'ফলের অপেক্ষা'],
    ['result', 'ফল'],
] as const;

type Filter = (typeof filters)[number][0];

function Calendar({
    units,
    exams,
    today,
    details,
}: {
    units: ListedUnit[];
    exams: AdmissionExam[];
    today: string;
    details: boolean;
}) {
    const [query, setQuery] = useState('');
    const [filter, setFilter] = useState<Filter>('all');
    const is = (e: AdmissionExam, f: Filter) => {
        if (f === 'all') return true;
        if (f === 'mine') return e.following;
        // An exam can be ahead while its applications are still open, so it counts under both.
        if (f === 'ahead') return !!e.exam_on && daysTo(e.exam_on, today) >= 0;
        return statusOf(e, today) === f;
    };
    const unitOf = (e: AdmissionExam) => units.find((u) => u.id === e.admission_unit_id);
    const matching = exams.filter((e) => {
        const u = unitOf(e);
        return found(query, e.title_bn, e.title_en, e.organisation, u?.institution ?? null, u?.university ?? null);
    });
    // Exams still ahead come first, nearest first, then those that are over.
    const over = (e: AdmissionExam) => (e.exam_on && daysTo(e.exam_on, today) < 0 ? 1 : 0);
    const shown = matching.filter((e) => is(e, filter)).sort((a, b) => over(a) - over(b));

    const { shown: onPage, pager } = usePages(shown, 20, filter + query);

    return (
        <>
            <Search value={query} set={setQuery} label="বিশ্ববিদ্যালয় বা পরীক্ষা খোঁজো" />
            <div role="group" aria-label="কোন পরীক্ষাগুলো দেখবে" className="mt-3 flex flex-wrap gap-2">
                {filters.map(([key, name]) => (
                    <button
                        key={key}
                        type="button"
                        className={chip(filter === key)}
                        aria-pressed={filter === key}
                        onClick={() => setFilter(key)}
                    >
                        {name} ({matching.filter((e) => is(e, key)).length})
                    </button>
                ))}
            </div>
            <p className="mt-3 text-sm text-mute">
                এখানে শুধু বিশ্ববিদ্যালয়ের নিজের ওয়েবসাইটে পাওয়া তারিখ থাকে। তালিকায় কোনো বিশ্ববিদ্যালয় না থাকলে তার তারিখ এখনো নিশ্চিত করা
                যায়নি।
            </p>
            {shown.length === 0 && (
                <EmptyState
                    icon="calendar"
                    text={
                        filter === 'mine'
                            ? 'তোমার তালিকায় এখনো কোনো পরীক্ষা নেই। যেটি দেবে সেটিতে “এই পরীক্ষা দেব” চাপো।'
                            : 'এই বাছাইয়ে কোনো পরীক্ষা নেই।'
                    }
                />
            )}
            <ul className="mt-4 grid gap-3 lg:grid-cols-2">
                {onPage.map((e) => {
                    const u = unitOf(e);
                    const days = e.exam_on ? daysTo(e.exam_on, today) : -1;
                    return (
                        <li key={e.id} className={`card flex flex-col gap-3 p-4 ${e.following ? 'border-pri' : ''}`}>
                            <div>
                                <div className="flex flex-wrap items-center gap-2 text-sm">
                                    <StatusChip exam={e} today={today} />
                                    {days >= 0 && <span className="font-semibold text-pri">{daysText(days)}</span>}
                                    {e.dates_tentative && (
                                        <span className="chip bg-warn-soft text-warn">তারিখ বদলাতে পারে</span>
                                    )}
                                </div>
                                <h2 className="mt-2 leading-snug font-semibold">{e.title_bn}</h2>
                                <p className="text-sm text-mute">{e.organisation}</p>
                            </div>
                            <ExamSteps exam={e} today={today} />
                            <div className="mt-auto flex flex-wrap items-center gap-x-4 gap-y-2">
                                <FollowButton exam={e} today={today} />
                                {u && (
                                    <Link
                                        href={`/admission/${u.slug}`}
                                        className="py-1 text-sm font-medium text-pri hover:underline"
                                    >
                                        প্রস্তুতি নাও
                                    </Link>
                                )}
                                {details && (
                                    <a
                                        href={`/circulars/${e.id}-${e.slug}`}
                                        className="py-1 text-sm font-medium text-pri hover:underline"
                                    >
                                        বিস্তারিত
                                    </a>
                                )}
                                <a
                                    href={e.link}
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    className="py-1 text-sm font-medium text-pri hover:underline"
                                >
                                    সূত্র: ভর্তি ওয়েবসাইট ↗
                                </a>
                            </div>
                        </li>
                    );
                })}
            </ul>
            {pager}
        </>
    );
}
