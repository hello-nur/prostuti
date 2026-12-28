import { named, namedBn } from '@/lib/brand';
import { Link, router } from '@inertiajs/react';
import { Bars, chartInk, Legend, Share } from '@/components/ActivityCharts';
import ActivityDates, { AreaCredit, type Dates, daysBefore } from '@/components/ActivityDates';
import AdminLayout from '@/layouts/AdminLayout';
import type { Kept } from './Index';

interface Day {
    day: string;
    answers: number;
    right: number;
    wrong: number;
    minutes: number;
    xp: number;
}

interface Part {
    name_en: string;
    name_bn: string;
    chapter: string | null;
    answers: number;
    marked: number;
    right: number;
}

interface Line {
    at: string;
    until: string | null;
    kind: string;
    title: string | null;
    name_en: string | null;
    chapter: string | null;
    count: number;
    marked: number;
    right: number;
    area: string | null;
    label_en: string;
    label_bn: string;
}

const kinds: Record<string, string> = {
    started: 'Started a test · পরীক্ষা শুরু',
    answered: 'Answered questions · প্রশ্নের উত্তর',
    submitted: 'Finished a test · পরীক্ষা শেষ',
    dose: 'Finished the Daily Dose · ডেইলি ডোজ শেষ',
    tutor: 'Asked the AI tutor · এআই শিক্ষককে প্রশ্ন',
    written: 'Sent a written answer · লিখিত উত্তর',
    photo: 'Sent a photo of a question · প্রশ্নের ছবি',
    ielts_writing: 'IELTS Writing answer · আইইএলটিএস রাইটিং',
    ielts_speaking: 'IELTS Speaking test · আইইএলটিএস স্পিকিং',
    asked: 'Asked a teacher · শিক্ষককে প্রশ্ন',
    bookmark: 'Saved a question · প্রশ্ন বুকমার্ক',
    report: 'Reported a question · প্রশ্নে ভুল জানাল',
    support: 'Wrote to support · সাপোর্টে লিখল',
    level: 'Reached a new level · নতুন লেভেল',
    page: 'Opened a page · পাতা খুলল',
    joined: `${named('Joined Prostuti')} · ${namedBn('প্রস্তুতিতে যোগ দিল')}`,
};

const dhaka = 'Asia/Dhaka';
const clock = (iso: string) =>
    new Date(iso).toLocaleTimeString('en-GB', { hour: 'numeric', minute: '2-digit', hour12: true, timeZone: dhaka });
const date = (iso: string | null) =>
    iso ? new Date(iso).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', timeZone: dhaka }) : '–';
/** A day comes as its midnight in UTC, whatever the time zone of the reader. */
const dayText = (day: string, long = false) =>
    new Date(day).toLocaleDateString('en-GB', {
        day: 'numeric',
        month: long ? 'long' : 'short',
        weekday: long ? 'long' : undefined,
        timeZone: 'UTC',
    });
const time = (minutes: number) =>
    minutes < 60
        ? `${minutes} min`
        : `${Math.floor(minutes / 60)} h ${minutes % 60 ? `${minutes % 60} min` : ''}`.trim();
const hour = (h: number) => `${h % 12 || 12} ${h < 12 ? 'AM' : 'PM'}`;

function Tile({ name, value, note }: { name: string; value: string; note?: string }) {
    return (
        <div className="card p-4">
            <p className="text-xs text-mute">{name}</p>
            <p className="mt-1 text-2xl font-semibold">{value}</p>
            {note && <p className="mt-0.5 text-xs text-mute">{note}</p>}
        </div>
    );
}

function LogRow({ line }: { line: Line }) {
    const about = [line.label_en || (line.kind === 'level' ? null : line.title), line.name_en, line.chapter]
        .filter(Boolean)
        .join(' · ');
    const lasted = line.until && clock(line.until) !== clock(line.at);

    return (
        <li className="flex gap-4 py-2.5">
            <span className="w-20 shrink-0 text-xs text-mute tabular-nums">
                {clock(line.at)}
                {lasted && <span className="block">to {clock(line.until!)}</span>}
            </span>
            <span className="min-w-0 flex-1">
                <span className="block font-medium">{kinds[line.kind] ?? line.kind}</span>
                {about && <span className="block break-words text-mute">{about}</span>}
            </span>
            <span className="shrink-0 text-right text-xs text-mute">
                {line.marked > 0
                    ? `${line.right} of ${line.marked} right`
                    : line.count > 0 && `${line.count} questions`}
                {line.area && <span className="block">{line.area}</span>}
            </span>
        </li>
    );
}

export default function Show({
    student,
    dates,
    today,
    activity,
    day,
    log,
    kept,
}: {
    student: {
        id: ID;
        name: string;
        track?: string;
        district?: string | null;
        institution?: string | null;
        joined_at: string;
        last_seen_at?: string | null;
        streak: number;
        best_streak: number;
    };
    dates: Dates;
    today: string;
    activity: {
        days: Day[];
        hours: number[];
        subjects: Part[];
        weak: Part[];
        areas: { area: string; days: number; last_at: string }[];
    };
    day: string;
    log: Line[];
    kept: Kept;
}) {
    const url = `/admin/student-activity/${student.id}`;
    const show = (next: Dates & { day?: string }, only?: string[]) =>
        router.get(url, { ...next }, { preserveState: true, preserveScroll: true, only });
    const openDay = (d: string) => show({ ...dates, day: d }, ['day', 'log']);
    const total = (key: 'answers' | 'right' | 'wrong' | 'minutes' | 'xp') =>
        activity.days.reduce((n, d) => n + d[key], 0);
    const active = activity.days.filter((d) => d.answers > 0 || d.minutes > 0).length;
    const marked = total('right') + total('wrong');
    const busiest = Math.max(...activity.hours);
    const bars = (parts: (d: Day) => { label: string; value: number; ink: string }[], notes?: (d: Day) => string[]) =>
        activity.days.map((d) => ({
            key: d.day.slice(0, 10),
            title: dayText(d.day, true),
            tick: dayText(d.day),
            parts: parts(d),
            notes: notes?.(d),
        }));

    return (
        <AdminLayout title={`${student.name}: activity`}>
            <Link href="/admin/student-activity" className="text-sm text-pri hover:underline">
                ← All students · সব শিক্ষার্থী
            </Link>
            <h1 className="mt-2 text-2xl font-bold">{student.name}</h1>
            <p className="mt-1 text-sm text-mute">
                {[
                    student.track,
                    student.institution,
                    student.district,
                    `Joined ${date(student.joined_at)}`,
                    student.last_seen_at && `Last here ${date(student.last_seen_at)}, ${clock(student.last_seen_at)}`,
                ]
                    .filter(Boolean)
                    .join(' · ')}
            </p>
            <div className="mt-4 flex flex-wrap items-center justify-between gap-2">
                <ActivityDates dates={dates} today={today} onChange={(d) => show(d)} />
                <a href={`${url}/export?from=${dates.from}&to=${dates.to}`} className="btn-soft py-1.5 text-sm">
                    Download log (CSV) · লগ ডাউনলোড
                </a>
            </div>

            <div className="mt-4 grid grid-cols-2 gap-3 lg:grid-cols-4">
                <Tile name="Active days · সক্রিয় দিন" value={`${active} of ${activity.days.length}`} />
                <Tile
                    name="Questions answered · প্রশ্নের উত্তর"
                    value={total('answers').toLocaleString()}
                    note={marked ? `${Math.round((total('right') / marked) * 100)}% right · সঠিক` : undefined}
                />
                <Tile
                    name="Study time · পড়ার সময়"
                    value={time(total('minutes'))}
                    note={active ? `About ${time(Math.round(total('minutes') / active))} an active day` : undefined}
                />
                <Tile
                    name="Streak now · ধারাবাহিকতা"
                    value={`${student.streak} days`}
                    note={`Best ${student.best_streak} · ${total('xp').toLocaleString()} XP on these days`}
                />
            </div>

            <div className="mt-4 grid gap-4 lg:grid-cols-2">
                <section className="card p-4">
                    <h2 className="font-semibold">Questions each day · প্রতিদিনের প্রশ্ন</h2>
                    <Legend
                        parts={[
                            { label: 'Right · সঠিক', ink: chartInk.right },
                            { label: 'Wrong · ভুল', ink: chartInk.wrong },
                            { label: 'Not marked yet · এখনো নম্বর হয়নি', ink: chartInk.rest },
                        ]}
                    />
                    <Bars
                        label="Questions answered each day"
                        chosen={day}
                        onChoose={openDay}
                        bars={bars(
                            (d) => [
                                { label: 'right', value: d.right, ink: chartInk.right },
                                { label: 'wrong', value: d.wrong, ink: chartInk.wrong },
                                { label: 'not marked', value: d.answers - d.right - d.wrong, ink: chartInk.rest },
                            ],
                            (d) => [`${d.xp} XP`],
                        )}
                    />
                    <p className="mt-2 text-xs text-mute">Press a day to see its log below.</p>
                </section>
                <section className="card p-4">
                    <h2 className="font-semibold">Minutes each day · প্রতিদিনের সময়</h2>
                    <p className="mt-1 text-xs text-mute">
                        An estimate: a pause of more than 10 minutes does not count.
                    </p>
                    <Bars
                        label="Minutes studied each day"
                        unit=" min"
                        chosen={day}
                        onChoose={openDay}
                        bars={bars((d) => [{ label: 'studied', value: d.minutes, ink: chartInk.right }])}
                    />
                </section>
                <section className="card p-4">
                    <h2 className="font-semibold">Time of day · দিনের কোন সময়ে</h2>
                    <p className="mt-1 text-xs text-mute">
                        {busiest > 0
                            ? `Answers in each hour, Bangladesh time. Busiest from ${hour(activity.hours.indexOf(busiest))}.`
                            : 'Answers in each hour, Bangladesh time.'}
                    </p>
                    <Bars
                        label="Answers in each hour of the day"
                        ticks={6}
                        bars={activity.hours.map((n, h) => ({
                            key: String(h),
                            title: `${hour(h)} to ${hour((h + 1) % 24)}`,
                            tick: hour(h),
                            parts: [{ label: 'answers', value: n, ink: chartInk.right }],
                        }))}
                    />
                </section>
                <section className="card p-4">
                    <h2 className="font-semibold">Subjects · বিষয়</h2>
                    {activity.subjects.length === 0 && (
                        <p className="mt-2 text-sm text-mute">No answers on these days.</p>
                    )}
                    <ul className="mt-2 divide-y divide-line text-sm">
                        {activity.subjects.map((s) => (
                            <li key={s.name_en} className="flex items-center justify-between gap-3 py-2">
                                <span className="min-w-0">
                                    {s.name_en}
                                    <span className="block text-xs text-mute">{s.answers} questions</span>
                                </span>
                                <Share right={s.right} of={s.marked} />
                            </li>
                        ))}
                    </ul>
                </section>
                <section className="card p-4">
                    <h2 className="font-semibold">Needs help with · যেখানে সাহায্য দরকার</h2>
                    <p className="mt-1 text-xs text-mute">Chapters with the most wrong answers, from 5 answers up.</p>
                    {activity.weak.length === 0 && (
                        <p className="mt-2 text-sm text-mute">No weak chapter on these days.</p>
                    )}
                    <ul className="mt-2 divide-y divide-line text-sm">
                        {activity.weak.map((s) => (
                            <li
                                key={`${s.name_en} ${s.chapter}`}
                                className="flex items-center justify-between gap-3 py-2"
                            >
                                <span className="min-w-0">
                                    {s.chapter}
                                    <span className="block text-xs text-mute">{s.name_en}</span>
                                </span>
                                <Share right={s.right} of={s.marked} />
                            </li>
                        ))}
                    </ul>
                </section>
                <section className="card p-4">
                    <h2 className="font-semibold">Area · এলাকা</h2>
                    <p className="mt-1 text-sm">On the profile: {student.district || 'no district'}</p>
                    {activity.areas.length > 0 ? (
                        <>
                            <ul className="mt-2 divide-y divide-line text-sm">
                                {activity.areas.map((a) => (
                                    <li key={a.area} className="flex justify-between gap-3 py-2">
                                        {a.area}
                                        <span className="text-xs text-mute">
                                            {a.days} {a.days === 1 ? 'day' : 'days'}, last {date(a.last_at)}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                            <AreaCredit />
                        </>
                    ) : (
                        <p className="mt-2 text-sm text-mute">
                            {kept.area
                                ? 'No area is known for these days.'
                                : 'Areas are not being recorded. You can turn that on in Student activity.'}
                        </p>
                    )}
                </section>
            </div>

            <section className="card mt-4 p-4 text-sm">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <h2 className="text-base font-semibold">{dayText(day, true)} · দিনের লগ</h2>
                    <div className="flex gap-2">
                        <button
                            type="button"
                            className="btn-soft py-1.5"
                            disabled={day <= dates.from}
                            onClick={() => openDay(daysBefore(day, 1))}
                        >
                            ← Day before
                        </button>
                        <button
                            type="button"
                            className="btn-soft py-1.5"
                            disabled={day >= dates.to}
                            onClick={() => openDay(daysBefore(day, -1))}
                        >
                            Day after →
                        </button>
                    </div>
                </div>
                {log.length === 0 ? (
                    <p className="mt-3 text-mute">Nothing on this day · এই দিনে কিছু নেই</p>
                ) : (
                    <ol className="mt-2 divide-y divide-line">
                        {log.map((line, i) => (
                            <LogRow key={i} line={line} />
                        ))}
                    </ol>
                )}
                {!kept.pages && (
                    <p className="mt-3 text-xs text-mute">
                        Opened pages are not being recorded. You can turn that on in Student activity.
                    </p>
                )}
            </section>
        </AdminLayout>
    );
}
