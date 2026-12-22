import { useState } from 'react';
import MathText from '@/components/MathText';
import { t } from '@/lib/lang';

export interface TypedOption {
    id: number;
    text: string;
    image?: string | null;
    is_correct?: boolean;
    match?: string | null;
}

export interface TypedResponse {
    order?: number[];
    pairs?: string[];
    text?: string;
}

export interface TypedQuestion {
    id: number;
    type: string;
    options: TypedOption[];
    pairs?: string[] | null;
    response?: TypedResponse | null;
}

/** AnswerByType answers match, order and fill questions, and shows the student's answer beside the right one after. */
export default function AnswerByType({
    q,
    revealed,
    locked,
    onAnswer,
}: {
    q: TypedQuestion;
    revealed: boolean;
    locked: boolean;
    onAnswer: (response: TypedResponse) => void;
}) {
    if (q.type === 'fill') return <Fill q={q} revealed={revealed} locked={locked} onAnswer={onAnswer} />;
    if (q.type === 'order') return <Order q={q} revealed={revealed} locked={locked} onAnswer={onAnswer} />;
    if (q.type === 'match') return <Match q={q} revealed={revealed} locked={locked} onAnswer={onAnswer} />;
    return null;
}

type Props = { q: TypedQuestion; revealed: boolean; locked: boolean; onAnswer: (r: TypedResponse) => void };

function Fill({ q, revealed, locked, onAnswer }: Props) {
    const [text, setText] = useState(q.response?.text ?? '');
    return (
        <div className="mt-4 space-y-2">
            <form
                className="flex gap-2"
                onSubmit={(e) => {
                    e.preventDefault();
                    if (text.trim()) onAnswer({ text });
                }}
            >
                <input
                    className="field flex-1"
                    aria-label={t('Your answer')}
                    placeholder={t('Type the missing word')}
                    value={text}
                    disabled={locked}
                    onChange={(e) => setText(e.target.value)}
                />
                {!locked && <button className="btn-pri px-4 py-2">{t('Check')}</button>}
            </form>
            {revealed && (
                <p className="text-sm text-mute">
                    {t('Accepted answers')}:{' '}
                    {q.options.map((o) => (
                        <b key={o.id} className="mr-2 text-ok">
                            {o.text}
                        </b>
                    ))}
                </p>
            )}
        </div>
    );
}

function Order({ q, revealed, locked, onAnswer }: Props) {
    const byId = new Map(q.options.map((o) => [o.id, o]));
    const start = q.response?.order?.filter((id) => byId.has(id)) ?? [];
    const [order, setOrder] = useState<number[]>(
        start.length === q.options.length ? start : q.options.map((o) => o.id),
    );
    const move = (i: number, by: number) => {
        const next = [...order];
        [next[i], next[i + by]] = [next[i + by], next[i]];
        setOrder(next);
    };
    // Once revealed, the options come back in their right order.
    const right = q.options.map((o) => o.id);

    return (
        <div className="mt-4 space-y-2">
            <ol className="space-y-2">
                {order.map((id, i) => {
                    const o = byId.get(id);
                    const tone = revealed
                        ? right[i] === id
                            ? 'border-ok bg-ok-soft'
                            : 'border-bad bg-bad-soft'
                        : 'border-line';
                    return (
                        <li key={id} className={`flex items-center gap-2 rounded-xl border p-3 text-sm ${tone}`}>
                            <span className="font-semibold text-mute">{i + 1}.</span>
                            <span className="flex-1">
                                <MathText text={o?.text ?? ''} />
                            </span>
                            {!locked && (
                                <span className="flex gap-1">
                                    <button
                                        type="button"
                                        className="btn-soft px-2 py-1"
                                        aria-label={t('Move up')}
                                        disabled={i === 0}
                                        onClick={() => move(i, -1)}
                                    >
                                        ↑
                                    </button>
                                    <button
                                        type="button"
                                        className="btn-soft px-2 py-1"
                                        aria-label={t('Move down')}
                                        disabled={i === order.length - 1}
                                        onClick={() => move(i, 1)}
                                    >
                                        ↓
                                    </button>
                                </span>
                            )}
                        </li>
                    );
                })}
            </ol>
            {!locked && (
                <button className="btn-pri px-4 py-2" onClick={() => onAnswer({ order })}>
                    {t('Check order')}
                </button>
            )}
            {revealed && (
                <p className="text-sm text-mute">
                    {t('Right order: {0}', q.options.map((o, i) => `${i + 1}. ${o.text}`).join('  '))}
                </p>
            )}
        </div>
    );
}

function Match({ q, revealed, locked, onAnswer }: Props) {
    const choices = q.pairs ?? q.options.map((o) => o.match ?? '');
    const [pairs, setPairs] = useState<string[]>(q.response?.pairs ?? q.options.map(() => ''));
    const complete = pairs.every((p) => p !== '');

    return (
        <div className="mt-4 space-y-2">
            {q.options.map((o, i) => {
                const right = revealed && o.match != null && pairs[i] === o.match;
                return (
                    <div
                        key={o.id}
                        className={`grid items-center gap-2 rounded-xl border p-3 text-sm sm:grid-cols-2 ${
                            revealed ? (right ? 'border-ok bg-ok-soft' : 'border-bad bg-bad-soft') : 'border-line'
                        }`}
                    >
                        <span>
                            <MathText text={o.text} />
                        </span>
                        <span>
                            <select
                                className="field"
                                aria-label={t('Match for {0}', o.text)}
                                value={pairs[i]}
                                disabled={locked}
                                onChange={(e) => setPairs(pairs.map((p, j) => (j === i ? e.target.value : p)))}
                            >
                                <option value="">{t('Choose…')}</option>
                                {choices.map((c) => (
                                    <option key={c} value={c}>
                                        {c}
                                    </option>
                                ))}
                            </select>
                            {revealed && !right && <span className="mt-1 block text-xs text-ok">→ {o.match}</span>}
                        </span>
                    </div>
                );
            })}
            {!locked && (
                <button className="btn-pri px-4 py-2" disabled={!complete} onClick={() => onAnswer({ pairs })}>
                    {t('Check matches')}
                </button>
            )}
        </div>
    );
}
