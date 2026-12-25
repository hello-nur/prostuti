import { useState } from 'react';
import Icon from '@/components/Icon';
import { boardNames } from '@/components/PaperLinks';
import { say, t } from '@/lib/lang';
import type { PaperLink } from '@/types';

/** Three taps to a real board paper: SSC or HSC, the subject, then the year, which opens on the site that has it. */
export default function PaperFinder({
    links,
    level,
    onLevel,
}: {
    links: PaperLink[];
    level: 'ssc' | 'hsc';
    onLevel: (level: 'ssc' | 'hsc') => void;
}) {
    const [subject, setSubject] = useState('');
    const pick = (next: string) => {
        setSubject(next);
        window.scrollTo(0, 0);
    };
    // The list was added in syllabus order, so a subject's first row says where it belongs.
    const subjects = [...links]
        .sort((a, b) => a.id - b.id)
        .filter((l, i, all) => all.findIndex((other) => other.subject_en === l.subject_en) === i);
    const papers = links.filter((l) => l.subject_en === subject);

    return (
        <section className="mt-5" aria-label={t('Board question papers')}>
            <div className="grid grid-cols-2 gap-2 sm:max-w-sm" role="group" aria-label={t('Exam')}>
                {(['ssc', 'hsc'] as const).map((l) => (
                    <button
                        key={l}
                        type="button"
                        className={`${l === level ? 'btn-pri' : 'btn-soft'} py-3 text-base`}
                        aria-pressed={l === level}
                        onClick={() => {
                            setSubject('');
                            onLevel(l);
                        }}
                    >
                        {l === 'ssc' ? t('SSC') : t('HSC')}
                    </button>
                ))}
            </div>

            {papers.length === 0 ? (
                <>
                    <h2 className="mt-6 text-lg font-bold">{t('Choose a subject')}</h2>
                    <ul className="mt-3 grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
                        {subjects.map((s) => (
                            <li key={s.id}>
                                <button
                                    type="button"
                                    className="card flex h-full w-full items-center gap-3 p-4 text-left font-semibold hover:border-pri"
                                    onClick={() => pick(s.subject_en)}
                                >
                                    <span className="grid size-9 shrink-0 place-items-center rounded-xl bg-pri-soft text-pri">
                                        <Icon name="book" />
                                    </span>
                                    {say(s.subject_en, s.subject_bn)}
                                </button>
                            </li>
                        ))}
                    </ul>
                </>
            ) : (
                <>
                    <div className="mt-6 flex flex-wrap items-center justify-between gap-2">
                        <h2 className="text-lg font-bold">{say(papers[0].subject_en, papers[0].subject_bn)}</h2>
                        <button type="button" className="btn-soft px-4 py-2" onClick={() => pick('')}>
                            {t('Change subject')}
                        </button>
                    </div>
                    <ul className="mt-3 grid gap-3 sm:grid-cols-2">
                        {papers.map((p) => (
                            <li key={p.id}>
                                <a
                                    href={p.link}
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    className="card flex h-full items-center gap-3 p-4 hover:border-pri"
                                >
                                    <span className="shrink-0 rounded-xl bg-pri-soft px-3 py-3 font-display text-lg font-bold text-pri tabular-nums">
                                        {p.year}
                                    </span>
                                    <span className="min-w-0 flex-1 text-sm">
                                        <Has label={t('Multiple choice')} boards={p.mcq_boards} />
                                        <Has label={t('Written')} boards={p.cq_boards} />
                                        <span className="block text-mute">{t('Source: {0}', p.source_name)}</span>
                                    </span>
                                    <span className="shrink-0 font-medium text-pri">{t('Open ↗')}</span>
                                </a>
                            </li>
                        ))}
                    </ul>
                    <p className="mt-3 text-sm text-mute">
                        {t(
                            'These open on another study site, which is named on each one. The boards do not check them, so trust your book if an answer looks wrong.',
                        )}
                    </p>
                </>
            )}
        </section>
    );
}

function Has({ label, boards }: { label: string; boards: string[] }) {
    if (boards.length === 0) return null;

    return (
        <span className="block">
            <b className="font-semibold">{label}</b>
            {!boards.includes('Some boards') && ` · ${boardNames(boards)}`}
        </span>
    );
}
