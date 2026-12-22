import { dateLocale, t } from '@/lib/lang';

const DAY = 86_400_000;

/** Days from today to a day; both are Bangladesh days written as YYYY-MM-DD at the start. */
export const daysTo = (day: string, today: string) =>
    Math.round((Date.parse(day.slice(0, 10)) - Date.parse(today.slice(0, 10))) / DAY);

/** The Bangladesh day of a moment. */
export const dayOf = (iso: string) => new Date(Date.parse(iso) + 6 * 3_600_000).toISOString().slice(0, 10);

export const showDay = (day: string, options: Intl.DateTimeFormatOptions = { day: 'numeric', month: 'short' }) =>
    new Date(day).toLocaleDateString(dateLocale, { ...options, timeZone: 'UTC' });

export const showTime = (time: string) =>
    new Date(`2000-01-01T${time}:00Z`).toLocaleTimeString(dateLocale, {
        hour: 'numeric',
        minute: '2-digit',
        hour12: true,
        timeZone: 'UTC',
    });

export function daysLeft(days: number): string {
    if (days === 0) return t('Today');
    if (days === 1) return t('Tomorrow');
    return t('{0} days left', days);
}
