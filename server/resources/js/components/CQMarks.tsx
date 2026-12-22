import MathText from '@/components/MathText';
import { t } from '@/lib/lang';

export interface CQPartInfo {
    id: number;
    part: number;
    prompt: string;
    marks: number;
    model_answer: string | null;
}

export interface CQAnswerPart {
    id: number;
    cq_part_id: number;
    answer: string | null;
    has_image: boolean;
    ai_marks: number | null;
    read: string | null;
    missing: string | null;
    feedback: string | null;
    teacher_marks: number | null;
}

export const cqLetters = ['ক', 'খ', 'গ', 'ঘ'];
export const structuredLetters = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h'];

/** partLabel names a part counted from 1: ক–ঘ for a creative question, (a)–(h) for a structured one. */
export function partLabel(type: string | undefined, part: number): string {
    if (type === 'structured') return `${structuredLetters[part - 1] ?? part})`;
    return `${cqLetters[part - 1] ?? part})`;
}

/** One part of a marked creative answer: what the student wrote, the mark, what was missing and the model answer. */
export function CQPartResult({
    info,
    part,
    answerId,
    kind,
    children,
}: {
    info: CQPartInfo;
    kind?: string;
    part: CQAnswerPart | undefined;
    answerId: number;
    children?: React.ReactNode;
}) {
    const marks = part ? (part.teacher_marks ?? part.ai_marks) : 0;

    return (
        <li className="card p-4">
            <div className="flex items-start gap-3">
                <p className="min-w-0 flex-1">
                    <span className="mr-2 font-semibold">{partLabel(kind, info.part)}</span>
                    <MathText text={info.prompt} />
                </p>
                <span
                    className={`chip shrink-0 ${marks === info.marks ? 'bg-ok-soft text-ok' : 'bg-pri-soft text-pri'}`}
                    title={part?.teacher_marks != null ? t('Mark set by your teacher') : t('Mark given by the AI')}
                >
                    {marks ?? '–'} / {info.marks}
                    {part?.teacher_marks != null && ' ✎'}
                </span>
            </div>
            {!part ? (
                <p className="mt-2 text-sm text-mute">{t('Not answered')}</p>
            ) : (
                <div className="mt-2 grid gap-2 text-sm">
                    {part.has_image && (
                        <a href={`/cq-answers/${answerId}/parts/${part.id}/image`} target="_blank" rel="noreferrer">
                            <img
                                src={`/cq-answers/${answerId}/parts/${part.id}/image`}
                                alt={t('Photo of the handwritten answer')}
                                className="max-h-48 rounded-lg border border-line"
                            />
                        </a>
                    )}
                    {(part.answer || part.read) && (
                        <p className="whitespace-pre-line rounded-lg bg-bg p-2">
                            <span className="block text-xs text-mute">{t('Your answer')}</span>
                            {part.answer || part.read}
                        </p>
                    )}
                    {part.missing && (
                        <p>
                            <b>{t('Missing')}:</b> {part.missing}
                        </p>
                    )}
                    {part.feedback && <p className="text-mute">💡 {part.feedback}</p>}
                </div>
            )}
            {info.model_answer && (
                <p className="mt-2 rounded-lg bg-ok-soft p-2 text-sm">
                    <span className="block text-xs text-mute">{t('Model answer')}</span>
                    <MathText text={info.model_answer} />
                </p>
            )}
            {children}
        </li>
    );
}
