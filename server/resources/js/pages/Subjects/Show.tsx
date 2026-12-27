import { Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { language, say, t } from '@/lib/lang';
import ConceptCard from '@/components/ConceptCard';
import EmptyState from '@/components/EmptyState';
import Icon from '@/components/Icon';
import PracticeNote from '@/components/PracticeNote';
import SubjectArt from '@/components/SubjectArt';
import SubjectBar from '@/components/SubjectBar';
import VersionSwitch, { useHasVersions, useVersion } from '@/components/VersionSwitch';
import type { Chapter, ChapterMastery, SharedProps, Subject, SubjectCard } from '@/types';

// The subjects kept for offline practice; /offline.html reads the same list.
const OFFLINE_KEY = 'prostuti.offline';

function savedOffline(): { slug: string; name: string; name_bn: string; at: number }[] {
    try {
        return JSON.parse(localStorage.getItem(OFFLINE_KEY) ?? '[]') as {
            slug: string;
            name: string;
            name_bn: string;
            at: number;
        }[];
    } catch {
        return [];
    }
}

// Colours of the mastery levels, from not started to mastered.
const levelStyle = [
    'border-line bg-card text-mute',
    'border-line bg-line text-ink',
    'border-warn bg-warn-soft text-ink',
    'border-pri bg-pri-soft text-pri',
    'border-ok bg-ok text-white',
];

const action =
    'flex flex-col items-center gap-1 rounded-xl bg-pri-soft px-2 py-2.5 text-center text-sm leading-tight font-semibold text-pri outline-none transition hover:bg-pri hover:text-pri-ink focus-visible:ring-2 focus-visible:ring-pri/40 disabled:pointer-events-none disabled:bg-line/60 disabled:text-mute sm:flex-row sm:justify-center sm:gap-2 sm:text-left';

export default function Show({
    subject,
    subjects = [],
    chapters,
    cards = [],
    mastery = {},
    levels = [],
    creative = {},
}: {
    subject: Subject;
    /** The student's subjects, to switch between. */
    subjects?: Subject[];
    chapters: Chapter[];
    cards?: SubjectCard[];
    mastery?: Record<ID, ChapterMastery>;
    levels?: [string, string][];
    creative?: Record<ID, number>;
}) {
    const name = say(subject.name_en, subject.name_bn);
    const [reading, setReading] = useState<ID | null>(null);
    // Once most chapters open from the textbook, one that does not is an extra the book does not have.
    const fromBook = chapters.filter((c) => c.has_reading).length > chapters.length / 2;
    // Until the book's page numbers are known, students find the chapter in the whole book.
    const wholeBook = !fromBook && !!(subject.book_bn || subject.book_en);
    const [several, setSeveral] = useState(false);
    const [picked, setPicked] = useState<ID[]>([]);
    const [count, setCount] = useState(10);
    const [busy, setBusy] = useState(false);
    const [ai, setAI] = useState(false);
    const version = useVersion();
    const hasVersions = useHasVersions();
    const { studyAI } = usePage<SharedProps>().props;
    const [offline, setOffline] = useState<'idle' | 'saving' | 'saved' | 'failed'>(() =>
        savedOffline().some((x) => x.slug === subject.slug) ? 'saved' : 'idle',
    );

    async function keepOffline() {
        setOffline('saving');
        try {
            const res = await fetch(`/api/v1/packs/${subject.slug}`);
            if (!res.ok) throw new Error(String(res.status));
            const list = savedOffline().filter((x) => x.slug !== subject.slug);
            list.push({ slug: subject.slug, name: subject.name_en, name_bn: subject.name_bn, at: Date.now() });
            localStorage.setItem(OFFLINE_KEY, JSON.stringify(list));
            setOffline('saved');
        } catch {
            setOffline('failed');
        }
    }
    const errors = usePage<{ errors: Record<string, string> }>().props.errors;
    const available = chapters.filter((c) => (c.questions_count ?? 0) > 0);
    const levelOf = (c: Chapter) => mastery[c.id]?.level ?? 0;
    const strong = chapters.filter((c) => levelOf(c) >= 3).length;
    const important = available.filter((c) => c.importance > 0);
    // The first chapter that is not strong yet is where to go on.
    const next = available.find((c) => levelOf(c) < 3);

    const start = (data: Record<string, string | number | ID[]>) =>
        router.post(
            '/tests',
            { subject_ids: [subject.id], ...data },
            { preserveScroll: true, onStart: () => setBusy(true), onFinish: () => setBusy(false) },
        );
    const ask = (chapterIds: ID[], more: Record<string, string | number>) =>
        start({
            source: 'ai',
            ai_chapter_ids: chapterIds,
            ai_language: version,
            difficulty: 3,
            count,
            ...more,
        });
    const practise = (chapterIds: ID[]) =>
        ai && chapterIds.length > 0
            ? ask(chapterIds.slice(0, 5), { mode: 'practice' })
            : start({ mode: 'practice', chapter_ids: chapterIds, count });
    // A chapter test is timed, one minute a question, and shows the answers at the end.
    const test = (c: Chapter) => {
        if (ai) return ask([c.id], { mode: 'mock', minutes: count });
        const n = Math.max(5, Math.min(count, c.questions_count ?? 0));
        start({ mode: 'mock', chapter_ids: [c.id], count: n, minutes: n });
    };

    return (
        <AppLayout title={name}>
            <SubjectBar subjects={subjects} current={subject.slug} base="/subjects" />
            <section className="card p-5">
                <div className="flex items-center gap-4">
                    <SubjectArt slug={subject.slug} icon={subject.icon} className="h-18 w-24 shrink-0" />
                    <div className="min-w-0 flex-1">
                        <h1 className="text-2xl font-bold">{name}</h1>
                        {/* The board prints both names, so students meet the other one here. */}
                        {subject.name_en !== subject.name_bn && (
                            <p className="text-mute">{language === 'bn' ? subject.name_en : subject.name_bn}</p>
                        )}
                    </div>
                </div>
                {!subject.one_version && hasVersions && (
                    <div className="mt-4 flex flex-wrap items-center gap-x-3 gap-y-2">
                        <span className="text-sm text-mute">{t('Questions in')}</span>
                        <VersionSwitch />
                    </div>
                )}
                <div className="mt-4 h-2.5 overflow-hidden rounded-full bg-line" aria-hidden="true">
                    <div
                        className="h-full rounded-full bg-ok"
                        style={{ width: `${chapters.length ? Math.round((strong / chapters.length) * 100) : 0}%` }}
                    />
                </div>
                <p className="mt-1.5 text-sm text-mute">{t('{0} of {1} chapters strong', strong, chapters.length)}</p>
                {!ai && <PracticeNote />}
                {next && (
                    <button
                        type="button"
                        className="btn-pri mt-4 w-full py-3 text-base sm:w-auto"
                        disabled={busy}
                        onClick={() => practise([next.id])}
                    >
                        {levelOf(next) === 0 ? t('Start') : t('Go on')}: {next.number}. {next.name}
                    </button>
                )}
                <div className="mt-4 flex flex-wrap items-center gap-2 border-t border-line pt-4">
                    <label className="text-sm text-mute" htmlFor="count">
                        {t('Questions at a time')}
                    </label>
                    <select
                        id="count"
                        className="field w-auto"
                        value={count}
                        onChange={(e) => setCount(Number(e.target.value))}
                    >
                        {[5, 10, 20, 30].map((n) => (
                            <option key={n}>{n}</option>
                        ))}
                    </select>
                    <button
                        type="button"
                        className="btn-soft"
                        disabled={busy || available.length === 0}
                        onClick={() => practise([])}
                    >
                        {t('Practise whole subject')}
                    </button>
                    <button
                        type="button"
                        className="btn-soft"
                        disabled={offline === 'saving'}
                        onClick={() => void keepOffline()}
                        title={t("Keep this subject's questions on this device to practise without internet")}
                    >
                        {offline === 'saved'
                            ? t('✓ Saved for offline')
                            : offline === 'saving'
                              ? t('Saving…')
                              : offline === 'failed'
                                ? t('Could not save, try again')
                                : t('⬇ Download for offline')}
                    </button>
                    {offline === 'saved' && (
                        <a href="/offline.html" className="text-sm text-pri hover:underline">
                            {t('Practise offline')}
                        </a>
                    )}
                </div>
                {studyAI && (
                    <fieldset className="mt-4 border-t border-line pt-4">
                        <legend className="sr-only">{t('Where the questions come from')}</legend>
                        <div className="grid gap-2 sm:grid-cols-2">
                            {[
                                {
                                    on: false,
                                    name: t('Chosen for you'),
                                    text: t(
                                        'New questions first, with mistakes that are due again, at your level. Starts at once.',
                                    ),
                                },
                                {
                                    on: true,
                                    name: t('Made by AI'),
                                    text: t(
                                        'Past exam questions first, where we have them, with their board and year. AI writes the rest. Larger sets take a few minutes, with a daily limit.',
                                    ),
                                },
                            ].map((o) => (
                                <label
                                    key={o.name}
                                    className={`flex cursor-pointer items-start gap-2 rounded-xl border p-3 text-sm ${ai === o.on ? 'border-pri bg-pri-soft' : 'border-line'}`}
                                >
                                    <input
                                        type="radio"
                                        name="source"
                                        className="mt-0.5 size-4 accent-[var(--color-pri)]"
                                        checked={ai === o.on}
                                        onChange={() => setAI(o.on)}
                                    />
                                    <span>
                                        <span className="font-semibold">{o.name}</span>
                                        <span className="block text-mute">{o.text}</span>
                                    </span>
                                </label>
                            ))}
                        </div>
                    </fieldset>
                )}
                {errors.ai_chapter_ids && <p className="mt-3 text-sm text-bad">{errors.ai_chapter_ids}</p>}
                {errors.subject_ids && <p className="mt-3 text-sm text-bad">{errors.subject_ids}</p>}
            </section>

            {wholeBook && (
                <Link
                    href={`/books/${subject.slug}`}
                    className="card mt-4 flex items-center gap-4 p-4 outline-none hover:border-pri/60 focus-visible:ring-2 focus-visible:ring-pri/40"
                >
                    <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-pri-soft text-pri">
                        <Icon name="book" className="size-6" />
                    </span>
                    <span className="min-w-0 flex-1">
                        <span className="block font-semibold">{t('Open the full NCTB textbook')}</span>
                        <span className="block text-sm text-mute">
                            {t(
                                'Reading one chapter at a time is coming to this subject. For now, find your chapter in the contents of the full book.',
                            )}
                        </span>
                    </span>
                    <span className="text-pri" aria-hidden="true">
                        →
                    </span>
                </Link>
            )}

            {chapters.length === 0 ? (
                <EmptyState
                    text={t('The chapters of this subject are being added.')}
                    href="/dashboard"
                    action={t('Other subjects')}
                />
            ) : (
                <>
                    <div className="mt-8 mb-3 flex flex-wrap items-center justify-between gap-2">
                        <h2 className="text-lg font-semibold">{t('Chapters')}</h2>
                        {available.length > 1 && (
                            <button
                                type="button"
                                className="btn-soft"
                                aria-expanded={several}
                                onClick={() => {
                                    setSeveral(!several);
                                    setPicked([]);
                                }}
                            >
                                {several ? t('Cancel') : t('Practise several together')}
                            </button>
                        )}
                    </div>
                    {important.length > 0 && !several && (
                        <div className="mb-3">
                            <button
                                type="button"
                                className="btn-pri w-full sm:w-auto"
                                disabled={busy}
                                onClick={() => practise(important.map((c) => c.id))}
                            >
                                {t('Practise the important chapters')}
                            </button>
                            <p className="mt-1.5 text-sm text-mute">
                                {t('Start with these before the exam, then study the other chapters too.')}
                            </p>
                        </div>
                    )}
                    <ul className="space-y-3">
                        {chapters.map((c) => {
                            const empty = (c.questions_count ?? 0) === 0;
                            const own = cards.filter((k) => k.chapter_id === c.id);
                            const readable = own.length > 0 || !!c.sheet_updated_at;
                            const level = levelOf(c);
                            const score = Math.round(mastery[c.id]?.score ?? 0);

                            return (
                                <li key={c.id} className="card p-4">
                                    <div className="flex items-center gap-3">
                                        {several && (
                                            <input
                                                type="checkbox"
                                                aria-label={t('Select {0}', c.name)}
                                                disabled={empty}
                                                checked={picked.includes(c.id)}
                                                onChange={(e) =>
                                                    setPicked(
                                                        e.target.checked
                                                            ? [...picked, c.id]
                                                            : picked.filter((x) => x !== c.id),
                                                    )
                                                }
                                                className="size-5 shrink-0 accent-[var(--color-pri)]"
                                            />
                                        )}
                                        <span
                                            className={`grid size-11 shrink-0 place-items-center rounded-xl border font-bold ${levelStyle[level]}`}
                                        >
                                            {level === 4 ? '★' : c.number}
                                        </span>
                                        <div className="min-w-0 flex-1">
                                            <h3 className="font-semibold leading-snug">{c.name}</h3>
                                            {c.importance > 0 && (
                                                <span
                                                    className={`chip my-1 ${c.importance === 2 ? 'bg-sun text-sun-ink' : 'bg-pri-soft text-pri'}`}
                                                >
                                                    {c.importance === 2 ? t('Most important') : t('Important')}
                                                </span>
                                            )}
                                            <p className="text-sm text-mute">
                                                {empty
                                                    ? t('Questions coming soon')
                                                    : t(
                                                          '{0} · {1} questions',
                                                          say(...(levels[level] ?? ['Not started', 'শুরু হয়নি'])),
                                                          c.questions_count,
                                                      )}
                                                {fromBook && !c.has_reading && (
                                                    <> · {t('Questions only, not in the textbook')}</>
                                                )}
                                            </p>
                                        </div>
                                        {level > 0 && (
                                            <span className="shrink-0 text-sm font-semibold text-mute">{score}%</span>
                                        )}
                                    </div>
                                    {level > 0 && (
                                        <div
                                            className="mt-3 h-1.5 overflow-hidden rounded-full bg-line"
                                            aria-hidden="true"
                                        >
                                            <div
                                                className={`h-full rounded-full ${level >= 3 ? 'bg-ok' : 'bg-warn'}`}
                                                style={{ width: `${score}%` }}
                                            />
                                        </div>
                                    )}
                                    {!several && (
                                        <div
                                            className={`mt-3 grid gap-2 ${c.has_reading || readable || wholeBook ? 'grid-cols-3' : 'grid-cols-2'}`}
                                        >
                                            {c.has_reading ? (
                                                <Link href={`/read/${c.id}`} className={action}>
                                                    <Icon name="book" className="size-5" />
                                                    <span>{t('Read')}</span>
                                                </Link>
                                            ) : readable ? (
                                                <button
                                                    type="button"
                                                    className={action}
                                                    aria-expanded={reading === c.id}
                                                    onClick={() => setReading(reading === c.id ? null : c.id)}
                                                >
                                                    <Icon name="book" className="size-5" />
                                                    <span>{t('Read')}</span>
                                                </button>
                                            ) : wholeBook ? (
                                                <Link href={`/books/${subject.slug}`} className={action}>
                                                    <Icon name="book" className="size-5" />
                                                    <span>{t('Full book')}</span>
                                                </Link>
                                            ) : null}
                                            <button
                                                type="button"
                                                className={action}
                                                disabled={(empty && !ai) || busy}
                                                onClick={() => practise([c.id])}
                                            >
                                                <Icon name="pen" className="size-5" />
                                                <span>{t('Practise')}</span>
                                            </button>
                                            <button
                                                type="button"
                                                className={action}
                                                disabled={(empty && !ai) || busy}
                                                onClick={() => test(c)}
                                            >
                                                <Icon name="timer" className="size-5" />
                                                <span>{t('Test')}</span>
                                            </button>
                                        </div>
                                    )}
                                    {!several && (creative[c.id] ?? 0) > 0 && (
                                        <Link
                                            href={`/creative?subject=${subject.slug}&chapter=${c.number}`}
                                            className="mt-3 inline-block text-sm font-medium text-pri hover:underline"
                                        >
                                            {t('Creative questions (CQ)')}: {creative[c.id]}
                                        </Link>
                                    )}
                                    {!several && reading === c.id && (
                                        <div className="mt-4 space-y-3 border-t border-line pt-4">
                                            {c.sheet_updated_at && (
                                                <a
                                                    href={`/sheets/${c.id}`}
                                                    target="_blank"
                                                    rel="noreferrer"
                                                    className="btn-soft w-full"
                                                >
                                                    {t('📄 Formula and summary sheet (PDF)')}
                                                </a>
                                            )}
                                            {own.map((k) => (
                                                <ConceptCard key={k.id} card={k} title={k.topic} />
                                            ))}
                                        </div>
                                    )}
                                </li>
                            );
                        })}
                    </ul>
                    {several && (
                        <div
                            data-bottom-bar
                            className="sticky bottom-[calc(var(--tabbar)+0.75rem)] z-20 mt-4 lg:bottom-4"
                        >
                            <button
                                type="button"
                                className="btn-pri w-full py-3 text-base shadow-lg"
                                disabled={busy || picked.length === 0}
                                onClick={() => practise(picked)}
                            >
                                {picked.length === 0
                                    ? t('Tick the chapters you want')
                                    : t('Practise {0} chapter{1}', picked.length, picked.length > 1 ? 's' : '')}
                            </button>
                        </div>
                    )}
                </>
            )}
        </AppLayout>
    );
}
