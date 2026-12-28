import MathText from '@/components/MathText';
import type { AdminQuestion } from '@/types/admin';
import { flagText, statusTone } from '@/types/admin';

const letters = ['A', 'B', 'C', 'D'];
const partLabels = ['ক', 'খ', 'গ', 'ঘ'];

export default function QuestionCard({ q, children }: { q: AdminQuestion; children?: React.ReactNode }) {
    const rate = q.answered_count ? Math.round((q.correct_count / q.answered_count) * 100) : null;

    return (
        <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-2 text-xs">
                <span className={`chip ${statusTone[q.status] ?? 'bg-line text-mute'}`}>{q.status}</span>
                <span className="text-mute">
                    #{q.id} · {q.subject?.name_en} · Ch {q.chapter?.number}: {q.chapter?.name}
                </span>
                <span className="text-mute">· {q.origin}</span>
                {q.type === 'cq' && <span className="chip bg-pri-soft text-pri">CQ</span>}
                {q.type === 'structured' && <span className="chip bg-pri-soft text-pri">Structured</span>}
                {q.stats_flag && <span className="chip bg-warn-soft text-warn">{flagText[q.stats_flag]}</span>}
                {q.sources?.map((s) => (
                    <span key={s.id} className="chip bg-line text-mute">
                        {[s.exam, s.board, s.institution, s.unit, s.year].filter(Boolean).join(' ')}
                    </span>
                ))}
                {q.report_count > 0 && <span className="chip bg-bad-soft text-bad">{q.report_count} reports</span>}
                {rate !== null && (
                    <span className="text-mute">
                        · {rate}% of {q.answered_count} correct
                    </span>
                )}
            </div>
            <p className="mt-2">
                <MathText text={q.stem} />
            </p>
            {q.image_url && <img src={q.image_url} alt="" className="mt-2 max-h-40 rounded-lg border border-line" />}
            {q.type === 'cq' || q.type === 'structured' ? (
                <ol className="mt-2 space-y-1 text-sm text-mute">
                    {q.parts?.map((p, i) => (
                        <li key={p.id}>
                            {q.type === 'cq' ? `${partLabels[i]})` : `(${'abcdefgh'[i]})`} <MathText text={p.prompt} />{' '}
                            [{p.marks}]
                        </li>
                    ))}
                </ol>
            ) : (
                <ol className="mt-2 grid gap-1 text-sm sm:grid-cols-2">
                    {q.options?.map((o, i) => (
                        <li key={o.id} className={o.is_correct ? 'font-semibold text-ok' : 'text-mute'}>
                            {letters[i]}. <MathText text={o.text} /> {o.is_correct && '✓'}
                        </li>
                    ))}
                </ol>
            )}
            {q.explanation && <p className="mt-2 text-sm text-mute">💡 {q.explanation}</p>}
            {q.examiner_note && <p className="mt-1 text-xs text-ok">{q.examiner_note}</p>}
            {children}
        </div>
    );
}
