import { useState } from 'react';
import type { QuestionKind } from '@/types/admin';

export interface TypeData {
    type: QuestionKind;
    options: string[];
    correct: number;
    images: string[];
    image_urls: string[];
    pairs: string[];
    audio: string;
    audio_url: string;
}

const letters = ['A', 'B', 'C', 'D', 'E', 'F', 'G', 'H'];

function xsrf(): string {
    const m = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/);
    return m ? decodeURIComponent(m[1]) : '';
}

// upload sends a picture or sound clip to the server, which shrinks pictures, and returns where it is kept.
async function upload(kind: 'picture' | 'audio', file: File): Promise<{ path: string; url: string }> {
    const body = new FormData();
    body.append('kind', kind);
    body.append('file', file);
    const res = await fetch('/admin/question-media', {
        method: 'POST',
        body,
        headers: { 'X-XSRF-TOKEN': xsrf(), Accept: 'application/json' },
        credentials: 'same-origin',
    });
    const json = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(json?.errors?.file?.[0] ?? json?.message ?? 'Upload failed.');
    return json;
}

// blank gives each type the rows it starts with.
export function blankFor(type: QuestionKind): Pick<TypeData, 'options' | 'pairs' | 'images' | 'image_urls'> {
    switch (type) {
        case 'picture':
            return { options: ['', '', '', ''], pairs: [], images: ['', '', '', ''], image_urls: ['', '', '', ''] };
        case 'match':
            return { options: ['', '', ''], pairs: ['', '', ''], images: [], image_urls: [] };
        case 'order':
            return { options: ['', '', ''], pairs: [], images: [], image_urls: [] };
        case 'fill':
            return { options: [''], pairs: [], images: [], image_urls: [] };
        case 'truefalse':
            return { options: ['True', 'False'], pairs: [], images: [], image_urls: [] };
        default:
            return { options: ['', '', '', ''], pairs: [], images: [], image_urls: [] };
    }
}

/** QuestionTypeFields edits the answer part of picture, match, fill, true/false, order and listening questions. */
export default function QuestionTypeFields({
    data,
    set,
    error,
}: {
    data: TypeData;
    set: (change: Partial<TypeData>) => void;
    error?: string;
}) {
    const [busy, setBusy] = useState('');
    const [problem, setProblem] = useState('');
    const at = <T,>(list: T[], i: number, v: T) => list.map((x, j) => (j === i ? v : x));
    const add = () =>
        set({ options: [...data.options, ''], pairs: data.type === 'match' ? [...data.pairs, ''] : data.pairs });
    const remove = (i: number) =>
        set({
            options: data.options.filter((_, j) => j !== i),
            pairs: data.pairs.filter((_, j) => j !== i),
            images: data.images.filter((_, j) => j !== i),
            image_urls: data.image_urls.filter((_, j) => j !== i),
            correct: data.correct === i ? 0 : data.correct > i ? data.correct - 1 : data.correct,
        });
    const send = async (kind: 'picture' | 'audio', file: File | undefined, i = 0) => {
        if (!file) return;
        setBusy(kind + i);
        setProblem('');
        try {
            const got = await upload(kind, file);
            if (kind === 'audio') set({ audio: got.path, audio_url: got.url });
            else set({ images: at(data.images, i, got.path), image_urls: at(data.image_urls, i, got.url) });
        } catch (e) {
            setProblem((e as Error).message);
        } finally {
            setBusy('');
        }
    };
    const limits: Record<string, [number, number]> = { match: [3, 6], order: [3, 8], fill: [1, 6], picture: [2, 4] };
    const [least, most] = limits[data.type] ?? [4, 4];
    const rowsEditable = data.type in limits;
    const note = {
        picture: 'Upload a picture for each option and tick the right one. Pictures are shrunk to 800 px.',
        match: 'Write each pair. Students see the right-hand list shuffled and match each item.',
        order: 'Write the steps in the right order. Students see them shuffled.',
        fill: 'Write the blank in the question as ____. List every answer to accept; case, spaces and Bangla digits do not matter.',
        truefalse: 'Tick whether the statement is true or false.',
        listening:
            'Upload the sound clip (MP3, M4A or OGG, up to 3 MB), then write four options and tick the right one.',
        mcq: '',
        cq: '',
        structured: '',
        writing: '',
        speaking: '',
    }[data.type];

    return (
        <fieldset className="space-y-3">
            <legend className="label">Answer</legend>
            <p className="text-xs text-mute">{note}</p>

            {data.type === 'listening' && (
                <div className="flex flex-wrap items-center gap-3">
                    <label className="btn-soft cursor-pointer px-3 py-1.5 text-sm">
                        {busy === 'audio0' ? 'Uploading…' : data.audio ? 'Change sound clip' : 'Upload sound clip'}
                        <input
                            type="file"
                            accept="audio/mpeg,audio/mp4,audio/x-m4a,audio/aac,audio/ogg,.mp3,.m4a,.ogg"
                            className="sr-only"
                            onChange={(e) => send('audio', e.target.files?.[0])}
                        />
                    </label>
                    {data.audio_url && <audio controls src={data.audio_url} className="h-9" />}
                </div>
            )}

            {data.type === 'truefalse' ? (
                <div className="flex gap-3">
                    {['True · সত্য', 'False · মিথ্যা'].map((label, i) => (
                        <label key={label} className="flex items-center gap-2 text-sm">
                            <input
                                type="radio"
                                name="correct"
                                checked={data.correct === i}
                                onChange={() => set({ correct: i })}
                                className="size-4 accent-[var(--color-ok)]"
                            />
                            {label}
                        </label>
                    ))}
                </div>
            ) : (
                <div className="space-y-2">
                    {data.options.map((text, i) => (
                        <div key={i} className="flex flex-wrap items-center gap-2">
                            {(data.type === 'picture' || data.type === 'listening') && (
                                <input
                                    type="radio"
                                    name="correct"
                                    aria-label={`Option ${letters[i]} is correct`}
                                    checked={data.correct === i}
                                    onChange={() => set({ correct: i })}
                                    className="size-4 accent-[var(--color-ok)]"
                                />
                            )}
                            <span className="w-5 text-sm font-semibold text-mute">
                                {data.type === 'order' || data.type === 'fill' ? i + 1 : letters[i]}
                            </span>
                            {data.type === 'picture' && (
                                <label className="btn-soft cursor-pointer px-2 py-1 text-xs">
                                    {data.image_urls[i] ? (
                                        <img
                                            src={data.image_urls[i]}
                                            alt=""
                                            className="h-12 w-16 rounded object-cover"
                                        />
                                    ) : busy === 'picture' + i ? (
                                        'Uploading…'
                                    ) : (
                                        'Add picture'
                                    )}
                                    <input
                                        type="file"
                                        accept="image/jpeg,image/png,image/gif"
                                        className="sr-only"
                                        onChange={(e) => send('picture', e.target.files?.[0], i)}
                                    />
                                </label>
                            )}
                            <input
                                className="field min-w-0 flex-1"
                                aria-label={`Item ${i + 1}`}
                                placeholder={
                                    data.type === 'picture'
                                        ? 'Caption (optional)'
                                        : data.type === 'fill'
                                          ? 'An accepted answer'
                                          : data.type === 'match'
                                            ? 'Left item'
                                            : ''
                                }
                                value={text}
                                onChange={(e) => set({ options: at(data.options, i, e.target.value) })}
                            />
                            {data.type === 'match' && (
                                <>
                                    <span aria-hidden="true">↔</span>
                                    <input
                                        className="field min-w-0 flex-1"
                                        aria-label={`Pair for item ${i + 1}`}
                                        placeholder="Matching item"
                                        value={data.pairs[i] ?? ''}
                                        onChange={(e) => set({ pairs: at(data.pairs, i, e.target.value) })}
                                    />
                                </>
                            )}
                            {rowsEditable && data.options.length > least && (
                                <button
                                    type="button"
                                    className="text-xs text-bad"
                                    aria-label={`Remove item ${i + 1}`}
                                    onClick={() => remove(i)}
                                >
                                    ✕
                                </button>
                            )}
                        </div>
                    ))}
                    {rowsEditable && data.options.length < most && (
                        <button
                            type="button"
                            className="text-sm text-pri"
                            onClick={() =>
                                data.type === 'picture'
                                    ? set({
                                          options: [...data.options, ''],
                                          images: [...data.images, ''],
                                          image_urls: [...data.image_urls, ''],
                                      })
                                    : add()
                            }
                        >
                            + Add
                        </button>
                    )}
                </div>
            )}
            {(problem || error) && <p className="text-sm text-bad">{problem || error}</p>}
        </fieldset>
    );
}
