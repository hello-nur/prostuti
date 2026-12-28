import { named, namedBn } from '@/lib/brand';
import type { ReactNode } from 'react';
import MathText from '@/components/MathText';

export interface PaperQuestion {
    id: ID;
    type: 'mcq' | 'cq';
    stem: string;
    image: string | null;
    options: { text: string; image: string | null; is_correct: boolean }[];
    parts: { prompt: string; answer: string | null; marks: number }[];
    taken_down: boolean;
}

export interface Paper {
    id: ID;
    school: string;
    title: string;
    minutes: number;
    /** The language the paper is printed in, which may not be the language of the page. */
    version: 'bn' | 'en';
    level?: { name_en: string; name_bn: string } | null;
    subject?: { name_en: string; name_bn: string } | null;
}

export const paperSets = ['A', 'B', 'C', 'D'] as const;
export type PaperSetName = (typeof paperSets)[number];

/** A small random generator that gives the same numbers for the same seed, so a set prints the same every time. */
function random(seed: number) {
    let a = seed;
    return () => {
        a = (a + 0x6d2b79f5) | 0;
        let n = Math.imul(a ^ (a >>> 15), 1 | a);
        n = (n + Math.imul(n ^ (n >>> 7), 61 | n)) ^ n;
        return ((n ^ (n >>> 14)) >>> 0) / 4294967296;
    };
}

/**
 * The questions in the order of one set. Set A keeps the teacher's own order. Only the multiple choice questions move,
 * and their options stay, because some options name others, such as "A and B".
 */
export function inSet(questions: PaperQuestion[], mix: number, set: PaperSetName): PaperQuestion[] {
    if (set === 'A') return questions;
    const next = random(mix * 31 + paperSets.indexOf(set));
    const mcqs = questions.filter((q) => q.type === 'mcq');
    for (let i = mcqs.length - 1; i > 0; i--) {
        const j = Math.floor(next() * (i + 1));
        [mcqs[i], mcqs[j]] = [mcqs[j], mcqs[i]];
    }
    return [...mcqs, ...questions.filter((q) => q.type !== 'mcq')];
}

const words = {
    en: {
        class: 'Class',
        subject: 'Subject',
        chapter: 'Chapter',
        time: 'Time',
        minutes: 'minutes',
        marks: 'Full marks',
        mcq: 'Multiple choice questions',
        mcqNote: 'Choose the right answer. Each question carries 1 mark.',
        cq: 'Creative questions',
        cqNote: 'Read each passage and answer the questions below it.',
        sheet: 'Answer sheet',
        sheetNote:
            'Fill the circle of the right answer completely with a black pen. Fill only one circle for each question.',
        answers: 'Answers',
        name: 'Name',
        roll: 'Roll',
        section: 'Section',
        date: 'Date',
        got: 'Marks',
        noAnswer: 'No model answer is ready for this one.',
        set: 'Set',
        madeWith: named('Made with Prostuti · prostuti.tech'),
        letters: ['A', 'B', 'C', 'D', 'E', 'F'],
        parts: ['a', 'b', 'c', 'd'],
        stop: '.',
    },
    bn: {
        class: 'শ্রেণি',
        subject: 'বিষয়',
        chapter: 'অধ্যায়',
        time: 'সময়',
        minutes: 'মিনিট',
        marks: 'পূর্ণমান',
        mcq: 'বহুনির্বাচনি প্রশ্ন',
        mcqNote: 'সঠিক উত্তরটি বেছে নাও। প্রতিটি প্রশ্নের মান ১।',
        cq: 'সৃজনশীল প্রশ্ন',
        cqNote: 'উদ্দীপকগুলো পড়ো এবং নিচের প্রশ্নগুলোর উত্তর দাও।',
        sheet: 'উত্তরপত্র',
        sheetNote: 'কালো কলম দিয়ে সঠিক উত্তরের বৃত্তটি পুরো ভরাট করো। প্রতিটি প্রশ্নে একটি বৃত্তই ভরাট করবে।',
        answers: 'উত্তরমালা',
        name: 'নাম',
        roll: 'রোল',
        section: 'শাখা',
        date: 'তারিখ',
        got: 'প্রাপ্ত নম্বর',
        noAnswer: 'এটির নমুনা উত্তর নেই।',
        set: 'সেট',
        madeWith: namedBn('প্রস্তুতি দিয়ে তৈরি · prostuti.tech'),
        letters: ['ক', 'খ', 'গ', 'ঘ', 'ঙ', 'চ'],
        parts: ['ক', 'খ', 'গ', 'ঘ'],
        stop: '।',
    },
};

type Words = (typeof words)['bn'];

/** Printed papers in Bangla use Bangla digits. */
const digits = (version: Paper['version'], n: number) =>
    version === 'bn' ? String(n).replace(/\d/g, (d) => '০১২৩৪৫৬৭৮৯'[Number(d)]) : String(n);

export const marksOf = (q: PaperQuestion) => (q.type === 'mcq' ? 1 : q.parts.reduce((sum, p) => sum + p.marks, 0));

/**
 * White A4 paper, on the screen and from the printer. The table's empty head and foot repeat on every printed page, and
 * are its top and bottom edge.
 */
function A4({ paper, clean, children }: { paper: Paper; clean: boolean; children: ReactNode }) {
    return (
        <div className="paper-page rounded-xl border border-line bg-white text-black shadow-sm print:rounded-none print:border-0 print:shadow-none">
            <table className="w-full table-fixed">
                <thead aria-hidden="true">
                    <tr>
                        <td className="h-5 sm:h-10 print:h-[12mm]" />
                    </tr>
                </thead>
                <tbody>
                    <tr>
                        <td className="px-4 text-[15px] leading-normal sm:px-10 print:px-[13mm] print:text-[11pt] print:leading-snug">
                            {children}
                            {!clean && (
                                <p className="mt-6 border-t border-black/20 pt-2 text-center text-[0.75em] text-black/70">
                                    {words[paper.version].madeWith}
                                </p>
                            )}
                        </td>
                    </tr>
                </tbody>
                <tfoot aria-hidden="true">
                    <tr>
                        <td className="h-5 sm:h-10 print:h-[12mm]" />
                    </tr>
                </tfoot>
            </table>
        </div>
    );
}

function Head({
    paper,
    chapters,
    set,
    total,
    name,
}: {
    paper: Paper;
    chapters: string[];
    set?: PaperSetName;
    total?: number;
    name?: string;
}) {
    const w = words[paper.version];
    const of = (x: Paper['level']) => (x ? (paper.version === 'bn' ? x.name_bn || x.name_en : x.name_en) : '');
    const line = [
        [w.class, of(paper.level)],
        [w.subject, of(paper.subject)],
    ].filter(([, value]) => value);

    return (
        <header className="mb-4 border-b-2 border-black pb-3 text-center">
            <p className="text-xl font-bold print:text-[16pt]">{paper.school}</p>
            <p className="font-semibold">{paper.title}</p>
            <p className="flex flex-wrap justify-center gap-x-6">
                {line.map(([label, value]) => (
                    <span key={label}>
                        {label}: {value}
                    </span>
                ))}
            </p>
            {chapters.length > 0 && chapters.length <= 4 && (
                <p className="text-[0.9em]">
                    {w.chapter}: {chapters.join(', ')}
                </p>
            )}
            {(name || set) && (
                <p className="mt-1 flex justify-center gap-2 font-bold">
                    {name && <span className="rounded border border-black px-3">{name}</span>}
                    {set && (
                        <span className="rounded border border-black px-3">
                            {w.set}: {w.letters[paperSets.indexOf(set)]}
                        </span>
                    )}
                </p>
            )}
            {total !== undefined && (
                <p className="mt-1 flex justify-between font-semibold">
                    <span>
                        {w.time}: {digits(paper.version, paper.minutes)} {w.minutes}
                    </span>
                    <span>
                        {w.marks}: {digits(paper.version, total)}
                    </span>
                </p>
            )}
        </header>
    );
}

function Part({ title, note }: { title: string; note: string }) {
    return (
        <div className="mb-3 break-after-avoid text-center">
            <h2 className="font-bold">{title}</h2>
            <p className="text-[0.9em]">{note}</p>
        </div>
    );
}

const Picture = ({ src }: { src: string }) => (
    <img src={src} alt="" className="my-1.5 max-h-52 max-w-full object-contain print:max-h-[45mm]" />
);

function Mcq({ q, n, paper }: { q: PaperQuestion; n: number; paper: Paper }) {
    const w = words[paper.version];
    // Four short answers fit two by two; formulas are written longer than they print.
    const short = q.options.every((o) => o.text.replace(/\\[a-z]+|[{}$^_\\]/gi, '').length <= 18);

    return (
        <div className="flex gap-1.5">
            <span className="shrink-0 font-semibold">
                {digits(paper.version, n)}
                {w.stop}
            </span>
            <div className="min-w-0 flex-1">
                <MathText text={q.stem} />
                {q.image && <Picture src={q.image} />}
                <ol className={`mt-0.5 grid gap-x-3 ${short ? 'grid-cols-2' : ''}`}>
                    {q.options.map((o, i) => (
                        <li key={i} className="flex gap-1.5">
                            <span className="shrink-0">({w.letters[i]})</span>
                            <span className="min-w-0">
                                <MathText text={o.text} />
                                {o.image && <Picture src={o.image} />}
                            </span>
                        </li>
                    ))}
                </ol>
            </div>
        </div>
    );
}

function Creative({ q, n, paper }: { q: PaperQuestion; n: number; paper: Paper }) {
    const w = words[paper.version];

    return (
        <div className="flex gap-1.5">
            <span className="shrink-0 font-semibold">
                {digits(paper.version, n)}
                {w.stop}
            </span>
            <div className="min-w-0 flex-1">
                <MathText text={q.stem} />
                {q.image && <Picture src={q.image} />}
                <ol className="mt-1">
                    {q.parts.map((p, i) => (
                        <li key={i} className="flex gap-1.5">
                            <span className="shrink-0">{w.parts[i]}.</span>
                            <span className="min-w-0 flex-1">
                                <MathText text={p.prompt} />
                            </span>
                            <span className="shrink-0 font-semibold">{digits(paper.version, p.marks)}</span>
                        </li>
                    ))}
                </ol>
            </div>
        </div>
    );
}

interface Props {
    paper: Paper;
    chapters: string[];
    /** The questions in the order of the set. */
    questions: PaperQuestion[];
    /** The set to name at the top, when the paper is printed as sets. */
    set?: PaperSetName;
    /** Leaves out the line that names Prostuti. */
    clean: boolean;
}

const split = (questions: PaperQuestion[]) => ({
    mcqs: questions.filter((q) => q.type === 'mcq'),
    written: questions.filter((q) => q.type === 'cq'),
});

/** The question paper students get. tools draws the teacher's buttons under a question; they are never printed. */
export function PaperSheet({
    paper,
    chapters,
    questions,
    set,
    clean,
    tools,
}: Props & { tools: (q: PaperQuestion, n: number) => ReactNode }) {
    const w = words[paper.version];
    const { mcqs, written } = split(questions);

    return (
        <A4 paper={paper} clean={clean}>
            <Head
                paper={paper}
                chapters={chapters}
                set={set}
                total={questions.reduce((sum, q) => sum + marksOf(q), 0)}
            />
            {mcqs.length > 0 && (
                <section>
                    <Part title={w.mcq} note={w.mcqNote} />
                    <ol className="gap-8 md:columns-2 print:columns-2 print:gap-[8mm]">
                        {mcqs.map((q, i) => (
                            <li key={q.id} className="mb-3 break-inside-avoid print:mb-[2.5mm]">
                                <Mcq q={q} n={i + 1} paper={paper} />
                                {tools(q, i + 1)}
                            </li>
                        ))}
                    </ol>
                </section>
            )}
            {written.length > 0 && (
                <section className={mcqs.length ? 'mt-6' : ''}>
                    <Part title={w.cq} note={w.cqNote} />
                    <ol>
                        {written.map((q, i) => (
                            <li key={q.id} className="mb-4 break-inside-avoid">
                                <Creative q={q} n={i + 1} paper={paper} />
                                {tools(q, i + 1)}
                            </li>
                        ))}
                    </ol>
                </section>
            )}
        </A4>
    );
}

/** Rows of circles, one row for each question, down the columns. filled shows the right answers. */
function Circles({ paper, mcqs, filled }: { paper: Paper; mcqs: PaperQuestion[]; filled: boolean }) {
    const w: Words = words[paper.version];
    const columns = mcqs.length <= 25 ? 2 : mcqs.length <= 75 ? 3 : 4;
    const rows = Math.ceil(mcqs.length / columns);

    return (
        <ol
            className={`grid grid-flow-col gap-x-2 rounded border-2 border-black p-2 sm:gap-x-6 sm:p-4 print:gap-x-[6mm] print:p-[4mm] ${columns === 4 ? 'max-sm:text-[10px]' : 'max-sm:text-xs'}`}
            style={{
                gridTemplateRows: `repeat(${rows}, auto)`,
                gridTemplateColumns: `repeat(${columns}, minmax(0, 1fr))`,
            }}
        >
            {mcqs.map((q, i) => (
                <li key={q.id} className="flex items-center gap-1 py-1 sm:gap-2 print:gap-[1.6mm] print:py-[0.85mm]">
                    <span className="w-6 shrink-0 text-right font-semibold sm:w-8 print:w-[7mm]">
                        {digits(paper.version, i + 1)}
                        {w.stop}
                    </span>
                    {q.options.map((o, k) => (
                        <span
                            key={k}
                            className={`grid aspect-square w-full max-w-7 place-items-center rounded-full border border-black text-[0.75em] leading-none print:max-w-[5.6mm] print:text-[8pt] ${
                                filled && o.is_correct ? 'bg-black text-white [print-color-adjust:exact]' : ''
                            }`}
                        >
                            {w.letters[k]}
                        </span>
                    ))}
                </li>
            ))}
        </ol>
    );
}

/** The sheet a student fills with a pen: one circle for each multiple choice question. */
export function AnswerSheet({ paper, chapters, questions, set, clean }: Props) {
    const w = words[paper.version];
    const blank = (label: string, wide = false) => (
        <p className={`flex items-end gap-2 ${wide ? 'col-span-2' : ''}`}>
            <span className="shrink-0">{label}:</span>
            <span className="h-7 flex-1 border-b border-dotted border-black" />
        </p>
    );

    return (
        <A4 paper={paper} clean={clean}>
            <Head paper={paper} chapters={chapters} set={set} name={w.sheet} />
            <div className="mb-4 grid grid-cols-2 gap-x-6 gap-y-1">
                {blank(w.name, true)}
                {blank(w.roll)}
                {blank(w.section)}
                {blank(w.date)}
                {blank(w.got)}
            </div>
            <p className="mb-3 text-[0.9em]">{w.sheetNote}</p>
            <Circles paper={paper} mcqs={split(questions).mcqs} filled={false} />
        </A4>
    );
}

/** The answers, for the teacher: the filled circles to hold beside a student's sheet, then the creative answers. */
export function PaperAnswers({ paper, chapters, questions, set, clean }: Props) {
    const w = words[paper.version];
    const { mcqs, written } = split(questions);

    return (
        <A4 paper={paper} clean={clean}>
            <Head paper={paper} chapters={chapters} set={set} name={w.answers} />
            {mcqs.length > 0 && (
                <section>
                    <h2 className="mb-2 font-bold">{w.mcq}</h2>
                    <Circles paper={paper} mcqs={mcqs} filled />
                </section>
            )}
            {written.length > 0 && (
                <section className={mcqs.length ? 'mt-6' : ''}>
                    <h2 className="mb-2 font-bold">{w.cq}</h2>
                    <ol>
                        {written.map((q, i) => (
                            <li key={q.id} className="mb-4 flex gap-1.5">
                                <span className="shrink-0 font-semibold">
                                    {digits(paper.version, i + 1)}
                                    {w.stop}
                                </span>
                                <ol className="min-w-0 flex-1">
                                    {q.parts.map((p, k) => (
                                        <li key={k} className="mb-1.5 flex gap-1.5">
                                            <span className="shrink-0 font-semibold">{w.parts[k]}.</span>
                                            <span className="min-w-0">
                                                {p.answer ? <MathText text={p.answer} /> : w.noAnswer}
                                            </span>
                                        </li>
                                    ))}
                                </ol>
                            </li>
                        ))}
                    </ol>
                </section>
            )}
        </A4>
    );
}
