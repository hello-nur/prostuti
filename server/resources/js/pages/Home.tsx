import { Link, usePage } from '@inertiajs/react';
import { type ReactNode, useCallback, useMemo, useState } from 'react';
import AccountTiles from '@/components/home/AccountTiles';
import ClassPicker, { type HomeClass, type Name } from '@/components/home/ClassPicker';
import Stage, { subjectName } from '@/components/home/Stage';
import TryCard, { type TrialRules, type TrialState, type TryQuestion } from '@/components/home/TryCard';
import Icon from '@/components/Icon';
import { pastExamName } from '@/components/PastExamBadges';
import { SiteFooter, SiteHeader } from '@/components/SiteChrome';
import SubjectArt from '@/components/SubjectArt';
import { dateLocale, language, say, t } from '@/lib/lang';
import type { SharedProps } from '@/types';
import type { Paper } from '@/world/desk';
import type { HallObject } from '@/world/hall';

interface NextExam {
    name: Name;
    on: string;
    days: number;
}

interface Props {
    stats: { subjects: number; chapters: number; questions: number };
    classes: HomeClass[];
    chosen: string;
    questions: TryQuestion[];
    exams: Record<string, NextExam>;
    trial: { rules: TrialRules; state: TrialState };
    learn: boolean;
    battles: boolean;
    /** What an admin wrote about the site, a paragraph each. */
    about: string[];
}

const count = (n: number) => n.toLocaleString('en-IN');
const heading =
    'font-display text-[clamp(2.1rem,5vw,3.5rem)] leading-[1.08] font-extrabold tracking-tight text-balance';

/** Words over a live scene let the finger through to it; what can be pressed does not. */
const over =
    'pointer-events-none relative z-10 mx-auto flex max-w-7xl flex-col px-5 text-white [&_:is(a,button,input)]:pointer-events-auto sm:px-8';
const backdrop = 'absolute inset-0 -z-10';
const lead = 'mt-4 max-w-md text-lg leading-relaxed text-white/85 text-pretty';
/** Dark behind the words, so that they read well on any part of the scene. */
const veil =
    'pointer-events-none absolute inset-0 bg-[linear-gradient(rgb(3_8_8/.82),rgb(3_8_8/.45)_30%,transparent_52%)] lg:bg-[linear-gradient(90deg,rgb(3_8_8/.78),transparent_56%)]';

/** What stands in the museum hall for a class, scanned by the Smithsonian. */
const exhibits: Record<HallObject, { name: () => string; about: () => string }> = {
    triceratops: {
        name: () => say('Triceratops', 'ট্রাইসেরাটপস'),
        about: () => t('A dinosaur that lived about 66 million years ago.'),
    },
    bell: {
        name: () => say('Bell X-1', 'বেল এক্স-১'),
        about: () => t('The first plane to fly faster than sound, in 1947.'),
    },
    apollo: {
        name: () => say('Apollo 11', 'অ্যাপোলো ১১'),
        about: () => t('In 1969 the first people to walk on the Moon came home in it.'),
    },
    shuttle: {
        name: () => say('Discovery', 'ডিসকভারি'),
        about: () => t('A space shuttle that flew to space 39 times.'),
    },
    coil: {
        name: () => say('Induction coil', 'আবেশ কুণ্ডলী'),
        about: () => t('It turns a low voltage into a very high one.'),
    },
    morse: {
        name: () => say('Telegraph key', 'টেলিগ্রাফ কি'),
        about: () => t('Messages in Morse code were tapped out on it.'),
    },
};

function exhibitFor(slug: string): HallObject {
    const number = Number(slug.match(/^class-(\d+)$/)?.[1]);
    if (number) return number < 6 ? 'triceratops' : 'bell';
    const others: Record<string, HallObject> = {
        ssc: 'apollo',
        hsc: 'shuttle',
        admission: 'coil',
    };

    return others[slug] ?? 'morse';
}

function Countdown({ exam }: { exam?: NextExam }) {
    if (!exam) return null;
    const day = new Date(`${exam.on}T00:00:00`).toLocaleDateString(dateLocale, {
        day: 'numeric',
        month: 'long',
    });

    return (
        <div className="flex items-center gap-5 rounded-[28px] bg-board p-6 text-white sm:p-7">
            <p className="font-display text-[clamp(4.5rem,9vw,7rem)] leading-[.8] font-extrabold text-sun tabular-nums">
                {exam.days}
            </p>
            <div>
                <p className="font-display text-2xl leading-tight font-bold">
                    {exam.days === 0 ? t('Exam today') : t('days to the next exam')}
                </p>
                <p className="mt-1 text-board-mute">
                    {say(exam.name.en, exam.name.bn)}, {day}
                </p>
            </div>
        </div>
    );
}

const tileTones = ['bg-sky-soft', 'bg-shelf', 'bg-ok-soft', 'bg-omr-soft', 'bg-grape-soft', 'bg-warn-soft'];

function YourClass({
    classes,
    current,
    onChoose,
    exam,
    learn,
}: {
    classes: HomeClass[];
    current: HomeClass;
    onChoose: (slug: string) => void;
    exam?: NextExam;
    learn: boolean;
}) {
    const [all, setAll] = useState('');
    const exhibit = exhibitFor(current.slug);
    const subjects = all === current.slug ? current.subjects : current.subjects.slice(0, 6);

    return (
        <section id="classes" className="scroll-mt-0">
            <div className="relative isolate">
                <Stage scene="hall" input={exhibit} className={backdrop} />
                <div className={veil} />
                <div className="pointer-events-none absolute inset-x-0 bottom-0 h-52 bg-linear-to-t from-[rgb(3_8_8/.9)] to-transparent lg:hidden" />
                <div className={`${over} min-h-[max(94svh,46rem)] justify-between pt-14 pb-7 lg:min-h-svh lg:py-20`}>
                    <div className="lg:max-w-[42%]">
                        <h2 className={heading}>{t('Ready for {0}', say(current.name.en, current.name.bn))}</h2>
                        <p className={lead}>
                            {t(
                                '{0} questions in {1} chapters. Open any subject and look inside, no account needed.',
                                count(current.questions),
                                count(current.chapters),
                            )}
                        </p>
                        <ClassPicker
                            classes={classes}
                            chosen={current.slug}
                            onChoose={onChoose}
                            onText="text-black"
                            className="mt-6 max-w-md"
                        />
                    </div>
                    <p key={exhibit} className="animate-rise max-w-xs border-l-2 border-sun pl-4 lg:max-w-sm">
                        <strong className="font-display text-2xl font-bold">{exhibits[exhibit].name()}</strong>
                        <span className="mt-1 block leading-snug text-white/85">{exhibits[exhibit].about()}</span>
                    </p>
                </div>
            </div>

            <div className="mx-auto max-w-7xl px-4 py-10 sm:px-8 lg:py-16">
                <div className="grid gap-4">
                    <Countdown exam={exam} />
                    <ul key={current.slug} className={`grid animate-rise grid-cols-2 gap-3 sm:grid-cols-3 sm:gap-4`}>
                        {subjects.map((s, i) => {
                            const inside = (
                                <>
                                    <SubjectArt
                                        slug={s.slug}
                                        icon={s.icon}
                                        className="h-18 w-24 transition-transform duration-300 group-hover:-translate-y-1 group-hover:rotate-2"
                                    />
                                    <span className="mt-auto">
                                        <span className="block font-display text-lg leading-tight font-bold text-pretty">
                                            {subjectName(s.name)}
                                        </span>
                                        <span className="mt-0.5 block text-sm text-mute">
                                            {t('{0} questions', count(s.questions))}
                                        </span>
                                    </span>
                                </>
                            );
                            const box = `group flex h-full min-h-44 flex-col gap-4 rounded-3xl p-4 sm:p-5 ${tileTones[i % tileTones.length]}`;

                            return (
                                <li key={s.slug}>
                                    {learn ? (
                                        <a
                                            href={s.href}
                                            className={`${box} focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-pri`}
                                        >
                                            {inside}
                                        </a>
                                    ) : (
                                        <div className={box}>{inside}</div>
                                    )}
                                </li>
                            );
                        })}
                    </ul>
                </div>
                <div className="mt-4 flex flex-wrap items-center gap-3">
                    {current.subjects.length > subjects.length && (
                        <button
                            type="button"
                            onClick={() => setAll(current.slug)}
                            className="btn-soft px-5 py-3 text-base"
                        >
                            {t('Show all {0} subjects', current.subjects.length)}
                        </button>
                    )}
                    {learn && (
                        <a href="/learn" className="btn-soft px-5 py-3 text-base text-pri">
                            {t('Madrasah, vocational and other classes')}
                        </a>
                    )}
                </div>
            </div>
        </section>
    );
}

function ScienceLab() {
    return (
        <section className="relative isolate" aria-labelledby="lab">
            <Stage scene="lab" input={null} className={backdrop} />
            <div className={veil} />
            <div className={`${over} min-h-[max(100svh,40rem)] justify-between pt-14 pb-8 lg:justify-center`}>
                <div className="lg:max-w-[42%]">
                    <h2 id="lab" className={heading}>
                        {t('Do the experiment yourself.')}
                    </h2>
                    <p className={lead}>
                        {t(
                            'Chemistry, physics, biology and higher math in a 3D lab, for SSC, HSC and admission. No account needed.',
                        )}
                    </p>
                </div>
                <Link
                    href="/try-lab"
                    className="btn mt-7 self-start bg-sun px-6 py-3.5 text-lg text-black hover:brightness-110 max-lg:self-stretch"
                >
                    {t('Open the 3D lab')}
                    <Icon name="flask" className="size-5" />
                </Link>
            </div>
        </section>
    );
}

function Compare({ rules }: { rules: TrialRules }) {
    const rows: [string, string | false, string][] = [
        [
            t('Practice questions'),
            rules.on ? t('{0} rounds a day', rules.rounds) : t('Samples'),
            t('Every chapter, no limit'),
        ],
        [t('Answers with explanations'), t('Yes'), t('Yes')],
        [t('Your score and progress'), false, t('Saved, on phone and computer')],
        [t('Mock tests and live exams'), false, t('Yes, with ranks')],
        [t('Friends, battles and groups'), false, t('Yes')],
    ];
    const no = (
        <>
            <Icon name="close" className="size-5 opacity-45" />
            <span className="sr-only">{t('No')}</span>
        </>
    );

    return (
        <div className="overflow-hidden rounded-[28px] border border-line bg-card">
            <table className="w-full table-fixed text-left">
                <thead className="font-display text-lg leading-tight sm:text-xl">
                    <tr>
                        <td className="p-4 sm:p-6" />
                        <th scope="col" className="p-4 align-bottom font-bold text-mute sm:p-6">
                            {t('No account')}
                        </th>
                        <th scope="col" className="bg-pri-soft p-4 align-bottom font-bold text-pri sm:p-6">
                            {t('Free account')}
                        </th>
                    </tr>
                </thead>
                <tbody>
                    {rows.map(([name, without, withOne]) => (
                        <tr key={name} className="border-t border-line align-top">
                            <th scope="row" className="p-4 font-semibold sm:px-6">
                                {name}
                            </th>
                            <td className="p-4 text-mute sm:px-6">{without || no}</td>
                            <td className="bg-pri-soft p-4 font-semibold sm:px-6">{withOne}</td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}

function Honest({ title, questions }: { title: string; questions: TryQuestion[] }) {
    // The book prints real questions of the page, those that need no formulas.
    const input = useMemo(
        () => ({
            title,
            questions: questions
                .filter((q) => !/[$\\<]/.test(q.stem + q.options.map((o) => o.text).join('')))
                .map((q) => ({
                    subject: subjectName(q.subject),
                    stem: q.stem,
                    options: q.options.map((o) => o.text),
                    label: q.sources?.length
                        ? pastExamName(q.sources[0])
                        : q.from_ai
                          ? t('AI-written')
                          : t('Question bank'),
                })),
        }),
        [title, questions],
    );

    return (
        <section className="relative isolate">
            <Stage scene="book" input={input} className={backdrop} />
            <div className={veil} />
            <div className={`${over} min-h-[max(100svh,50rem)] pt-14 pb-8 lg:min-h-svh lg:justify-center`}>
                <div className="lg:max-w-[42%]">
                    <h2 className={heading}>{t('You can see where a question comes from.')}</h2>
                    <p className={lead}>
                        {t(
                            'AI writes many of our questions, and a label tells you which. Teachers have not checked most of them yet, so if an answer looks wrong, compare it with your textbook and report it in one tap.',
                        )}
                    </p>
                </div>
            </div>
        </section>
    );
}

function Close({ signedIn, children }: { signedIn: boolean; children: ReactNode }) {
    const input = useMemo(() => ({ name: t('Bangladesh') }), []);

    return (
        <section className="relative isolate">
            <Stage scene="earth" input={input} className={backdrop} />
            <div className={`${over} min-h-[max(100svh,46rem)] pt-16 pb-6 lg:justify-center lg:pt-24`}>
                <div className="lg:max-w-[46%]">
                    <h2 className="font-display text-[clamp(2.6rem,7vw,5rem)] leading-[1] font-extrabold tracking-tight text-balance">
                        {t('Studying here is free.')}
                    </h2>
                    <p className={lead}>{t('All you need is a mobile number and a password.')}</p>
                    <div className="mt-7 flex flex-wrap items-center gap-3">
                        <Link
                            href={signedIn ? '/dashboard' : '/register'}
                            className="btn bg-sun px-7 py-4 text-lg text-sun-ink hover:brightness-105"
                        >
                            {signedIn ? t('Go to my dashboard') : t('Open my free account')}
                            <Icon name="arrow" className="size-5" />
                        </Link>
                        {!signedIn && (
                            <Link href="/login" className="btn px-5 py-4 text-base hover:bg-white/10">
                                {t('I already have an account')}
                            </Link>
                        )}
                    </div>
                    {children}
                </div>
                <p className="mt-auto max-w-xl pt-10 text-xs leading-relaxed text-white/60">
                    {t('3D objects and pictures:')}{' '}
                    <a href="https://3d.si.edu" className="underline underline-offset-2">
                        Smithsonian Open Access
                    </a>
                    ,{' '}
                    <a
                        href="https://amazon-berkeley-objects.s3.amazonaws.com/index.html"
                        className="underline underline-offset-2"
                    >
                        Amazon Berkeley Objects
                    </a>{' '}
                    (CC BY 4.0),{' '}
                    <a href="https://earthobservatory.nasa.gov" className="underline underline-offset-2">
                        NASA Earth Observatory
                    </a>
                </p>
            </div>
        </section>
    );
}

export default function Home({ stats, classes, chosen, questions, exams, trial, learn, battles, about }: Props) {
    const { auth, site, studyAI } = usePage<SharedProps>().props;
    const signedIn = !!auth.user;
    const [slug, setSlug] = useState(chosen);
    const current = classes.find((c) => c.slug === slug) ?? classes[0];
    const { rules, state } = trial;
    const [play, setPlay] = useState<Pick<Paper, 'rows' | 'marks'>>({
        rows: questions.length || 5,
        marks: [],
    });
    const onPlay = useCallback((rows: number, marks: Paper['marks']) => setPlay({ rows: rows || 5, marks }), []);
    const title = current ? say(current.name.en, current.name.bn) : '';
    const desk = useMemo(
        () => ({
            paper: { title, ...play },
            titles: current?.subjects.map((s) => subjectName(s.name)) ?? [],
        }),
        [title, play, current],
    );

    return (
        <div className="relative isolate min-h-dvh overflow-x-clip">
            {/* Not isolated: the menu inside stays in front of the sections below while the page scrolls. */}
            <div className="relative">
                <div className="absolute inset-0 -z-10">
                    <Stage scene="desk" input={desk} themed className="sticky top-0 h-svh" />
                    {/* Keeps the words readable next to the lit lamp. */}
                    <div className="on-dark pointer-events-none absolute inset-x-0 top-0 h-svh bg-[linear-gradient(100deg,rgb(12_7_3/.72),transparent_62%)] lg:bg-[linear-gradient(100deg,rgb(12_7_3/.45),transparent_45%)]" />
                </div>
                <SiteHeader onStage />
                <section className="pointer-events-none mx-auto grid max-w-7xl px-5 pb-10 text-stage-ink *:pointer-events-auto sm:px-8 lg:min-h-[calc(100svh-5rem)] lg:grid-cols-[minmax(0,1.9fr)_minmax(0,1.1fr)] lg:gap-x-10 lg:pb-14">
                    <div className="!pointer-events-none pt-3 max-lg:min-h-[calc(70svh-5rem)] lg:pt-[5vh]">
                        <h1
                            className={`font-display leading-[.95] font-extrabold tracking-[-0.02em] ${
                                language === 'bn'
                                    ? 'text-[clamp(3.1rem,6.4vw,5.6rem)]'
                                    : 'text-[clamp(2.9rem,5vw,4.4rem)]'
                            }`}
                        >
                            {rules.on ? (
                                <>
                                    <span className="block">{t('{0} questions.', rules.questions)}</span>
                                    <span className="block">{t('Can you do it?')}</span>
                                </>
                            ) : (
                                <>
                                    <span className="block">{t('Read, practise,')}</span>
                                    <span className="block">{t('move ahead.')}</span>
                                </>
                            )}
                        </h1>
                        <p className="mt-3 max-w-[min(12.5rem,52vw)] text-base leading-snug font-medium text-pretty text-stage-mute sm:max-w-sm lg:mt-5 lg:max-w-[17rem] lg:text-lg">
                            {rules.on
                                ? t(
                                      '{0} questions from Class 1 to BCS, free and with no account.',
                                      count(stats.questions),
                                  )
                                : t('Choose your class and see what is inside.')}
                        </p>
                    </div>
                    <div className="min-w-0 lg:pt-[3vh]">
                        <ClassPicker
                            classes={classes}
                            chosen={current?.slug ?? ''}
                            onChoose={setSlug}
                            onText="text-white"
                            className="mb-3 rounded-[28px] bg-paper p-3 text-paper-ink max-sm:[scrollbar-width:none] max-sm:flex-nowrap max-sm:overflow-x-auto max-sm:[&>*]:min-w-11"
                        />
                        {rules.on && current && (
                            <TryCard
                                chosen={current}
                                first={{ slug: chosen, questions }}
                                rules={rules}
                                start={state}
                                signedIn={signedIn}
                                onPlay={onPlay}
                            />
                        )}
                    </div>
                </section>
            </div>

            {site.lab && <ScienceLab />}

            {current && (
                <YourClass
                    classes={classes}
                    current={current}
                    onChoose={setSlug}
                    exam={exams[current.slug]}
                    learn={learn}
                />
            )}

            <section id="account" className="scroll-mt-0">
                <div className="relative isolate">
                    <Stage scene="chess" input={null} className={backdrop} />
                    <div className={`${veil} lg:-scale-x-100`} />
                    <div
                        className={`${over} min-h-[max(86svh,38rem)] pt-14 pb-8 lg:min-h-svh lg:items-end lg:justify-center`}
                    >
                        <div className="lg:w-[40%]">
                            <h2 className={heading}>{t('With a free account, the fun part starts.')}</h2>
                            <p className={lead}>{t('Play your friends, keep your streak, and see your rank.')}</p>
                        </div>
                    </div>
                </div>
                <div className="mx-auto max-w-7xl px-4 py-10 sm:px-8 lg:py-16">
                    <AccountTiles battles={battles} tutor={studyAI} />
                    {!signedIn && (
                        <div className="mt-4">
                            <Compare rules={rules} />
                        </div>
                    )}
                </div>
            </section>

            <Honest title={title} questions={questions} />
            <Close signedIn={signedIn}>
                <p className="mt-6 flex flex-wrap gap-x-6 gap-y-2 font-semibold">
                    <Link href="/for-parents" className="underline-offset-4 hover:underline">
                        {t('Are you a parent?')}
                    </Link>
                    <Link href="/for-teachers" className="underline-offset-4 hover:underline">
                        {t('Are you a teacher?')}
                    </Link>
                </p>
            </Close>
            {about.length > 0 && (
                <section className="mx-auto max-w-3xl px-5 py-12 sm:px-8 lg:py-16" aria-labelledby="about">
                    <h2 id="about" className="font-display text-3xl font-bold">
                        {t('What is Prostuti?')}
                    </h2>
                    {about.map((paragraph) => (
                        <p key={paragraph} className="mt-4 leading-relaxed whitespace-pre-line text-mute">
                            {paragraph}
                        </p>
                    ))}
                </section>
            )}
            <SiteFooter />
        </div>
    );
}
