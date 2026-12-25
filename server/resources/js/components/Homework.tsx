import { Link } from '@inertiajs/react';
import Icon from '@/components/Icon';
import { dateLocale, say, t } from '@/lib/lang';

/** Homework a teacher gave, with how the class is doing. */
export interface Homework {
    id: number;
    classroom_id: number;
    class_name: string;
    kind: 'practice' | 'mock' | 'chapter';
    title: string;
    count: number;
    minutes: number | null;
    due_at: string;
    chapter?: { name: string };
    subject?: { name_en: string; name_bn: string };
    students: number;
    finished: number;
    /** The finished students' average, out of 100. */
    average: number | null;
}

export const kindNames: Record<Homework['kind'], string> = {
    practice: t('Practice questions'),
    mock: t('Timed test'),
    chapter: t('Finish a chapter'),
};

export const dayAndTime = (iso: string) =>
    new Date(iso).toLocaleString(dateLocale, {
        timeZone: 'Asia/Dhaka',
        weekday: 'short',
        day: 'numeric',
        month: 'short',
        hour: 'numeric',
        minute: '2-digit',
    });

/** One homework in a list: what it is, when it ends, and how many finished. */
export function HomeworkRow({
    homework: h,
    href,
    withClass,
}: {
    homework: Homework;
    href?: string;
    withClass?: boolean;
}) {
    const over = Date.parse(h.due_at) < Date.now();
    const about = [
        withClass ? h.class_name : kindNames[h.kind],
        say(h.subject?.name_en, h.subject?.name_bn),
        over ? t('Ended {0}', dayAndTime(h.due_at)) : t('Last time: {0}', dayAndTime(h.due_at)),
    ].filter(Boolean);
    const inside = (
        <>
            <span className="min-w-0 flex-1 basis-52">
                <span className="block font-semibold">{h.title}</span>
                <span className="block text-sm text-mute">{about.join(' · ')}</span>
            </span>
            <span className="flex items-center gap-4 text-sm">
                <span>
                    <b className="tabular-nums">
                        {h.finished}/{h.students}
                    </b>{' '}
                    <span className="text-mute">{t('finished')}</span>
                </span>
                {h.average !== null && (
                    <span>
                        <b className="tabular-nums">{h.average}%</b>{' '}
                        <span className="text-mute">{t('average mark')}</span>
                    </span>
                )}
            </span>
        </>
    );
    const row = 'flex flex-wrap items-center gap-x-4 gap-y-1 p-4';

    if (!href) return <div className={row}>{inside}</div>;
    return (
        <Link href={href} className={`${row} hover:bg-pri-soft/40`}>
            {inside}
            <span className="ml-auto inline-flex items-center gap-1 text-sm font-semibold text-pri">
                {t('See marks')}
                <Icon name="chevron" className="size-4 -rotate-90" />
            </span>
        </Link>
    );
}
