import { Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { AIFailed, AIWaiting } from '@/components/AIHelp';
import AppLayout from '@/layouts/AppLayout';
import type { AITask } from '@/types';
import { say, t } from '@/lib/lang';

interface Answer {
    id: number;
    part: number;
    position: number;
    recorded: boolean;
    transcript: string | null;
    seconds: number;
    question?: { stem: string };
}

interface Test {
    id: number;
    status: string;
    keep: boolean;
    bands: { fluency: number; lexical: number; grammar: number; pronunciation: number; overall: number } | null;
    feedback_en: string | null;
    feedback_bn: string | null;
    answers: Answer[];
}

const partNames: Record<number, string> = {
    1: t('Part 1: interview'),
    2: t('Part 2: long turn'),
    3: t('Part 3: discussion'),
};

/** Recorder records one answer in the browser and sends it as soon as the student stops. */
function Recorder({ test, answer, maxSeconds }: { test: Test; answer: Answer; maxSeconds: number }) {
    const [state, setState] = useState<'idle' | 'recording' | 'sending'>('idle');
    const [seconds, setSeconds] = useState(0);
    const [problem, setProblem] = useState('');
    const recorder = useRef<MediaRecorder | null>(null);

    useEffect(() => {
        if (state !== 'recording') return;
        const t = setInterval(() => setSeconds((s) => s + 1), 1000);
        return () => clearInterval(t);
    }, [state]);
    useEffect(() => {
        if (state === 'recording' && seconds >= maxSeconds) recorder.current?.stop();
    }, [seconds, state, maxSeconds]);

    const start = async () => {
        setProblem('');
        try {
            const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
            const chunks: Blob[] = [];
            const r = new MediaRecorder(stream, { audioBitsPerSecond: 32000 });
            r.ondataavailable = (e) => chunks.push(e.data);
            r.onstop = () => {
                stream.getTracks().forEach((t) => t.stop());
                const blob = new Blob(chunks, { type: r.mimeType || 'audio/webm' });
                setState('sending');
                router.post(
                    `/ielts/speaking/${test.id}/answers/${answer.id}/audio`,
                    { audio: new File([blob], 'answer.webm', { type: blob.type }) },
                    {
                        forceFormData: true,
                        preserveScroll: true,
                        onError: (errors) => setProblem(Object.values(errors)[0] ?? t('Could not send the recording.')),
                        onFinish: () => setState('idle'),
                    },
                );
            };
            recorder.current = r;
            setSeconds(0);
            r.start();
            setState('recording');
        } catch {
            setProblem(t('Allow the microphone to record your answer.'));
        }
    };

    return (
        <div className="mt-3 flex flex-wrap items-center gap-3 text-sm">
            {state === 'recording' ? (
                <button type="button" className="btn-pri" onClick={() => recorder.current?.stop()}>
                    {t('■ Stop ({0}s / {1}s)', seconds, maxSeconds)}
                </button>
            ) : (
                <button type="button" className="btn" disabled={state === 'sending'} onClick={start}>
                    🎙 {answer.recorded ? t('Record again') : t('Record answer')}
                </button>
            )}
            {state === 'sending' && <span className="text-mute">{t('Saving…')}</span>}
            {answer.recorded && state === 'idle' && (
                <audio controls src={`/ielts/speaking/${test.id}/answers/${answer.id}/audio`} className="h-9" />
            )}
            {problem && <span className="text-bad">{problem}</span>}
        </div>
    );
}

export default function SpeakingTest({
    test,
    max_seconds,
    wait,
    problem: failure,
}: {
    test: Test;
    max_seconds: number;
    wait: AITask | null;
    problem: string;
}) {
    const [keep, setKeep] = useState(test.keep);
    const [problem, setProblem] = useState('');
    useEffect(() => {
        if (test.status !== 'pending') return;
        const t = setTimeout(() => router.reload(), 4000);
        return () => clearTimeout(t);
    }, [test.status]);
    const recording = test.status === 'recording';
    const rows = test.bands
        ? [
              ['Fluency and Coherence', test.bands.fluency],
              ['Lexical Resource', test.bands.lexical],
              ['Grammatical Range and Accuracy', test.bands.grammar],
              ['Pronunciation (estimate)', test.bands.pronunciation],
          ]
        : [];

    return (
        <AppLayout title={t('IELTS Speaking test')}>
            <Link href="/ielts/speaking" className="text-sm text-mute hover:text-ink">
                {t('← IELTS Speaking')}
            </Link>
            <h1 className="mt-2 text-2xl font-bold">{t('Speaking test')}</h1>

            {test.status === 'pending' && (
                <AIWaiting title={t('Listening to your answers and scoring them…')} wait={wait} />
            )}
            {test.status === 'failed' && (
                <AIFailed problem={failure} text={t('The AI could not score this test. Please try again in a minute.')}>
                    <Link href="/ielts/speaking" className="btn-soft">
                        {t('Try again')}
                    </Link>
                </AIFailed>
            )}
            {test.bands && (
                <section className="card mt-6 p-5">
                    <p className="text-center">
                        <span className="text-sm text-mute">{t('Estimated overall band')}</span>
                        <span className="block text-5xl font-bold text-pri">{test.bands.overall}</span>
                    </p>
                    <dl className="mt-4 grid gap-2 sm:grid-cols-2">
                        {rows.map(([name, band]) => (
                            <div key={name} className="flex justify-between rounded-lg bg-bg p-3 text-sm">
                                <dt>{name}</dt>
                                <dd className="font-semibold">{band}</dd>
                            </div>
                        ))}
                    </dl>
                    {test.feedback_en && (
                        <p className="mt-4 text-sm whitespace-pre-line">{say(test.feedback_en, test.feedback_bn)}</p>
                    )}
                </section>
            )}

            <ol className="mt-6 grid gap-3">
                {test.answers.map((a, i) => (
                    <li key={a.id} className="card p-4">
                        {(i === 0 || test.answers[i - 1].part !== a.part) && (
                            <p className="mb-2 text-xs font-semibold text-pri">{partNames[a.part]}</p>
                        )}
                        <p className="whitespace-pre-line">{a.question?.stem}</p>
                        {recording && <Recorder test={test} answer={a} maxSeconds={max_seconds} />}
                        {!recording && a.recorded && (
                            <audio
                                controls
                                src={`/ielts/speaking/${test.id}/answers/${a.id}/audio`}
                                className="mt-2 h-9"
                            />
                        )}
                        {a.transcript !== null && (
                            <p className="mt-2 rounded-lg bg-bg p-3 text-sm">
                                <span className="text-xs text-mute">
                                    {t('What the AI heard ({0}s)', Math.round(a.seconds))}
                                </span>
                                <br />
                                {a.transcript || '—'}
                            </p>
                        )}
                    </li>
                ))}
            </ol>

            <div className="card mt-6 grid gap-3 p-4 text-sm">
                <label className="flex items-center gap-2">
                    <input
                        type="checkbox"
                        checked={keep}
                        onChange={(e) => {
                            setKeep(e.target.checked);
                            if (!recording)
                                router.put(
                                    `/ielts/speaking/${test.id}/keep`,
                                    { keep: e.target.checked },
                                    { preserveScroll: true },
                                );
                        }}
                    />
                    {t('Keep my recordings after scoring')}
                </label>
                {recording && (
                    <div>
                        <button
                            type="button"
                            className="btn-pri"
                            onClick={() =>
                                router.post(
                                    `/ielts/speaking/${test.id}/submission`,
                                    { keep },
                                    { onError: (errors) => setProblem(Object.values(errors)[0] ?? '') },
                                )
                            }
                        >
                            {t('Score my answers')}
                        </button>
                        {problem && <p className="mt-2 text-bad">{problem}</p>}
                    </div>
                )}
            </div>
        </AppLayout>
    );
}
