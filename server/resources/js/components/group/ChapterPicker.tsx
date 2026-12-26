import type { SubjectOption } from '@/components/group/types';
import { say, t } from '@/lib/lang';

/** Picks a subject and one of its chapters. */
export default function ChapterPicker({
    subjects,
    subject,
    chapter,
    onChange,
    anyChapter,
}: {
    subjects: SubjectOption[];
    subject: number | null;
    chapter: number | null;
    onChange: (subject: number | null, chapter: number | null) => void;
    /** What the empty choice of chapter says. */
    anyChapter: string;
}) {
    const chosen = subjects.find((s) => s.id === subject);
    return (
        <div className="grid gap-2 sm:grid-cols-2">
            <select
                className="field"
                aria-label={t('Subject')}
                value={subject ?? ''}
                onChange={(e) => onChange(Number(e.target.value) || null, null)}
            >
                {!subject && <option value="">{t('Choose a subject')}</option>}
                {subjects.map((s) => (
                    <option key={s.id} value={s.id}>
                        {say(s.name_en, s.name_bn)}
                    </option>
                ))}
            </select>
            <select
                className="field"
                aria-label={t('Chapter')}
                value={chapter ?? ''}
                onChange={(e) => onChange(subject, Number(e.target.value) || null)}
            >
                <option value="">{anyChapter}</option>
                {chosen?.chapters.map((c) => (
                    <option key={c.id} value={c.id}>
                        {c.number}. {c.name}
                    </option>
                ))}
            </select>
        </div>
    );
}
