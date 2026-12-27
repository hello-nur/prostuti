import { Head, Link, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useRef, useState } from 'react';
import Icon from '@/components/Icon';
import OmrSheet, { type SampleQuestion } from '@/components/OmrSheet';
import { SiteFooter, SiteHeader } from '@/components/SiteChrome';
import { say, t } from '@/lib/lang';
import type { SharedProps } from '@/types';

interface Name {
    en: string;
    bn: string;
}

interface Level {
    slug: string;
    name: Name;
    groups: Name[];
    subjects: Name[];
    questions: number;
}

interface Stats {
    levels: number;
    subjects: number;
    chapters: number;
    questions: number;
}

const order = ['primary', 'junior', 'ssc', 'hsc', 'admission', 'jobs'];

const levelPhoto: Record<string, { src: string; alt: string }> = {
    primary: {
        src: 'students-class',
        alt: t('Three schoolboys at a classroom bench laughing together at a question on a phone'),
    },
    junior: {
        src: 'students-class',
        alt: t('Three schoolboys at a classroom bench laughing together at a question on a phone'),
    },
    ssc: {
        src: 'students-library',
        alt: t('Two Class 10 students studying together in a school library, one checking an answer on a phone'),
    },
    hsc: { src: 'student-college', alt: t('A college student practising questions on his phone on the college steps') },
    admission: {
        src: 'student-college',
        alt: t('A college student practising questions on his phone on the college steps'),
    },
    jobs: {
        src: 'student-college',
        alt: t('A college student practising questions on his phone on the college steps'),
    },
};

function photo(name: string, sizes: string) {
    const big = name === 'student-home' ? 1400 : 900;
    const small = name === 'student-home' ? 760 : 520;

    return {
        src: `/images/home/${name}-${small}.webp`,
        srcSet: `/images/home/${name}-${small}.webp ${small}w, /images/home/${name}-${big}.webp ${big}w`,
        sizes,
    };
}

function useInView<T extends Element>() {
    const ref = useRef<T>(null);
    const [seen, setSeen] = useState(false);

    useEffect(() => {
        const node = ref.current;
        if (!node || seen) return;
        const observer = new IntersectionObserver(
            ([entry]) => {
                if (entry.isIntersecting) {
                    setSeen(true);
                    observer.disconnect();
                }
            },
            { threshold: 0.35 },
        );
        observer.observe(node);
        return () => observer.disconnect();
    }, [seen]);

    return [ref, seen] as const;
}

function CountUp({ to, run }: { to: number; run: boolean }) {
    const [value, setValue] = useState(to);

    useEffect(() => {
        if (!run || window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
            setValue(to);
            return;
        }
        let frame = 0;
        const start = performance.now();
        const tick = (now: number) => {
            const part = Math.min(1, (now - start) / 1400);
            setValue(Math.round(to * (1 - (1 - part) ** 4)));
            if (part < 1) frame = requestAnimationFrame(tick);
        };
        setValue(0);
        frame = requestAnimationFrame(tick);
        return () => cancelAnimationFrame(frame);
    }, [run, to]);

    return <>{value.toLocaleString('en-IN')}</>;
}

const useSignedIn = () => !!usePage<SharedProps>().props.auth.user;

function Hero({ samples }: { samples: SampleQuestion[] }) {
    const signedIn = useSignedIn();
    const hero = photo('student-home', '(min-width: 1024px) 34rem, 100vw');

    return (
        <section className="mx-auto grid max-w-6xl items-center gap-x-12 gap-y-12 px-5 pt-4 pb-28 sm:px-8 sm:pt-6 lg:grid-cols-[1.32fr_1fr] lg:pt-14 lg:pb-52">
            <div>
                <h1 className="font-display text-[clamp(2.3rem,9.4vw,4rem)] leading-[1.02] font-extrabold tracking-[-0.02em]">
                    <span className="block animate-rise">{t('Read, practise,')}</span>
                    <span className="block animate-rise text-[#ffd9cc] [animation-delay:90ms]">{t('move ahead.')}</span>
                </h1>
                <p className="mt-3 font-display text-[clamp(1.5rem,2.6vw,2rem)] sm:mt-5 leading-tight font-semibold text-band-ink/90 animate-rise [animation-delay:120ms]">
                    {t('Practise every chapter. Free.')}
                </p>
                <p className="mt-4 max-w-[34rem] text-lg leading-relaxed text-band-mute animate-rise [animation-delay:180ms]">
                    {t('Board-style MCQs with the right answer the moment you choose.')}
                    <span className="max-sm:hidden">
                        {' '}
                        {t(
                            'Mock tests, creative questions and live exams for Class 1 to HSC, admission and job exams.',
                        )}
                    </span>
                </p>
                <div className="mt-6 flex flex-wrap items-center gap-3 sm:mt-8 animate-rise [animation-delay:240ms]">
                    <Link
                        id="start"
                        href={signedIn ? '/dashboard' : '/register'}
                        className="btn-omr group px-6 py-3.5 text-base"
                    >
                        {signedIn ? t('Go to my dashboard') : t('Create free account')}
                        <Icon name="arrow" className="size-4 transition group-hover:translate-x-0.5" />
                    </Link>
                    {!signedIn && (
                        <Link
                            href="/login"
                            className="btn border border-band-ink/30 px-6 py-3.5 text-base text-band-ink hover:bg-white/10"
                        >
                            {t('Sign in')}
                        </Link>
                    )}
                </div>
                <ul className="mt-8 flex flex-wrap gap-x-6 gap-y-2 text-sm text-band-mute animate-rise [animation-delay:300ms] max-sm:hidden">
                    {[t('Sign up with your mobile number'), 'বাংলা ও English', t('Free to study')].map((point) => (
                        <li key={point} className="flex items-center gap-2">
                            <Icon name="check" className="size-4 text-[#ffb59f]" />
                            {point}
                        </li>
                    ))}
                </ul>
            </div>

            <div className="relative lg:pl-6">
                <img
                    {...hero}
                    alt={t(
                        'A schoolgirl in uniform smiling as she answers practice questions on her phone at her study table',
                    )}
                    width={1400}
                    height={1400}
                    fetchPriority="high"
                    className="aspect-[3/4] w-full rounded-[32px] object-cover object-[42%_30%] shadow-[0_40px_80px_-40px_rgb(0_0_0/.6)] max-sm:aspect-[16/10] max-sm:max-h-56 max-lg:aspect-[5/4] max-lg:max-h-[26rem] animate-rise [animation-delay:120ms]"
                />
                {samples.length > 0 && (
                    <OmrSheet
                        questions={samples}
                        className="relative mx-2 -mt-16 sm:-mt-28 animate-sheet-in [animation-delay:200ms] sm:mx-8 lg:absolute lg:-bottom-32 lg:-left-20 lg:mx-0 lg:mt-0 lg:w-[86%]"
                    />
                )}
            </div>
        </section>
    );
}

function Ledger({ stats }: { stats: Stats }) {
    const [ref, seen] = useInView<HTMLDivElement>();
    const cells: { value: number; name: string }[] = [
        { value: stats.questions, name: t('Questions to practise') },
        { value: stats.chapters, name: t('Chapters') },
        { value: stats.subjects, name: t('Subjects') },
        { value: stats.levels, name: t('Levels') },
    ];

    return (
        <section aria-label={t('What Prostuti covers')} className="relative z-10 mx-auto -mt-12 max-w-6xl px-5 sm:px-8">
            <div
                ref={ref}
                className="rounded-3xl border border-line bg-card px-6 pt-5 pb-3 shadow-[0_24px_60px_-30px_rgb(0_0_0/.35)] sm:px-8"
            >
                <p className="border-b-2 border-omr-ink/70 pb-2.5 text-[11px] font-semibold tracking-wide text-omr-ink uppercase">
                    {t('The question bank today')}
                </p>
                <dl className="mt-2 grid gap-x-12 sm:grid-cols-2">
                    {cells.map((c) => (
                        <div
                            key={c.name}
                            className="flex items-baseline gap-3 border-b border-line py-3.5 last:border-b-0 sm:[&:nth-last-child(2)]:border-b-0"
                        >
                            <dt className="min-w-0">
                                <span className="font-semibold text-ink">{c.name}</span>
                            </dt>
                            <span
                                aria-hidden="true"
                                className="min-w-4 flex-1 translate-y-[-0.3rem] border-b-2 border-dotted border-line"
                            />
                            <dd className="font-display text-3xl leading-none font-bold text-pri tabular-nums sm:text-4xl">
                                <CountUp to={c.value} run={seen} />
                            </dd>
                        </div>
                    ))}
                </dl>
            </div>
            <p className="mt-3 text-center text-xs text-mute">
                {t('Counted live from the question bank. Levels run from Class 1 to BCS.')}
            </p>
        </section>
    );
}

function Classes({ levels }: { levels: Level[] }) {
    const sorted = [...levels].sort((a, b) => order.indexOf(a.slug) - order.indexOf(b.slug));
    const [active, setActive] = useState(sorted.find((l) => l.slug === 'ssc')?.slug ?? sorted[0]?.slug);
    const level = sorted.find((l) => l.slug === active);
    const signedIn = useSignedIn();
    const tabs = useRef<HTMLDivElement>(null);

    useEffect(() => {
        const list = tabs.current;
        const tab = list?.querySelector<HTMLElement>('[aria-selected="true"]');
        if (list && tab && list.scrollWidth > list.clientWidth) {
            list.scrollLeft = tab.offsetLeft - list.offsetLeft - 20;
        }
    }, []);

    if (!level) return null;

    const art = levelPhoto[level.slug] ?? levelPhoto.ssc;
    const img = photo(art.src, '(min-width: 1024px) 26rem, 100vw');

    return (
        <section id="classes" className="mx-auto max-w-6xl scroll-mt-6 px-5 pt-24 pb-16 sm:px-8 lg:pt-32 lg:pb-24">
            <div className="max-w-2xl">
                <h2 className="font-display text-[clamp(2rem,4.4vw,3.25rem)] leading-[1.05] font-bold tracking-tight">
                    {t('Choose your class.')}
                    <span className="block text-mute">{t('One account, Class 1 to BCS.')}</span>
                </h2>
            </div>

            <div
                ref={tabs}
                role="tablist"
                aria-label={t('Levels')}
                className="-mx-5 mt-10 flex overflow-x-auto border-b border-line px-5 [scrollbar-width:none] sm:mx-0 sm:px-0"
            >
                {sorted.map((l) => {
                    const on = l.slug === active;

                    return (
                        <button
                            key={l.slug}
                            role="tab"
                            type="button"
                            id={`tab-${l.slug}`}
                            aria-selected={on}
                            aria-controls="level-panel"
                            onClick={(e) => {
                                setActive(l.slug);
                                e.currentTarget.scrollIntoView({
                                    block: 'nearest',
                                    inline: 'nearest',
                                    behavior: 'smooth',
                                });
                            }}
                            className={`-mb-px flex shrink-0 items-center gap-2.5 border-b-[3px] px-4 py-3.5 text-sm font-semibold whitespace-nowrap transition first:pl-0 ${
                                on ? 'border-omr-ink text-ink' : 'border-transparent text-mute hover:text-ink'
                            }`}
                        >
                            <span
                                aria-hidden="true"
                                className={`size-3.5 rounded-full border-[1.5px] transition ${
                                    on ? 'border-graphite bg-graphite' : 'border-omr-ink/60'
                                }`}
                            />
                            {say(l.name.en, l.name.bn).replace(/ \(.*\)/, '')}
                        </button>
                    );
                })}
            </div>

            <div
                id="level-panel"
                role="tabpanel"
                aria-labelledby={`tab-${level.slug}`}
                className="mt-8 grid grid-cols-1 gap-8 rounded-[28px] border border-line bg-card p-6 sm:p-8 lg:grid-cols-[1.35fr_1fr] lg:p-10"
            >
                <div key={level.slug} className="min-w-0 animate-rise">
                    <p className="font-display text-3xl leading-tight font-bold">{say(level.name.en, level.name.bn)}</p>

                    {level.groups.length > 1 && (
                        <p className="mt-5 border-y border-line py-2.5 text-sm">
                            <span className="mr-3 block text-[11px] font-semibold tracking-wide whitespace-nowrap text-omr-ink uppercase sm:inline">
                                {t('Groups')}
                            </span>
                            {level.groups.map((g, i) => (
                                <span key={g.en}>
                                    {i > 0 && <span className="mx-2 text-mute">·</span>}
                                    <span className="font-medium">{say(g.en, g.bn)}</span>
                                </span>
                            ))}
                        </p>
                    )}

                    <ul className="mt-6 grid grid-cols-1 gap-x-6 sm:grid-cols-2">
                        {level.subjects.slice(0, 14).map((s) => (
                            <li
                                key={s.en}
                                className="flex items-baseline justify-between gap-3 border-b border-line py-2.5"
                            >
                                <span className="min-w-0 flex-1 font-medium text-pretty">{say(s.en, s.bn)}</span>
                            </li>
                        ))}
                    </ul>
                    {level.subjects.length > 14 && (
                        <p className="mt-3 text-sm text-mute">
                            {t('and {0} more subjects', level.subjects.length - 14)}
                        </p>
                    )}

                    <div className="mt-8 flex flex-wrap items-center gap-x-5 gap-y-3">
                        <Link href={signedIn ? '/dashboard' : '/register'} className="btn-omr group px-5 py-3">
                            {signedIn
                                ? t('Continue practising')
                                : t('Start practising {0}', say(level.name.en, level.name.bn).replace(/ \(.*\)/, ''))}
                            <Icon name="arrow" className="size-4 transition group-hover:translate-x-0.5" />
                        </Link>
                        <span className="text-sm text-mute">
                            {level.questions > 0
                                ? t('{0} questions so far', level.questions.toLocaleString('en-IN'))
                                : t('Questions are being added')}
                        </span>
                    </div>
                </div>

                <img
                    key={art.src}
                    {...img}
                    alt={art.alt}
                    loading="lazy"
                    width={900}
                    height={900}
                    className="aspect-[4/3] w-full rounded-2xl object-cover animate-rise lg:aspect-auto lg:h-full lg:max-h-[30rem]"
                />
            </div>
        </section>
    );
}

const trail: { title: string; text: string }[] = [
    {
        title: t('Written or collected'),
        text: t('AI writes many questions, and others come from open question collections.'),
    },
    {
        title: t('Answered again by a second AI'),
        text: t('When our AI writes a question, a second AI answers it before you see it.'),
    },
    {
        title: t('Labelled for you'),
        text: t('In practice and tests, a label shows which questions are AI-written or not teacher-checked.'),
    },
    {
        title: t('Reported, then fixed'),
        text: t('Spot a mistake? Report it in one tap and it goes back to a reviewer.'),
    },
];

function Checked() {
    const img = photo('teacher', '(min-width: 1024px) 30rem, 100vw');

    return (
        <section id="checked" className="scroll-mt-6 border-y border-line bg-card">
            <div className="mx-auto grid max-w-6xl items-center gap-12 px-5 py-16 sm:px-8 lg:grid-cols-[1fr_1.1fr] lg:py-32">
                <img
                    {...img}
                    alt={t('A teacher in a green saree checking printed multiple-choice questions with a red pen')}
                    loading="lazy"
                    width={900}
                    height={900}
                    className="aspect-[4/5] w-full rounded-[32px] object-cover object-[35%_50%] max-lg:aspect-[4/3]"
                />
                <div>
                    <h2 className="font-display text-[clamp(2rem,4.4vw,3.25rem)] leading-[1.05] font-bold tracking-tight">
                        {t('You can see where a question comes from.')}
                    </h2>
                    <p className="mt-4 max-w-xl text-lg leading-relaxed text-mute">
                        {t(
                            'Teachers have not checked most questions yet, so a few answers can be wrong. If one looks wrong, compare it with your textbook and tell us.',
                        )}
                    </p>
                    <ol className="relative mt-10 space-y-7 before:absolute before:top-2 before:bottom-2 before:left-[11px] before:w-0.5 before:bg-line">
                        {trail.map((step, i) => (
                            <li key={step.title} className="relative flex gap-5">
                                <span
                                    className={`relative mt-0.5 grid size-6 shrink-0 place-items-center rounded-full border-2 ${
                                        i === trail.length - 1 ? 'border-omr bg-card' : 'border-pri bg-pri'
                                    }`}
                                >
                                    {i < trail.length - 1 && <Icon name="check" className="size-3.5 text-pri-ink" />}
                                </span>
                                <div>
                                    <p className="font-semibold">{step.title}</p>
                                    <p className="mt-0.5 text-mute">{step.text}</p>
                                </div>
                            </li>
                        ))}
                    </ol>
                </div>
            </div>
        </section>
    );
}

function Plate({
    title,
    text,
    children,
    className = '',
}: {
    title: string;
    text: string;
    children?: ReactNode;
    className?: string;
}) {
    return (
        <article
            className={`flex flex-col rounded-[26px] bg-band-deep/80 p-6 ring-1 ring-white/10 sm:p-7 ${className}`}
        >
            <h3 className="font-display text-xl leading-tight font-bold text-band-ink">{title}</h3>
            <p className="mt-4 leading-relaxed text-band-mute">{text}</p>
            {children && <div className="mt-6 flex-1">{children}</div>}
        </article>
    );
}

function Sample({ children }: { children: ReactNode }) {
    return (
        <div className="relative h-full rounded-2xl bg-paper p-4 text-paper-ink">
            <span className="absolute top-3 right-3 text-[10px] font-semibold tracking-wide text-paper-mute uppercase">
                {t('Example')}
            </span>
            {children}
        </div>
    );
}

function Inside({ studyAI }: { studyAI: boolean }) {
    const kids = photo('students-class', '(min-width: 1024px) 24rem, 100vw');

    return (
        <section id="inside" className="scroll-mt-6 bg-band text-band-ink">
            <div className="mx-auto max-w-6xl px-5 py-24 sm:px-8 lg:py-32">
                <h2 className="max-w-3xl font-display text-[clamp(2rem,4.4vw,3.25rem)] leading-[1.05] font-bold tracking-tight">
                    {t('Everything you need before the exam, in one place.')}
                </h2>

                <div className="mt-12 grid gap-4 md:grid-cols-6">
                    <Plate
                        title={t('Timed mock tests')}
                        text={t(
                            'Pick subjects and chapters, set the time and negative marking, then see every right answer.',
                        )}
                        className="md:col-span-4 md:row-span-2"
                    >
                        <Sample>
                            <div className="flex flex-wrap items-end justify-between gap-4">
                                <div>
                                    <p className="text-xs font-semibold text-paper-mute uppercase">{t('Time left')}</p>
                                    <p className="font-display text-5xl font-bold tabular-nums">24:51</p>
                                </div>
                                <div className="text-right text-sm">
                                    <p className="font-semibold text-omr-ink">{t('−0.25 for a wrong answer')}</p>
                                    <p className="text-paper-mute">{t('Physics · Chapters 1–3 · 30 questions')}</p>
                                </div>
                            </div>
                            <ol
                                className="mt-5 grid grid-flow-col grid-rows-6 justify-start gap-x-8 gap-y-1.5 sm:grid-rows-10"
                                aria-hidden="true"
                            >
                                {Array.from({ length: 30 }, (_, i) => {
                                    const marked = i < 17 ? (i * 7 + 2) % 4 : -1;
                                    return (
                                        <li
                                            key={i}
                                            className={`items-center gap-1.5 ${i < 12 ? 'flex' : 'hidden sm:flex'}`}
                                        >
                                            <span className="w-5 text-right text-xs text-paper-mute tabular-nums">
                                                {i + 1}
                                            </span>
                                            {['ক', 'খ', 'গ', 'ঘ'].map((l, j) => (
                                                <span
                                                    key={l}
                                                    className={`grid size-[1.35rem] place-items-center rounded-full border-[1.5px] text-[10px] leading-none ${
                                                        j === marked
                                                            ? 'border-graphite bg-graphite text-paper'
                                                            : i === 17
                                                              ? 'border-omr-ink bg-[#fbe4dc] text-omr-ink'
                                                              : 'border-omr-ink/50 text-omr-ink/70'
                                                    }`}
                                                >
                                                    {l}
                                                </span>
                                            ))}
                                        </li>
                                    );
                                })}
                            </ol>
                            <p className="mt-4 text-xs text-paper-mute">{t('17 of 30 answered')}</p>
                        </Sample>
                    </Plate>

                    <Plate
                        title={t('Chapter practice')}
                        text={t('One chapter at a time, with the right answer as soon as you choose.')}
                        className="md:col-span-2"
                    >
                        <Sample>
                            <p className="pr-14 text-sm font-semibold">{say('Motion', 'গতি')}</p>
                            <p className="text-xs text-paper-mute">{t('Physics · Chapter 2')}</p>
                            <div className="mt-3 flex flex-wrap gap-1" aria-hidden="true">
                                {Array.from({ length: 12 }, (_, i) => (
                                    <span
                                        key={i}
                                        className={`size-3.5 rounded-full border-[1.5px] ${
                                            i < 8 ? 'border-graphite bg-graphite' : 'border-omr-ink/50'
                                        }`}
                                    />
                                ))}
                            </div>
                            <p className="mt-2 text-xs text-paper-mute">{t('8 of 12 done · 7 right')}</p>
                        </Sample>
                    </Plate>
                    <Plate
                        title={t('Creative questions')}
                        text={t('Board-style CQs with model answers to compare with yours.')}
                        className="md:col-span-2"
                    >
                        <ul className="space-y-1.5 text-sm">
                            {[
                                ['ক', t('Knowledge'), 1],
                                ['খ', t('Understanding'), 2],
                                ['গ', t('Application'), 3],
                                ['ঘ', t('Higher skills'), 4],
                            ].map(([part, name, marks]) => (
                                <li key={part} className="flex items-center gap-2.5 border-b border-white/10 pb-1.5">
                                    <span className="grid size-6 place-items-center rounded-full border border-[#ffb59f] text-xs text-[#ffb59f]">
                                        {part}
                                    </span>
                                    <span className="flex-1 text-band-ink">{name}</span>
                                    <span className="text-band-mute tabular-nums">{marks}</span>
                                </li>
                            ))}
                        </ul>
                    </Plate>

                    <article className="relative overflow-hidden rounded-[26px] md:col-span-3 md:row-span-2">
                        <img
                            {...kids}
                            alt={t('Three schoolboys at a classroom bench laughing together at a question on a phone')}
                            loading="lazy"
                            width={900}
                            height={900}
                            className="h-full min-h-72 w-full object-cover"
                        />
                        <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/80 via-black/40 to-transparent p-6 pt-20">
                            <p className="font-display text-2xl font-bold">
                                {t('Study together, move ahead together.')}
                            </p>
                            <p className="mt-1 text-band-mute">
                                {t('Live exams with ranks, so the whole class can practise together.')}
                            </p>
                        </div>
                    </article>

                    <Plate
                        title={t('Live exams and ranks')}
                        text={t(
                            'Sit scheduled model exams with everyone, then see your place in the exam and weekly ranks.',
                        )}
                        className="md:col-span-3"
                    >
                        <Sample>
                            <p className="pr-14 text-xs font-semibold text-paper-mute uppercase">
                                {t('SSC model test 4 · Rank')}
                            </p>
                            <ol className="mt-2 text-sm tabular-nums">
                                {[
                                    [1, t('Roll {0}', 104), '48.75'],
                                    [2, t('Roll {0}', '031'), '47.50'],
                                    [3, t('Roll {0}', 212), '46.25'],
                                    [14, t('You'), '41.00'],
                                ].map(([place, who, marks]) => (
                                    <li
                                        key={place}
                                        className={`flex items-baseline gap-3 border-b border-paper-ink/10 py-1.5 last:border-b-0 ${
                                            place === 14 ? 'font-semibold text-omr-ink' : ''
                                        }`}
                                    >
                                        <span className="w-6 text-right">{place}</span>
                                        <span className="flex-1">{who}</span>
                                        <span>{marks}/50</span>
                                    </li>
                                ))}
                            </ol>
                        </Sample>
                    </Plate>
                    <Plate
                        title={t('Board results')}
                        text={t('Check SSC and HSC results with your roll, and save them to your account.')}
                        className="md:col-span-3"
                    >
                        <Sample>
                            <p className="pr-14 text-xs font-semibold text-paper-mute uppercase">{t('Roll number')}</p>
                            <div className="mt-1.5 flex gap-1" aria-hidden="true">
                                {'482915'.split('').map((d, i) => (
                                    <span
                                        key={i}
                                        className="grid size-7 place-items-center border border-omr-ink/60 text-sm font-semibold tabular-nums"
                                    >
                                        {d}
                                    </span>
                                ))}
                            </div>
                            <p className="mt-3 flex items-baseline justify-between border-t border-paper-ink/10 pt-2 text-sm">
                                <span className="text-paper-mute">{t('SSC 2026 · Dhaka board')}</span>
                                <span className="font-semibold">
                                    GPA <span className="font-display text-xl tabular-nums">5.00</span>
                                </span>
                            </p>
                        </Sample>
                    </Plate>

                    {studyAI && (
                        <Plate
                            title={t('AI tutor and AI practice')}
                            text={t('Ask about a topic you find hard, or get a fresh set of practice questions on it.')}
                            className="md:col-span-3"
                        >
                            <Sample>
                                <p className="max-w-[85%] rounded-2xl rounded-br-md bg-[#e1f1e8] px-3.5 py-2 text-sm">
                                    {say('What is acceleration? Explain it simply.', 'ত্বরণ কী? সহজ করে বুঝিয়ে দাও।')}
                                </p>
                                <p className="mt-2 ml-auto max-w-[90%] rounded-2xl rounded-bl-md border border-paper-ink/10 px-3.5 py-2 text-sm text-paper-mute">
                                    {say(
                                        'How fast velocity changes with time.',
                                        'সময়ের সাথে বেগ কত দ্রুত বদলায়, সেটাই ত্বরণ।',
                                    )}{' '}
                                    a = (v − u) / t
                                </p>
                            </Sample>
                        </Plate>
                    )}
                    <Plate
                        title={t('Works offline on Android')}
                        text={t(
                            'The Prostuti Android app keeps practising without internet and syncs your answers to the same account when you are back online.',
                        )}
                        className={studyAI ? 'md:col-span-3' : 'md:col-span-6'}
                    >
                        <Sample>
                            <p className="flex items-center gap-2 pr-14 text-sm font-semibold">
                                <Icon name="offline" className="size-4 text-omr-ink" />
                                {t('No internet')}
                            </p>
                            <p className="mt-2 flex items-center justify-between gap-3 border-t border-paper-ink/10 pt-2 text-sm">
                                <span>{t('3 answers waiting to sync')}</span>
                                <span className="flex gap-1" aria-hidden="true">
                                    {[0, 1, 2].map((i) => (
                                        <span
                                            key={i}
                                            className="size-3.5 rounded-full border-[1.5px] border-graphite bg-graphite"
                                        />
                                    ))}
                                </span>
                            </p>
                            <p className="mt-1 text-xs text-paper-mute">
                                {t('They are saved to your account when you are back online.')}
                            </p>
                        </Sample>
                    </Plate>
                </div>
            </div>
        </section>
    );
}

function Close() {
    const signedIn = useSignedIn();
    const img = photo('student-college', '(min-width: 1024px) 28rem, 100vw');

    return (
        <section className="mx-auto max-w-6xl px-5 py-24 sm:px-8 lg:py-32">
            <div className="grid items-center gap-12 lg:grid-cols-[1.1fr_1fr]">
                <div>
                    <h2 className="font-display text-[clamp(2.5rem,6vw,4.5rem)] leading-[1] font-extrabold tracking-tight">
                        {t('Completely free.')}
                    </h2>
                    <p className="mt-4 font-display text-2xl font-semibold">
                        {t('Free for every student in Bangladesh.')}
                    </p>
                    <p className="mt-3 max-w-lg text-lg leading-relaxed text-mute">
                        {signedIn
                            ? t('Studying is free, no card needed. Continue with the chapter you are studying today.')
                            : t(
                                  'Studying is free, no card needed. Create your account with your mobile number and start with the chapter you are studying today.',
                              )}
                    </p>
                    <div className="mt-8 flex flex-wrap gap-3">
                        <Link
                            href={signedIn ? '/dashboard' : '/register'}
                            className="btn-omr group px-6 py-3.5 text-base"
                        >
                            {signedIn ? t('Go to my dashboard') : t('Create free account')}
                            <Icon name="arrow" className="size-4 transition group-hover:translate-x-0.5" />
                        </Link>
                        {!signedIn && (
                            <Link href="/login" className="btn-soft px-6 py-3.5 text-base">
                                {t('I already have an account')}
                            </Link>
                        )}
                    </div>
                </div>
                <img
                    {...img}
                    alt={t('A college student practising questions on his phone on the steps of his college')}
                    loading="lazy"
                    width={900}
                    height={900}
                    className="aspect-square w-full rounded-[32px] object-cover"
                />
            </div>
        </section>
    );
}

export default function Home({
    stats,
    levels = [],
    samples = [],
}: {
    stats?: Stats;
    levels?: Level[];
    samples?: SampleQuestion[];
}) {
    const { studyAI } = usePage<SharedProps>().props;

    return (
        <div className="min-h-dvh overflow-x-clip">
            <Head title={t('Prostuti · Free practice for Class 1 to HSC, admission and job exams')}>
                <meta
                    name="description"
                    content={t(
                        'Free MCQ practice, mock tests and creative questions for Bangladeshi students, from Class 1 to HSC, university admission and BCS.',
                    )}
                />
            </Head>
            <div className="relative bg-band text-band-ink">
                <span
                    aria-hidden="true"
                    className="timing-marks pointer-events-none absolute top-24 bottom-24 left-3 hidden w-2.5 opacity-20 [--color-paper-ink:var(--color-band-ink)] sm:block xl:left-6"
                />
                <div className="relative">
                    <SiteHeader />
                    <Hero samples={samples} />
                </div>
            </div>
            {stats && <Ledger stats={stats} />}
            <Classes levels={levels} />
            <Checked />
            <Inside studyAI={studyAI} />
            <Close />
            <SiteFooter />
        </div>
    );
}
