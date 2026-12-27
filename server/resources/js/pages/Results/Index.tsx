import { place } from '@/lang/places';
import Pager, { usePages } from '@/components/Pager';
import { Form, router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import Icon from '@/components/Icon';
import { dateLocale, t } from '@/lib/lang';
import EmptyState from '@/components/EmptyState';
import AppLayout from '@/layouts/AppLayout';
import { resultKindText, type Paginated, type ResultSource, type SavedResult } from '@/types';

interface Listed extends ResultSource {
    pdf_url: string | null;
}

interface Check {
    result_id: number;
    roll: string;
    outcome: 'passed' | 'not_found';
}

const exams = ['SSC', 'HSC', 'Dakhil', 'Alim', 'JSC'] as const;
const outcomeText: Record<string, string> = {
    passed: t('Passed'),
    not_found: t('Roll not in the list'),
};

export default function Index({
    sources,
    saved,
    sites,
    sms_boards,
    sms_number,
}: {
    sources: Paginated<Listed>;
    saved: SavedResult[];
    sites: { name: string; url: string }[];
    sms_boards: { code: string; name: string }[];
    sms_number: string;
}) {
    const { flash } = usePage();
    const check = (flash as { check?: Check }).check ?? null;

    return (
        <AppLayout title={t('Results')}>
            <h1 className="text-2xl font-bold">{t('Results')}</h1>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'Every result here comes from its official source. Prostuti never copies results from unofficial sites.',
                )}
            </p>

            <div className="mt-6 grid gap-6 lg:grid-cols-[1fr_340px]">
                <div className="min-w-0 space-y-6">
                    <section data-list>
                        <h2 className="mb-3 text-lg font-semibold">{t('Published results')}</h2>
                        {sources.data.length === 0 ? (
                            <EmptyState
                                icon="award"
                                text={t('No results published yet. You will get a notice when one is out.')}
                                className=""
                            />
                        ) : (
                            <ul className="space-y-3">
                                {sources.data.map((s) => (
                                    <li key={s.id}>
                                        <Source source={s} check={check?.result_id === s.id ? check : null} />
                                    </li>
                                ))}
                            </ul>
                        )}
                        <Pager page={sources} />
                    </section>

                    <BoardHelper sites={sites} boards={sms_boards} number={sms_number} />
                </div>

                <MyResults saved={saved} />
            </div>
        </AppLayout>
    );
}

function Source({ source, check }: { source: Listed; check: Check | null }) {
    return (
        <article className="card p-5">
            <div className="flex flex-wrap items-center gap-2 text-xs text-mute">
                <span className="chip bg-pri-soft text-pri">{resultKindText[source.kind] ?? source.kind}</span>
                {source.result_date && (
                    <span>
                        {t(
                            'Result date {0}',
                            new Date(source.result_date).toLocaleDateString(dateLocale, {
                                timeZone: 'Asia/Dhaka',
                                day: 'numeric',
                                month: 'long',
                                year: 'numeric',
                            }),
                        )}
                    </span>
                )}
            </div>
            <h3 className="mt-2 font-semibold">{source.title}</h3>
            {source.note && <p className="mt-1 whitespace-pre-line text-sm">{source.note}</p>}

            {source.rolls_count > 0 && (
                <Form
                    action={`/results/${source.id}/checks`}
                    method="post"
                    options={{ preserveScroll: true }}
                    className="mt-4 flex flex-wrap items-start gap-2"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="min-w-40 flex-1">
                                <label className="sr-only" htmlFor={`roll-${source.id}`}>
                                    {t('Roll number')}
                                </label>
                                <input
                                    id={`roll-${source.id}`}
                                    name="roll"
                                    inputMode="numeric"
                                    autoComplete="off"
                                    placeholder={t('Your roll number')}
                                    className="field"
                                />
                                {errors.roll && <p className="mt-1 text-sm text-bad">{errors.roll}</p>}
                            </div>
                            <button className="btn-pri" disabled={processing}>
                                {t('Check')}
                            </button>
                        </>
                    )}
                </Form>
            )}
            {check && (
                <p
                    role="status"
                    className={`mt-3 rounded-xl p-3 text-sm font-medium ${check.outcome === 'passed' ? 'bg-ok-soft text-ok' : 'bg-warn-soft text-warn'}`}
                >
                    {t(
                        'Roll {0}: {1}',
                        check.roll,
                        check.outcome === 'passed'
                            ? t('passed. Congratulations!')
                            : t('not in this list. Check the number, and confirm with the official PDF.'),
                    )}
                </p>
            )}

            <div className="mt-4 flex flex-wrap gap-2 text-sm">
                {source.official_url && (
                    <a href={source.official_url} target="_blank" rel="noopener noreferrer" className="btn-soft py-2">
                        {t('Official page ↗')}
                    </a>
                )}
                {source.pdf_url && (
                    <a href={source.pdf_url} target="_blank" rel="noopener noreferrer" className="btn-soft py-2">
                        {t('Result PDF ↗')}
                    </a>
                )}
            </div>
        </article>
    );
}

function BoardHelper({
    sites,
    boards,
    number,
}: {
    sites: { name: string; url: string }[];
    boards: { code: string; name: string }[];
    number: string;
}) {
    const [exam, setExam] = useState<string>('SSC');
    const [board, setBoard] = useState('DHA');
    const [roll, setRoll] = useState('');
    const [year, setYear] = useState(String(new Date().getFullYear()));
    const [outcome, setOutcome] = useState('');
    const sms = `${exam.toUpperCase()} ${board} ${roll || '<roll>'} ${year}`;
    const boardName = boards.find((b) => b.code === board)?.name ?? board;

    return (
        <section className="card p-5">
            <h2 className="text-lg font-semibold">{t('SSC, HSC and equivalent results')}</h2>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'The education boards publish these on their own site, which asks you to type a small code. Prostuti never fills that in for you. Here is the quickest way to check.',
                )}
            </p>

            <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-4">
                <label className="text-sm">
                    <span className="label">{t('Exam')}</span>
                    <select className="field" value={exam} onChange={(e) => setExam(e.target.value)}>
                        {exams.map((x) => (
                            <option key={x} value={x}>
                                {t(x)}
                            </option>
                        ))}
                    </select>
                </label>
                <label className="text-sm">
                    <span className="label">{t('Board')}</span>
                    <select className="field" value={board} onChange={(e) => setBoard(e.target.value)}>
                        {boards.map((b) => (
                            <option key={b.code} value={b.code}>
                                {place(b.name)}
                            </option>
                        ))}
                    </select>
                </label>
                <label className="text-sm">
                    <span className="label">{t('Roll')}</span>
                    <input
                        className="field"
                        inputMode="numeric"
                        value={roll}
                        onChange={(e) => setRoll(e.target.value.replace(/\D/g, '').slice(0, 10))}
                    />
                </label>
                <label className="text-sm">
                    <span className="label">{t('Year')}</span>
                    <input
                        className="field"
                        inputMode="numeric"
                        value={year}
                        onChange={(e) => setYear(e.target.value.replace(/\D/g, '').slice(0, 4))}
                    />
                </label>
            </div>

            <div className="mt-4 grid gap-3 sm:grid-cols-2">
                <div className="rounded-xl bg-bg p-4">
                    <p className="text-sm font-semibold">{t("1. On the board's site")}</p>
                    <p className="mt-1 text-xs text-mute">
                        {t(
                            'Choose {0}, {1}, {2}, type roll {3} and the code shown.',
                            exam,
                            year,
                            boardName,
                            roll || t('your roll'),
                        )}
                    </p>
                    <div className="mt-3 flex flex-col gap-2">
                        {sites.map((s) => (
                            <a
                                key={s.url}
                                href={s.url}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="text-sm font-medium text-pri hover:underline"
                            >
                                {s.name} ↗
                            </a>
                        ))}
                    </div>
                </div>
                <div className="rounded-xl bg-bg p-4">
                    <p className="text-sm font-semibold">{t('2. Or by SMS (GPA only)')}</p>
                    <p className="mt-2 rounded-lg border border-line bg-card px-3 py-2 font-mono text-sm">{sms}</p>
                    <p className="mt-1 text-xs text-mute">{t('Send to {0}. Normal SMS charges apply.', number)}</p>
                    {roll && (
                        <a
                            href={`sms:${number}?body=${encodeURIComponent(sms)}`}
                            className="btn-soft mt-3 inline-flex py-2 lg:hidden"
                        >
                            {t('Open in messages')}
                        </a>
                    )}
                </div>
            </div>

            <Form
                action="/my-results"
                method="post"
                options={{ preserveScroll: true }}
                resetOnSuccess
                onSuccess={() => setOutcome('')}
                className="mt-4 flex flex-wrap items-end gap-2 border-t border-line pt-4"
            >
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="title" value={`${exam} ${year}, ${boardName} board`} />
                        <input type="hidden" name="roll" value={roll} />
                        <label className="min-w-40 flex-1 text-sm">
                            <span className="label">{t('Got your result? Save it')}</span>
                            <input
                                name="outcome"
                                className="field"
                                placeholder={t('For example GPA 5.00')}
                                value={outcome}
                                onChange={(e) => setOutcome(e.target.value)}
                            />
                        </label>
                        <button className="btn-soft" disabled={processing || !roll || !outcome}>
                            {t('Save to My results')}
                        </button>
                        {(errors.roll || errors.outcome) && (
                            <p className="w-full text-sm text-bad">{errors.roll ?? errors.outcome}</p>
                        )}
                    </>
                )}
            </Form>
        </section>
    );
}

function MyResults({ saved }: { saved: SavedResult[] }) {
    const { shown, pager } = usePages(saved, 10);

    return (
        <aside className="card h-fit p-5 print:border-0 print:shadow-none lg:sticky lg:top-20">
            <div className="flex items-center justify-between gap-2">
                <h2 className="font-semibold">{t('My results')}</h2>
                {saved.length > 0 && (
                    <button className="text-sm text-pri hover:underline print:hidden" onClick={() => window.print()}>
                        {t('Save as PDF')}
                    </button>
                )}
            </div>
            {saved.length === 0 ? (
                <p className="mt-2 text-sm text-mute">
                    {t('Results you check or save appear here, on phone and web.')}
                </p>
            ) : (
                <ul className="mt-3 divide-y divide-line">
                    {shown.map((r) => (
                        <li key={r.id} className="flex items-start gap-3 py-3">
                            <Icon name="award" className="mt-0.5 size-5 text-pri" />
                            <div className="min-w-0 flex-1">
                                <p className="text-sm font-medium">{r.title}</p>
                                <p className="text-xs text-mute">
                                    {t('Roll {0} · {1}', r.roll, outcomeText[r.outcome] ?? r.outcome)}
                                </p>
                            </div>
                            <button
                                className="text-xs text-mute hover:text-bad print:hidden"
                                aria-label={t('Remove {0}', r.title)}
                                onClick={() => router.delete(`/my-results/${r.id}`, { preserveScroll: true })}
                            >
                                <Icon name="close" className="size-4" />
                            </button>
                        </li>
                    ))}
                </ul>
            )}
            {pager}
        </aside>
    );
}
