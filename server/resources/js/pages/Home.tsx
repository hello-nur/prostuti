import { Link, usePage } from '@inertiajs/react';
import { type ReactNode, useCallback, useMemo, useState } from 'react';
import BookCover from '@/components/BookCover';
import AccountTiles from '@/components/home/AccountTiles';
import ClassPicker, { type HomeClass, type Name } from '@/components/home/ClassPicker';
import Stage, { subjectName } from '@/components/home/Stage';
import TryCard, { type TrialRules, type TrialState, type TryQuestion } from '@/components/home/TryCard';
import Icon from '@/components/Icon';
import MenuArt from '@/components/MenuArt';
import { SiteFooter, SiteHeader } from '@/components/SiteChrome';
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
    /** What an admin wrote about the site, a paragraph each. */
    about: string[];
    /** Which of the pages without an account are there to open. */
    open: { papers: boolean; medical: boolean; jobs: boolean };
}

const count = (n: number) => n.toLocaleString('en-IN');
const heading =
    'font-display text-[clamp(2.1rem,5vw,3.5rem)] leading-[1.08] font-extrabold tracking-tight text-balance';

/** A section on the page's own colour. */
const part = 'mx-auto max-w-7xl px-4 sm:px-8';
/** On phones the classes are one row that slides. */
const oneRow = 'max-sm:[scrollbar-width:none] max-sm:flex-nowrap max-sm:overflow-x-auto max-sm:[&>*]:min-w-11';

/** Words over a live scene let the finger through to it; what can be pressed does not. */
const over =
    'pointer-events-none relative z-10 mx-auto flex max-w-7xl flex-col px-5 text-white [&_:is(a,button,input)]:pointer-events-auto sm:px-8';
const backdrop = 'absolute inset-0 -z-10';
const lead = 'mt-4 max-w-md text-lg leading-relaxed text-white/85 text-pretty';
/** Dark behind the words, so that they read well on any part of the scene. */
const veil =
    'pointer-events-none absolute inset-0 bg-[linear-gradient(rgb(3_8_8/.82),rgb(3_8_8/.45)_30%,transparent_52%)] lg:bg-[linear-gradient(90deg,rgb(3_8_8/.78),transparent_56%)]';

function Countdown({ exam }: { exam?: NextExam }) {
    if (!exam) return null;
    const day = new Date(`${exam.on}T00:00:00`).toLocaleDateString(dateLocale, {
        day: 'numeric',
        month: 'long',
    });

    return (
        <div className="flex items-center gap-5 rounded-[28px] bg-board px-6 py-5 text-white">
            <p className="font-display text-[clamp(3.5rem,6vw,5.5rem)] leading-[.8] font-extrabold text-sun tabular-nums">
                {exam.days}
            </p>
            <div>
                <p className="font-display text-xl leading-tight font-bold sm:text-2xl">
                    {exam.days === 0 ? t('Exam today') : t('days to the next exam')}
                </p>
                <p className="mt-1 text-board-mute">
                    {say(exam.name.en, exam.name.bn)}, {day}
                </p>
            </div>
        </div>
    );
}

/** How many books stand on the shelf at first: two rows on a phone, a tablet and a computer. */
const shelved = { phone: 6, tablet: 8, computer: 12 };

/** What hides the book after this many others until the whole shelf is asked for. */
function hidden(before: number) {
    if (before < shelved.phone) return '';
    if (before < shelved.tablet) return 'max-sm:hidden';

    return before < shelved.computer ? 'max-lg:hidden' : 'hidden';
}

/** Where the whole shelf shows already, so that its button is not needed. */
function shownWhole(total: number) {
    if (total <= shelved.tablet) return 'sm:hidden';

    return total <= shelved.computer ? 'lg:hidden' : '';
}

function BookOnShelf({ subject, learn }: { subject: HomeClass['subjects'][number]; learn: boolean }) {
    const name = subjectName(subject.name);
    const questions = t('{0} questions', count(subject.questions));
    const book = (
        <>
            <span className="relative z-10 mx-auto block w-[min(6.25rem,86%)] sm:w-32">
                <BookCover
                    shelf={{ ...subject, name_en: name, name_bn: name, books: [], chapters: 0 }}
                    small
                    className="group-focus-visible:ring-4 group-focus-visible:ring-pri motion-safe:transition-transform motion-safe:group-hover:-translate-y-2"
                />
                <span className="absolute -top-2.5 -right-2 rounded-full bg-sun px-2 py-0.5 text-[.6875rem] font-bold whitespace-nowrap text-sun-ink shadow-sm sm:-right-3 sm:px-2.5 sm:text-xs">
                    {questions}
                </span>
            </span>
            <span className="shelf-board" aria-hidden="true" />
            <span className="block px-1.5 pt-2 pb-6 text-center text-sm leading-snug font-semibold text-pretty group-hover:underline sm:px-3 sm:text-base">
                {name}
            </span>
        </>
    );

    return learn ? (
        <a href={subject.href} className="group block outline-none" aria-label={`${name}, ${questions}`}>
            {book}
        </a>
    ) : (
        <div>{book}</div>
    );
}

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
    const open = all === current.slug;
    const total = current.subjects.length;

    return (
        <section id="classes" className={`${part} pt-10 lg:pt-16`}>
            <div className="grid grid-cols-1 gap-5 lg:grid-cols-[minmax(0,1fr)_minmax(0,26rem)] lg:items-end lg:gap-10">
                <div>
                    <h2 className={heading}>{t('Ready for {0}', say(current.name.en, current.name.bn))}</h2>
                    <p className="mt-3 max-w-2xl text-lg leading-relaxed text-pretty text-mute">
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
                        onText="text-bg"
                        className={`mt-5 max-w-xl ${oneRow}`}
                    />
                </div>
                <Countdown exam={exam} />
            </div>
            <ul
                key={current.slug}
                className="mt-5 grid grid-cols-3 overflow-hidden rounded-[28px] bg-shelf pt-8 sm:grid-cols-4 lg:mt-8 lg:grid-cols-6 lg:pt-10"
            >
                {current.subjects.map((s, i) => (
                    <li key={s.slug} className={open ? '' : hidden(i)}>
                        <BookOnShelf subject={s} learn={learn} />
                    </li>
                ))}
            </ul>
            <div className="mt-4 flex flex-wrap items-center gap-3">
                {!open && total > shelved.phone && (
                    <button
                        type="button"
                        onClick={() => setAll(current.slug)}
                        className={`btn-soft px-5 py-3 text-base ${shownWhole(total)}`}
                    >
                        {t('Show all {0} subjects', total)}
                    </button>
                )}
                {learn && (
                    <a href="/learn" className="btn-soft px-5 py-3 text-base text-pri">
                        {t('Madrasah, vocational and other classes')}
                    </a>
                )}
            </div>
        </section>
    );
}

/** The pages a visitor can read without an account, which the menu has no room for. */
function OpenPages({ papers, medical, jobs }: Props['open']) {
    const pages = [
        papers && {
            href: '/past-papers',
            art: '/papers',
            title: t('Past papers'),
            text: t('Real exam questions, with answers'),
        },
        medical && {
            href: '/guides/medical',
            art: '/admission/medical',
            title: t('Medical admission'),
            text: t('Marks, seats and how to prepare'),
        },
        jobs && { href: '/jobs', art: '/jobs', title: t('Job circulars'), text: t('Posts and last dates to apply') },
        { href: '/guides', art: '/books', title: t('Exam guides'), text: t('SSC, HSC, BCS, bank and more') },
    ].filter((page) => page !== false);

    return (
        <section className={`${part} pt-10 lg:pt-14`} aria-labelledby="open-pages">
            <h2 id="open-pages" className="font-display text-2xl leading-tight font-bold sm:text-3xl">
                {t('More to read without an account')}
            </h2>
            <ul className="mt-4 grid grid-cols-2 gap-3 sm:gap-4 lg:auto-cols-fr lg:grid-flow-col lg:grid-cols-none">
                {pages.map((page) => (
                    <li key={page.href}>
                        <a
                            href={page.href}
                            className="card grid h-full grid-cols-[auto_1fr] items-center gap-x-3 p-4 transition hover:border-pri focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-pri sm:gap-x-4"
                        >
                            <MenuArt href={page.art} className="size-9 sm:row-span-2 sm:size-13" />
                            <span className="text-base leading-tight font-bold sm:self-end sm:text-lg">
                                {page.title}
                            </span>
                            <span className="text-sm leading-snug text-mute max-sm:col-span-2 max-sm:mt-2 sm:mt-1 sm:self-start">
                                {page.text}
                            </span>
                        </a>
                    </li>
                ))}
            </ul>
        </section>
    );
}

function ScienceLab() {
    return (
        <section className="relative isolate" aria-labelledby="lab">
            <Stage scene="lab" input={null} className={backdrop} />
            <div className={veil} />
            <div
                className={`${over} min-h-[max(70svh,34rem)] justify-between pt-12 pb-7 lg:min-h-[max(86svh,40rem)] lg:justify-center`}
            >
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

function Honest() {
    return (
        <section className={`${part} py-10 lg:py-14`} aria-labelledby="sources">
            <div className="flex gap-4 rounded-[28px] border border-line bg-card p-5 sm:gap-6 sm:p-7">
                <Icon name="shield" className="mt-0.5 size-8 shrink-0 text-pri sm:size-10" />
                <div>
                    <h2 id="sources" className="font-display text-xl leading-tight font-bold sm:text-2xl">
                        {t('You can see where a question comes from.')}
                    </h2>
                    <p className="mt-2 max-w-4xl leading-relaxed text-pretty text-mute">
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
            <div className="pointer-events-none absolute inset-0 bg-[linear-gradient(rgb(3_8_8/.78)_42%,transparent_70%)] lg:hidden" />
            <div
                className={`${over} min-h-[max(80svh,40rem)] pt-14 pb-6 lg:min-h-[max(92svh,46rem)] lg:justify-center lg:pt-24`}
            >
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

export default function Home({ stats, classes, chosen, questions, exams, trial, learn, battles, about, open }: Props) {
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
                            className={`mb-3 rounded-[28px] bg-paper p-3 text-paper-ink ${oneRow}`}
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

            {current && (
                <YourClass
                    classes={classes}
                    current={current}
                    onChoose={setSlug}
                    exam={exams[current.slug]}
                    learn={learn}
                />
            )}
            <OpenPages {...open} />
            {site.lab && (
                <div className="pt-10 lg:pt-16">
                    <ScienceLab />
                </div>
            )}

            <section id="account" className={`${part} scroll-mt-20 pt-10 lg:pt-16`}>
                <h2 className={heading}>{t('With a free account, the fun part starts.')}</h2>
                <p className="mt-3 max-w-2xl text-lg leading-relaxed text-pretty text-mute">
                    {t('Play your friends, keep your streak, and see your rank.')}
                </p>
                <div className="mt-6">
                    <AccountTiles battles={battles} tutor={studyAI} />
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
