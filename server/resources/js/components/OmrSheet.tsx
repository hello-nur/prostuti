import MathText from '@/components/MathText';
import { Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { SharedProps } from '@/types';
import Icon from '@/components/Icon';

export interface SampleQuestion {
    id: number;
    subject: { en: string; bn: string };
    stem: string;
    options: string[];
    correct: number;
    explanation: string;
}

const letters = ['ক', 'খ', 'গ', 'ঘ', 'ঙ'];
const bn = (n: number) => String(n).replace(/\d/g, (d) => '০১২৩৪৫৬৭৮৯'[Number(d)]);

/**
 * A real question on an OMR answer sheet. Choosing an option fills its bubble like a pencil mark,
 * then the sheet shows the right answer and its explanation, as the app does after every answer.
 */
export default function OmrSheet({ questions, className = '' }: { questions: SampleQuestion[]; className?: string }) {
    const signedIn = !!usePage<SharedProps>().props.auth.user;
    const [index, setIndex] = useState(0);
    const [picked, setPicked] = useState<number | null>(null);
    const [revealed, setRevealed] = useState(false);
    const [score, setScore] = useState<boolean[]>([]);

    useEffect(() => {
        if (picked === null) return;
        const timer = setTimeout(() => setRevealed(true), 420);
        return () => clearTimeout(timer);
    }, [picked]);

    const q = questions[index];
    if (!q) return null;

    const done = revealed && index === questions.length - 1;
    const right = score.filter(Boolean).length;

    const choose = (i: number) => {
        if (picked !== null) return;
        setPicked(i);
        setScore((s) => [...s, i === q.correct]);
    };
    const next = () => {
        setIndex((i) => i + 1);
        setPicked(null);
        setRevealed(false);
    };

    return (
        <section
            aria-label="Try a real Prostuti question"
            className={`relative rounded-[22px] bg-paper py-5 pr-5 pl-10 text-paper-ink shadow-[0_30px_60px_-24px_rgb(0_0_0/.6),0_2px_6px_rgb(0_0_0/.12)] sm:pr-6 sm:pl-11 ${className}`}
        >
            <span aria-hidden="true" className="timing-marks absolute top-6 bottom-6 left-3.5 w-2.5" />

            <header className="flex items-center justify-between gap-3 border-b-2 border-omr-ink/70 pb-2.5 text-[12px] font-semibold text-omr-ink">
                <span className="shrink-0 tracking-wide whitespace-nowrap uppercase">
                    প্রশ্ন {bn(index + 1)}/{bn(questions.length)} · Try one
                </span>
                <span className="min-w-0 truncate text-right normal-case" title={q.subject.en}>
                    {q.subject.bn}
                </span>
            </header>

            <div key={q.id} className="animate-rise">
                <p className="mt-4 text-[17px] leading-snug font-semibold sm:text-lg">
                    <MathText text={q.stem} />
                </p>

                <div role="group" aria-label="Answers" className="mt-4 space-y-2">
                    {q.options.map((option, i) => {
                        const chosen = picked === i;
                        const isRight = revealed && i === q.correct;
                        const isWrong = revealed && chosen && i !== q.correct;

                        return (
                            <button
                                key={i}
                                type="button"
                                onClick={() => choose(i)}
                                disabled={picked !== null}
                                aria-pressed={chosen}
                                className={`flex w-full items-center gap-3 rounded-xl px-2 py-1.5 text-left text-[15px] transition-colors duration-300 enabled:hover:bg-[#f9e9e2] focus-visible:outline-2 focus-visible:outline-omr-ink ${
                                    isRight ? 'bg-[#e1f1e8]' : isWrong ? 'bg-[#fbe4dc]' : ''
                                }`}
                            >
                                <span
                                    className={`relative grid size-9 shrink-0 place-items-center overflow-hidden rounded-full border-2 text-sm font-semibold transition-colors duration-300 ${
                                        isRight
                                            ? 'border-[#0b5d45] text-[#0b5d45]'
                                            : chosen
                                              ? 'border-graphite text-paper'
                                              : 'border-omr-ink text-omr-ink'
                                    }`}
                                >
                                    {chosen && <span className="absolute inset-0 bg-graphite animate-pencil" />}
                                    {isRight && !chosen && <span className="absolute inset-0 bg-[#cfe8db]" />}
                                    <span className="relative">{letters[i]}</span>
                                </span>
                                <span className="min-w-0 flex-1">{option}</span>
                                {isRight && <Icon name="check" className="size-5 text-[#0b5d45]" />}
                                {isWrong && <Icon name="close" className="size-5 text-omr-ink" />}
                            </button>
                        );
                    })}
                </div>

                <div
                    className={`grid transition-[grid-template-rows,opacity] duration-500 ease-out ${
                        revealed ? 'grid-rows-[1fr] opacity-100' : 'grid-rows-[0fr] opacity-0'
                    }`}
                >
                    <div className="overflow-hidden">
                        <div className="mt-4 rounded-xl border border-dashed border-paper-ink/25 p-3.5">
                            <p aria-live="polite" className="text-sm font-semibold">
                                {picked === q.correct ? (
                                    <span className="text-[#0b5d45]">ঠিক উত্তর! Correct.</span>
                                ) : (
                                    <span className="text-omr-ink">
                                        সঠিক উত্তর {letters[q.correct]}. The right answer is {letters[q.correct]}.
                                    </span>
                                )}
                            </p>
                            <p className="mt-1.5 text-sm leading-relaxed text-paper-mute">
                                <span className="font-semibold text-paper-ink">ব্যাখ্যা · </span>
                                <MathText text={q.explanation} />
                            </p>
                        </div>
                    </div>
                </div>
            </div>

            <footer className="mt-4 flex min-h-11 items-center justify-between gap-3">
                <span className="flex gap-1.5" aria-label={`${right} right out of ${score.length} answered`}>
                    {questions.map((item, i) => (
                        <span
                            key={item.id}
                            className={`size-2.5 rounded-full border-[1.5px] ${
                                score[i] === undefined
                                    ? 'border-omr-ink/50'
                                    : score[i]
                                      ? 'border-[#0b5d45] bg-[#0b5d45]'
                                      : 'border-graphite bg-graphite'
                            }`}
                        />
                    ))}
                </span>
                {revealed && !done && (
                    <button
                        type="button"
                        onClick={next}
                        className="btn animate-rise bg-paper-ink px-4 py-2 text-paper hover:bg-graphite"
                    >
                        Next question
                        <Icon name="arrow" className="size-4" />
                    </button>
                )}
                {done && (
                    <Link href={signedIn ? '/dashboard' : '/register'} className="btn-omr animate-rise px-4 py-2">
                        {right}/{questions.length} right · Keep going free
                    </Link>
                )}
                {!revealed && <span className="text-xs text-paper-mute">Tap an answer · উত্তর বেছে নাও</span>}
            </footer>
        </section>
    );
}
