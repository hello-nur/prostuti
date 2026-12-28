import type { Attempt } from '@/types';
import { dateLocale, language, t } from '@/lib/lang';

export function scoreText(a: Attempt): string {
    if (!a.submitted_at && (a.mode === 'mock' || a.mode === 'exam' || a.mode === 'placement' || a.mode === 'battle'))
        return t('In progress');
    const answered = a.correct + a.wrong;
    if (!a.submitted_at && answered === 0) return t('Not started');
    if (a.mode === 'practice' || a.mode === 'daily') return t('{0}/{1} correct', a.correct, answered || 0);
    return `${round(a.score)}/${a.total}`;
}

export function round(n: number): string {
    return Number.isInteger(n) ? String(n) : n.toFixed(2).replace(/0$/, '');
}

export function dateText(iso: string): string {
    return new Date(iso)
        .toLocaleString(dateLocale, {
            day: 'numeric',
            month: 'short',
            hour: 'numeric',
            minute: '2-digit',
            hour12: true,
        })
        .replace(/[ap]m$/, (half) => half.toUpperCase());
}

const titleStart: [RegExp, () => string][] = [
    [/^Practice: /, () => `${t('Practice')}: `],
    [/^Mock test: /, () => `${t('Mock test')}: `],
    [/^AI practice: /, () => `${t('AI practice')}: `],
    [/^AI test: /, () => `${t('AI test')}: `],
    [/^Battle: /, () => `${t('Battle')}: `],
    [/^Group practice: /, () => `${t('Group practice')}: `],
    [/^Daily Dose /, () => `${t('Daily Dose')} `],
    [/^Review /, () => `${t('Review')} `],
    [/^Placement test$/, () => t('Placement test')],
    [/^Offline practice$/, () => t('Offline practice')],
];

/** testTitle shows the titles Prostuti gives to tests, such as "Daily Dose 22 Dec", in the student's language. */
export function testTitle(title: string): string {
    if (language === 'en') return title;
    const start = titleStart.find(([match]) => match.test(title));
    if (start) {
        const shown = title
            .replace(start[0], start[1]())
            .replace(/ and (\d+) more(?= \(|$)/, (_, n: string) => ` ${t('and {0} more', n)}`);
        return shown.replace(/(\d{1,2}) ([A-Z][a-z]{2})$/, (all, day: string, month) => {
            const at = new Date(`${day} ${month} 2024`);
            return Number.isNaN(at.getTime())
                ? all
                : at.toLocaleDateString(dateLocale, { day: 'numeric', month: 'short' });
        });
    }
    const challenge = /^Challenge (with|from) (.+)$/.exec(title);
    return challenge ? t('Challenge: {0}', challenge[2]) : title;
}

/** The names of question difficulties 1 to 5, as students pick them. */
export const difficultyNames = [t('Very easy'), t('Easy'), t('Medium'), t('Hard'), t('Very hard')];

export const difficultyName = (level: number) => difficultyNames[level - 1] ?? '';
