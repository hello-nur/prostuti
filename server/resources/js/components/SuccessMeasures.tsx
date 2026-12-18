export interface MetricWeek {
    from: string;
    to: string;
    days: number;
    new_students: number;
    return_rate: number | null;
    weekly_active: number;
    streak_share: number | null;
    answers_per_student: number | null;
    answers: number;
    strong_moves: number;
    reports_per_1000: number | null;
    ai_calls: number;
    ai_tokens: number;
    ai_calls_per_student: number | null;
    ai_cost_per_student: number | null;
}

const fixed = (v: number | null, digits = 1, suffix = '') => (v === null ? '–' : `${v.toFixed(digits)}${suffix}`);

// Measures are the seven success measures from the phase 1 plan, in English and Bangla, with how each week shows them.
export const measures: { key: string; en: string; bn: string; show: (w: MetricWeek) => string }[] = [
    { key: 'new', en: 'New students', bn: 'নতুন শিক্ষার্থী', show: (w) => w.new_students.toLocaleString() },
    { key: 'return', en: 'Day-7 return rate', bn: '৭ম দিনে ফেরার হার', show: (w) => fixed(w.return_rate, 0, '%') },
    {
        key: 'streak',
        en: 'Weekly students on a 7-day streak',
        bn: '৭ দিনের ধারাবাহিকতায় সাপ্তাহিক শিক্ষার্থী',
        show: (w) => `${fixed(w.streak_share, 0, '%')} of ${w.weekly_active.toLocaleString()}`,
    },
    {
        key: 'answers',
        en: 'Questions per active student per day',
        bn: 'প্রতি সক্রিয় শিক্ষার্থীর দৈনিক প্রশ্ন',
        show: (w) => fixed(w.answers_per_student),
    },
    {
        key: 'strong',
        en: 'Chapters moved to Strong or Mastered',
        bn: 'দক্ষ বা আয়ত্তে ওঠা অধ্যায়',
        show: (w) => w.strong_moves.toLocaleString(),
    },
    {
        key: 'reports',
        en: 'Reports per 1,000 answers',
        bn: 'প্রতি ১,০০০ উত্তরে রিপোর্ট',
        show: (w) => fixed(w.reports_per_1000),
    },
    {
        key: 'ai',
        en: 'AI calls and cost per weekly student',
        bn: 'সাপ্তাহিক শিক্ষার্থী প্রতি AI কল ও খরচ',
        show: (w) => `${fixed(w.ai_calls_per_student)} · ৳${fixed(w.ai_cost_per_student, 2)}`,
    },
];

export function weekLabel(w: MetricWeek) {
    const f = (d: string) =>
        new Date(d).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', timeZone: 'UTC' });
    return `${f(w.from)} – ${f(w.to)}`;
}
