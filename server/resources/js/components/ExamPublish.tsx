import { router } from '@inertiajs/react';
import { useState } from 'react';
import { confirmAction } from '@/components/confirm';
import { dhakaTime, type Exam } from '@/types';

/** Who the exam is for, with the class, because SSC and HSC both have a group called Science. */
export function examGroup(exam: Pick<Exam, 'track'>): string {
    return exam.track ? [exam.track.level?.name_en, exam.track.name_en].filter(Boolean).join(' · ') : 'Every student';
}

export function examWindow(exam: Pick<Exam, 'starts_at' | 'ends_at'>): string {
    if (!exam.starts_at) return 'Any time';
    if (!exam.ends_at) return dhakaTime(exam.starts_at);
    const day = (iso: string) => new Date(iso).toLocaleDateString('en-CA', { timeZone: 'Asia/Dhaka' });
    const sameDay = day(exam.starts_at) === day(exam.ends_at);
    return `${dhakaTime(exam.starts_at)} – ${dhakaTime(exam.ends_at, !sameDay)}`;
}

/** Says when a live exam closes too soon for a student who starts now to get its full time. */
export function shortTime(exam: Exam, now: string): string | null {
    if (exam.kind !== 'live' || !exam.starts_at || !exam.ends_at || Date.parse(exam.starts_at) > Date.parse(now))
        return null;
    const left = Math.floor((Date.parse(exam.ends_at) - Date.parse(now)) / 60_000);
    if (left < 0 || left >= exam.duration_minutes) return null;
    return `It closes in ${left} minutes, so students will not get the full ${exam.duration_minutes} minutes.`;
}

/** Asks first, saying who will see the exam and when, then publishes it. */
export function PublishExam({
    exam,
    now,
    disabled = false,
    className = 'btn-pri',
    label = 'Publish exam',
}: {
    exam: Exam;
    now: string;
    disabled?: boolean;
    className?: string;
    label?: string;
}) {
    const [busy, setBusy] = useState(false);
    const publish = async () => {
        const live = exam.kind === 'live';
        const text = [
            `For: ${examGroup(exam)}.`,
            live ? `Open: ${examWindow(exam)}.` : 'Students can sit it any time.',
            live && 'Students also get a notice.',
            shortTime(exam, now),
        ];
        const yes = await confirmAction({
            title: `Publish “${exam.title}”?`,
            text: text.filter(Boolean).join(' '),
            confirm: 'Publish exam',
            icon: 'question',
        });
        if (!yes) return;
        router.post(
            `/admin/exams/${exam.id}/publication`,
            {},
            { preserveScroll: true, onStart: () => setBusy(true), onFinish: () => setBusy(false) },
        );
    };

    return (
        <button
            type="button"
            className={className}
            disabled={disabled || busy}
            aria-label={`${label}: ${exam.title}`}
            onClick={publish}
        >
            {label}
        </button>
    );
}

export async function hideExam(exam: Exam) {
    const yes = await confirmAction({
        title: `Hide “${exam.title}”?`,
        text: 'Students will no longer see it until you publish it again. Nothing is deleted.',
        confirm: 'Hide from students',
        tone: 'bad',
    });
    if (yes) router.delete(`/admin/exams/${exam.id}/publication`, { preserveScroll: true });
}
