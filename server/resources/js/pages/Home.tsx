import { Head, Link, usePage } from '@inertiajs/react';
import { type ReactNode, useCallback, useMemo, useState } from 'react';
import AccountTiles from '@/components/home/AccountTiles';
import ClassPicker, { type HomeClass, type Name } from '@/components/home/ClassPicker';
import Stage, { subjectName } from '@/components/home/Stage';
import TryCard, { type TrialRules, type TrialState, type TryQuestion } from '@/components/home/TryCard';
import Icon from '@/components/Icon';
import { SiteFooter, SiteHeader } from '@/components/SiteChrome';
import SubjectArt from '@/components/SubjectArt';
import { dateLocale, language, say, t } from '@/lib/lang';
import type { SharedProps } from '@/types';
import type { Paper } from '@/world/desk';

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
}

const count = (n: number) => n.toLocaleString('en-IN');
const heading =
    'font-display text-[clamp(2.1rem,5vw,3.5rem)] leading-[1.08] font-extrabold tracking-tight text-balance';

/** A stop of the camera: room above and below, so the world shows between the sections. */
const place = 'mx-auto max-w-7xl px-4 py-[24svh] sm:px-8';
/** Words never lie on the moving world itself. */
const sign = 'rounded-[28px] bg-card p-6 shadow-[0_30px_60px_-24px_rgb(10_40_30/.45)] sm:p-9';

function photo(name: string, sizes: string) {
    return {
        src: `/images/home/${name}-520.webp`,
        srcSet: `/images/home/${name}-520.webp 520w, /images/home/${name}-900.webp 900w`,
        sizes,
        width: 900,
        height: 900,
        loading: 'lazy' as const,
    };
}

function Countdown({ exam }: { exam?: NextExam }) {
    if (!exam) return null;
    const day = new Date(`${exam.on}T00:00:00`).toLocaleDateString(dateLocale, { day: 'numeric', month: 'long' });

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
    const subjects = all === current.slug ? current.subjects : current.subjects.slice(0, 6);

    return (
        <section id="classes" data-look="pond" className={`scroll-mt-6 lg:scroll-mt-28 ${place}`}>
            <div className="lg:ml-auto lg:w-[64%]">
                <div className={sign}>
                    <h2 className={heading}>{t('Ready for {0}', say(current.name.en, current.name.bn))}</h2>
                    <p className="mt-3 text-lg text-mute">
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
                        onText="text-pri-ink"
                        className="mt-6 text-pri"
                    />
                </div>

                <div className="mt-4 grid gap-4">
                    <Countdown exam={exam} />
                    <ul key={current.slug} className={`grid animate-rise grid-cols-2 gap-3 sm:gap-4 sm:grid-cols-3`}>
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
        <section data-look="things" className={place} aria-labelledby="lab">
            <div className="grid items-center overflow-hidden rounded-[28px] bg-board text-white shadow-[0_30px_60px_-24px_rgb(10_40_30/.6)] md:grid-cols-2 lg:w-[72%]">
                <img
                    src="/images/home/lab-1000.webp"
                    srcSet="/images/home/lab-560.webp 560w, /images/home/lab-1000.webp 1000w"
                    sizes="(min-width: 768px) 34rem, 100vw"
                    width={1000}
                    height={750}
                    loading="lazy"
                    alt={t('The 3D lab: bottles of chemicals on a shelf behind a glass beaker')}
                    className="aspect-[4/3] size-full object-cover"
                />
                <div className="p-6 sm:p-9">
                    <h2 id="lab" className={heading}>
                        {t('Do the experiment yourself.')}
                    </h2>
                    <p className="mt-3 text-lg leading-relaxed text-board-mute">
                        {t(
                            'Chemistry, physics, biology and higher math in a 3D lab, for SSC, HSC and admission. No account needed.',
                        )}
                    </p>
                    <Link
                        href="/try-lab"
                        className="btn mt-6 bg-sun px-6 py-3.5 text-lg text-black hover:brightness-110"
                    >
                        {t('Open the 3D lab')}
                        <Icon name="flask" className="size-5" />
                    </Link>
                </div>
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

function Honest() {
    return (
        <section data-look="school" className={place}>
            <div className={`grid items-center gap-8 md:grid-cols-[1fr_1.5fr] lg:ml-auto lg:w-[72%] ${sign}`}>
                <img
                    {...photo('teacher', '(min-width: 768px) 24rem, 100vw')}
                    alt={t('A teacher in a green saree checking printed multiple-choice questions with a red pen')}
                    className="aspect-[4/3] w-full rounded-[28px] object-cover object-[35%_40%]"
                />
                <div>
                    <h2 className={heading}>{t('You can see where a question comes from.')}</h2>
                    <p className="mt-4 max-w-xl text-lg leading-relaxed text-mute">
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
    return (
        <section data-look="tower" data-books={8} className="overflow-hidden text-stage-ink">
            <div className="mx-auto grid max-w-6xl gap-x-10 px-5 pt-16 sm:px-8 lg:min-h-svh lg:grid-cols-[1.25fr_1fr] lg:pt-24">
                <div className="relative z-10">
                    <h2 className="font-display text-[clamp(2.6rem,7vw,5rem)] leading-[1] font-extrabold tracking-tight text-balance">
                        {t('Studying here is free.')}
                    </h2>
                    <p className="mt-4 max-w-lg text-lg leading-relaxed font-medium text-stage-mute">
                        {t('All you need is a mobile number and a password.')}
                    </p>
                    <div className="mt-7 flex flex-wrap items-center gap-3">
                        <Link
                            href={signedIn ? '/dashboard' : '/register'}
                            className="btn bg-sun px-7 py-4 text-lg text-sun-ink shadow-[0_14px_30px_-12px_rgb(44_30_0/.6)] hover:brightness-105"
                        >
                            {signedIn ? t('Go to my dashboard') : t('Open my free account')}
                            <Icon name="arrow" className="size-5" />
                        </Link>
                        {!signedIn && (
                            <Link href="/login" className="btn px-5 py-4 text-base hover:bg-stage-ink/10">
                                {t('I already have an account')}
                            </Link>
                        )}
                    </div>
                    {children}
                </div>
            </div>
        </section>
    );
}

export default function Home({ stats, classes, chosen, questions, exams, trial, learn, battles }: Props) {
    const { auth, site, studyAI } = usePage<SharedProps>().props;
    const signedIn = !!auth.user;
    const [slug, setSlug] = useState(chosen);
    const current = classes.find((c) => c.slug === slug) ?? classes[0];
    const { rules, state } = trial;
    const [play, setPlay] = useState<Pick<Paper, 'rows' | 'marks'>>({ rows: questions.length || 5, marks: [] });
    const onPlay = useCallback((rows: number, marks: Paper['marks']) => setPlay({ rows: rows || 5, marks }), []);
    const title = current ? say(current.name.en, current.name.bn) : '';
    const paper = useMemo(() => ({ title, ...play }), [title, play]);
    const titles = useMemo(() => current?.subjects.map((s) => subjectName(s.name)) ?? [], [current]);

    return (
        <div className="group relative isolate min-h-dvh overflow-x-clip">
            <Head title={t('Prostuti · Free practice for Class 1 to HSC, admission and job exams')}>
                <meta
                    name="description"
                    content={t(
                        'Free MCQ practice, mock tests and creative questions for Bangladeshi students, from Class 1 to HSC, university admission and BCS.',
                    )}
                />
            </Head>

            <Stage paper={paper} titles={titles}>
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
                                      '{0} questions from Class 1 to BCS, free and with no account. Answer, and the pencil fills in your sheet.',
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
            </Stage>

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

            <section id="account" data-look="field" className={`scroll-mt-6 lg:scroll-mt-28 ${place}`}>
                <div className="lg:w-[74%]">
                    <h2 className={`mb-4 ${sign} ${heading}`}>{t('With a free account, the fun part starts.')}</h2>
                    <AccountTiles battles={battles} tutor={studyAI} />
                    {!signedIn && (
                        <div className="mt-4">
                            <Compare rules={rules} />
                        </div>
                    )}
                </div>
            </section>

            <Honest />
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
            <SiteFooter />
        </div>
    );
}
