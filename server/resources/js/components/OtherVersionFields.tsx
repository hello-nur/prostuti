import { useState } from 'react';
import MathText from '@/components/MathText';

export interface OtherVersion {
    stem: string;
    options: string[];
    pairs: string[];
    parts: { prompt: string; model_answer: string }[];
    explanation: string;
}

interface Original {
    type: string;
    stem: string;
    options: string[];
    pairs: string[];
    parts: { prompt: string; model_answer: string }[];
    explanation: string;
}

function xsrf(): string {
    const m = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return m ? decodeURIComponent(m[1]) : '';
}

const isBangla = (q: Original) =>
    /[\u0980-\u09ff]/.test([q.stem, ...q.options, ...q.pairs, ...q.parts.map((p) => p.prompt)].join(' '));

/** The question's text in its other version, beside the original so both keep the same options in the same order. */
export default function OtherVersionFields({
    questionId,
    original,
    value,
    onChange,
    error,
}: {
    questionId?: number;
    original: Original;
    value: OtherVersion;
    onChange: (value: OtherVersion) => void;
    error?: string;
}) {
    const [busy, setBusy] = useState(false);
    const [failed, setFailed] = useState('');
    const other = isBangla(original) ? 'English' : 'Bangla';
    const written = original.type === 'cq' || original.type === 'structured';
    const options = written || ['truefalse', 'writing', 'speaking'].includes(original.type) ? [] : original.options;
    const pairs = original.type === 'match' ? original.pairs : [];
    const parts = written ? original.parts : [];
    // Rows always follow the original, whatever was saved before it changed.
    const now: OtherVersion = {
        ...value,
        options: options.map((_, i) => value.options[i] ?? ''),
        pairs: pairs.map((_, i) => value.pairs[i] ?? ''),
        parts: parts.map((_, i) => value.parts[i] ?? { prompt: '', model_answer: '' }),
    };
    const put = (list: string[], i: number, text: string) => list.map((x, j) => (j === i ? text : x));

    const draft = async () => {
        setBusy(true);
        setFailed('');
        try {
            const res = await fetch(`/admin/questions/${questionId}/translation-draft`, {
                method: 'POST',
                headers: { Accept: 'application/json', 'X-XSRF-TOKEN': xsrf() },
                credentials: 'same-origin',
            });
            const json = await res.json().catch(() => ({}));
            if (!res.ok) throw new Error(json?.errors?.translation?.[0] ?? json?.message ?? 'The AI did not answer.');
            onChange(json as OtherVersion);
        } catch (e) {
            setFailed(e instanceof Error ? e.message : 'The AI did not answer.');
        } finally {
            setBusy(false);
        }
    };

    return (
        <fieldset className="space-y-3 rounded-xl border border-line p-4">
            <legend className="px-1 font-semibold">
                {other} version · {other === 'Bangla' ? 'বাংলা ভার্সন' : 'ইংরেজি ভার্সন'}
            </legend>
            <p className="text-xs text-mute">
                {other} version students see this text. Without it they do not get this question in practice and tests.
                Use the textbook&apos;s own words and keep the options in the same order; the right answer stays the
                same. Clear every box to remove this version.
            </p>
            {questionId && (
                <div className="flex flex-wrap items-center gap-2">
                    <button type="button" className="btn-soft py-1.5" disabled={busy} onClick={() => void draft()}>
                        {busy ? 'Writing…' : `Write the ${other} version with AI`}
                    </button>
                    <span className="text-xs text-mute">From the saved question. Check it, then save.</span>
                </div>
            )}
            {failed && <p className="text-sm text-bad">{failed}</p>}
            <textarea
                rows={3}
                className="field"
                aria-label={`Question in the ${other} version`}
                placeholder={original.stem || 'Question'}
                value={now.stem}
                onChange={(e) => onChange({ ...now, stem: e.target.value })}
            />
            {options.map((o, i) => (
                <div key={i} className={pairs.length ? 'grid gap-2 sm:grid-cols-2' : ''}>
                    <input
                        className="field"
                        aria-label={`Option ${i + 1} in the ${other} version`}
                        placeholder={o || `Option ${i + 1}`}
                        value={now.options[i]}
                        onChange={(e) => onChange({ ...now, options: put(now.options, i, e.target.value) })}
                    />
                    {pairs.length > 0 && (
                        <input
                            className="field"
                            aria-label={`Pair ${i + 1} in the ${other} version`}
                            placeholder={pairs[i] || `Pair ${i + 1}`}
                            value={now.pairs[i]}
                            onChange={(e) => onChange({ ...now, pairs: put(now.pairs, i, e.target.value) })}
                        />
                    )}
                </div>
            ))}
            {parts.map((p, i) => (
                <div key={i} className="space-y-2">
                    <input
                        className="field"
                        aria-label={`Part ${i + 1} question in the ${other} version`}
                        placeholder={p.prompt || `Part ${i + 1} question`}
                        value={now.parts[i].prompt}
                        onChange={(e) =>
                            onChange({
                                ...now,
                                parts: now.parts.map((x, j) => (j === i ? { ...x, prompt: e.target.value } : x)),
                            })
                        }
                    />
                    <textarea
                        rows={2}
                        className="field"
                        aria-label={`Part ${i + 1} model answer in the ${other} version`}
                        placeholder={p.model_answer || 'Model answer'}
                        value={now.parts[i].model_answer}
                        onChange={(e) =>
                            onChange({
                                ...now,
                                parts: now.parts.map((x, j) => (j === i ? { ...x, model_answer: e.target.value } : x)),
                            })
                        }
                    />
                </div>
            ))}
            <textarea
                rows={2}
                className="field"
                aria-label={`Explanation in the ${other} version`}
                placeholder={original.explanation || 'Explanation'}
                value={now.explanation}
                onChange={(e) => onChange({ ...now, explanation: e.target.value })}
            />
            {now.stem && (
                <div className="rounded-lg bg-bg p-3 text-sm">
                    <MathText text={now.stem} />
                </div>
            )}
            {error && <p className="text-sm text-bad">{error}</p>}
        </fieldset>
    );
}
