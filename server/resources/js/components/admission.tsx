import { router } from '@inertiajs/react';
import { useState } from 'react';
import Icon from '@/components/Icon';
import { dayOf, daysTo } from '@/components/examDates';
import type { ExamDates } from '@/types';

// The admission section is in Bangla only, whatever language the rest of the site is in, so its words are written here
// and not in the translations.

export interface AdmissionUnit {
    id: ID;
    slug: string;
    university: string;
    short: string;
    name: string;
    institution: string;
    unit: string | null;
    subjects: string[];
    tracks: string[];
    questions: number;
    minutes: number;
    negative_mark: number;
    /** How many questions the circular gives each subject, by slug; empty when it does not say. */
    split: Record<string, number>;
    link: string;
    source_name: string | null;
    source_link: string | null;
}

export interface AdmissionExam extends ExamDates {
    admission_unit_id: ID | null;
    following: boolean;
}

export type Status = 'today' | 'open' | 'soon' | 'ahead' | 'waiting' | 'result' | 'unknown';

const statuses: Record<Status, { name: string; style: string }> = {
    today: { name: 'আজ পরীক্ষা', style: 'bg-bad-soft text-bad' },
    open: { name: 'আবেদন চলছে', style: 'bg-ok-soft text-ok' },
    soon: { name: 'আবেদন শুরু হয়নি', style: 'bg-sky-soft text-sky' },
    ahead: { name: 'পরীক্ষা সামনে', style: 'bg-warn-soft text-warn' },
    waiting: { name: 'ফলের অপেক্ষা', style: 'bg-grape-soft text-grape' },
    result: { name: 'ফল প্রকাশের দিন পেরিয়েছে', style: 'bg-line text-ink' },
    unknown: { name: 'পরীক্ষার তারিখ জানা নেই', style: 'bg-line text-ink' },
};

/** Where an exam stands today, worked out from its dates so that it is never out of date. */
export function statusOf(exam: ExamDates, today: string): Status {
    const until = (day: string) => daysTo(day, today);
    if (exam.result_on && until(exam.result_on) <= 0) return 'result';
    if (exam.exam_on && until(exam.exam_on) < 0) return 'waiting';
    if (exam.exam_on && until(exam.exam_on) === 0) return 'today';
    if (exam.apply_from && until(exam.apply_from) > 0) return 'soon';
    if (Date.parse(exam.deadline) > Date.now() && until(dayOf(exam.deadline)) >= 0) return 'open';
    return exam.exam_on ? 'ahead' : 'unknown';
}

export function StatusChip({ exam, today }: { exam: ExamDates; today: string }) {
    const s = statuses[statusOf(exam, today)];
    return <span className={`chip ${s.style}`}>{s.name}</span>;
}

/** Dates are in Bangla on every device, with the digits students type. */
export const banglaDay = (
    day: string,
    options: Intl.DateTimeFormatOptions = { day: 'numeric', month: 'short', year: 'numeric' },
) => new Date(day).toLocaleDateString('bn-BD-u-nu-latn', { ...options, timeZone: 'UTC' });

export function banglaTime(time: string): string {
    const [hour, minute] = time.split(':').map(Number);
    const part = hour < 12 ? 'সকাল' : hour < 15 ? 'দুপুর' : 'বিকাল';
    return `${part} ${hour % 12 || 12}:${String(minute).padStart(2, '0')}`;
}

export function daysText(days: number): string {
    if (days === 0) return 'আজ';
    if (days === 1) return 'আগামীকাল';
    return `${days} দিন বাকি`;
}

/** Puts an exam on the student's own list, which adds the countdown on Home and the reminders. */
export function FollowButton({ exam, today }: { exam: AdmissionExam; today: string }) {
    const [busy, setBusy] = useState(false);
    const sat = !!exam.exam_on && daysTo(exam.exam_on, today) < 0;
    const options = {
        preserveScroll: true,
        preserveState: true,
        onStart: () => setBusy(true),
        onFinish: () => setBusy(false),
    };
    const url = `/exam-calendar/${exam.id}/follow`;

    return (
        <button
            type="button"
            className={exam.following ? 'btn-soft py-2' : 'btn-pri py-2'}
            aria-pressed={exam.following}
            disabled={busy}
            onClick={() => (exam.following ? router.delete(url, options) : router.post(url, {}, options))}
        >
            {exam.following && <Icon name="check" className="size-4" />}
            {exam.following ? 'আমার তালিকায় আছে' : sat ? 'ফলের খবর চাই' : 'এই পরীক্ষা দেব'}
        </button>
    );
}

/** The four days of an exam in order, with the next one marked. */
export function ExamSteps({ exam, today }: { exam: ExamDates; today: string }) {
    const opens = !!exam.apply_from && daysTo(exam.apply_from, today) > 0;
    const steps = [
        opens
            ? { label: 'আবেদন শুরু', day: exam.apply_from!.slice(0, 10) }
            : { label: 'আবেদনের শেষ দিন', day: dayOf(exam.deadline) },
        { label: 'প্রবেশপত্র', day: exam.admit_card_on },
        { label: 'পরীক্ষা', day: exam.exam_on, time: exam.exam_time },
        { label: 'ফলাফল', day: exam.result_on },
    ];
    const next = steps.findIndex((s) => s.day && daysTo(s.day, today) >= 0);

    return (
        <dl className="grid grid-cols-2 gap-2 text-sm sm:grid-cols-4">
            {steps.map((s, i) => {
                const past = !!s.day && daysTo(s.day, today) < 0;
                return (
                    <div
                        key={s.label}
                        className={`rounded-xl px-3 py-2 ${i === next ? 'bg-pri-soft text-pri' : 'bg-bg'}`}
                    >
                        <dt className={i === next ? '' : 'text-mute'}>{s.label}</dt>
                        <dd className={`font-semibold ${past || !s.day ? 'text-mute' : ''}`}>
                            {s.day ? banglaDay(s.day) : 'তারিখ জানা নেই'}
                            {s.day && s.time && <span className="block font-medium">{banglaTime(s.time)}</span>}
                        </dd>
                    </div>
                );
            })}
        </dl>
    );
}

export function Tabs<T extends string>({
    tabs,
    now,
    pick,
    label,
}: {
    tabs: [T, string][];
    now: T;
    pick: (tab: T) => void;
    label: string;
}) {
    return (
        <div role="group" aria-label={label} className="flex gap-1 rounded-2xl bg-line/60 p-1">
            {tabs.map(([key, name]) => (
                <button
                    key={key}
                    type="button"
                    aria-pressed={now === key}
                    onClick={() => pick(key)}
                    className={`min-h-11 ${tabs.length > 4 ? 'flex-auto' : 'flex-1'} rounded-xl px-2 text-sm font-semibold outline-none focus-visible:ring-2 focus-visible:ring-pri/40 sm:text-base ${
                        now === key ? 'bg-card text-pri shadow-sm' : 'text-mute hover:text-ink'
                    }`}
                >
                    {name}
                </button>
            ))}
        </div>
    );
}

/** The open tab is kept in the address, so going back or sharing the page opens the same one. */
export function useTab<T extends string>(tabs: readonly T[]): [T, (tab: T) => void] {
    const [tab, setTab] = useState<T>(() => {
        const asked = typeof window === 'undefined' ? null : new URLSearchParams(window.location.search).get('tab');
        return tabs.find((x) => x === asked) ?? tabs[0];
    });
    return [
        tab,
        (next) => {
            setTab(next);
            router.replace({
                url: next === tabs[0] ? window.location.pathname : `${window.location.pathname}?tab=${next}`,
                preserveScroll: true,
                preserveState: true,
            });
        },
    ];
}
