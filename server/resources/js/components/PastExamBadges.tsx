import { t } from '@/lib/lang';
import { place } from '@/lang/places';
import type { PastExam } from '@/types';

/** pastExamName is where a question came, such as "RU-2021 · A unit" or "SSC · Dhaka Board 2023". */
export function pastExamName(s: PastExam): string {
    if (s.board) {
        const exam = s.exam === 'SSC' || s.exam === 'HSC' ? t(s.exam) : s.exam;
        return `${exam} · ${t('{0} Board {1}', place(s.board), s.year)}`;
    }
    const unit = s.unit && (/unit|ইউনিট/i.test(s.unit) ? s.unit : t('{0} unit', s.unit));
    const name = [`${s.institution || s.exam}-${s.year}`, unit].filter(Boolean).join(' · ');
    return s.exam === 'Test exam' ? `${t('Test exam')} · ${name}` : name;
}

/** One badge for each real exam a question came in. */
export default function PastExamBadges({ exams }: { exams?: PastExam[] | null }) {
    return exams?.map((s) => (
        <span key={pastExamName(s)} className="chip bg-sun text-sun-ink" title={t('This question came in this exam.')}>
            {pastExamName(s)}
        </span>
    ));
}
