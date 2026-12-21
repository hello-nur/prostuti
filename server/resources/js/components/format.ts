import type { Attempt } from '@/types';

export function scoreText(a: Attempt): string {
    if (!a.submitted_at && (a.mode === 'mock' || a.mode === 'exam' || a.mode === 'placement')) return 'In progress';
    const answered = a.correct + a.wrong;
    if (!a.submitted_at && answered === 0) return 'Not started';
    if (a.mode === 'practice' || a.mode === 'daily') return `${a.correct}/${answered || 0} correct`;
    return `${round(a.score)}/${a.total}`;
}

export function round(n: number): string {
    return Number.isInteger(n) ? String(n) : n.toFixed(2).replace(/0$/, '');
}

export function dateText(iso: string): string {
    return new Date(iso).toLocaleString('en-GB', {
        day: 'numeric',
        month: 'short',
        hour: 'numeric',
        minute: '2-digit',
    });
}
