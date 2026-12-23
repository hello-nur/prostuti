import { useForm } from '@inertiajs/react';
import { useEffect, useRef } from 'react';
import { t } from '@/lib/lang';

const reasonText: Record<string, string> = {
    wrong_answer: t('The marked answer is wrong'),
    no_correct_option: t('No option is correct'),
    unclear: t('The question is unclear'),
    typo: t('Spelling or typing mistake'),
    out_of_syllabus: t('Not in the syllabus'),
    other: t('Something else'),
};

/** Sends a mistake a student found in a question to the reviewers. */
export default function ReportDialog({
    questionId,
    number,
    reasons,
    onClose,
}: {
    questionId: number;
    number: number;
    reasons: string[];
    onClose: () => void;
}) {
    const form = useForm({ question_id: questionId, reason: reasons[0] ?? 'other', note: '' });
    const dialog = useRef<HTMLDialogElement>(null);
    useEffect(() => dialog.current?.showModal(), []);

    return (
        <dialog
            ref={dialog}
            onClose={onClose}
            aria-labelledby="report-title"
            className="card m-auto w-[calc(100%-2rem)] max-w-md p-5 text-ink backdrop:bg-black/50"
        >
            <form
                className="space-y-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/reports', { preserveScroll: true, preserveState: true, onSuccess: onClose });
                }}
            >
                <h2 id="report-title" className="font-semibold">
                    {t('Report question {0}', number)}
                </h2>
                <select
                    className="field"
                    aria-label={t('Report a mistake')}
                    value={form.data.reason}
                    onChange={(e) => form.setData('reason', e.target.value)}
                >
                    {reasons.map((r) => (
                        <option key={r} value={r}>
                            {reasonText[r] ?? r}
                        </option>
                    ))}
                </select>
                <textarea
                    className="field"
                    rows={3}
                    aria-label={t('What is wrong? (optional)')}
                    placeholder={t('What is wrong? (optional)')}
                    value={form.data.note}
                    onChange={(e) => form.setData('note', e.target.value)}
                />
                <div className="flex justify-end gap-2">
                    <button type="button" className="btn-soft" onClick={onClose}>
                        {t('Cancel')}
                    </button>
                    <button className="btn-bad" disabled={form.processing}>
                        {t('Send report')}
                    </button>
                </div>
            </form>
        </dialog>
    );
}
