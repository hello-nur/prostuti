import { useState } from 'react';
import { say, t } from '@/lib/lang';
import { place } from '@/lang/places';
import type { PaperLink } from '@/types';

/** How many boards hold SSC and HSC, which is when a list of them can say "all boards". */
const generalBoards = [
    'Dhaka',
    'Rajshahi',
    'Cumilla',
    'Jashore',
    'Chattogram',
    'Barishal',
    'Sylhet',
    'Dinajpur',
    'Mymensingh',
];

/** boardNames says whose papers a page has; "Some boards" is a page whose boards nobody has noted yet. */
export function boardNames(boards: string[]): string {
    if (boards.includes('Some boards')) return t('open to see the boards');
    if (boards.includes('All boards') || generalBoards.every((b) => boards.includes(b))) return t('All boards');
    const missing = generalBoards.filter((b) => !boards.includes(b));
    if (missing.length <= 3) return t('All boards except {0}', missing.map(place).join(', '));
    return boards.map(place).join(', ');
}

/** Board question papers on other sites: one card for each subject of the chosen year, naming its source. */
export default function PaperLinks({ papers }: { papers: PaperLink[] }) {
    const years = [...new Set(papers.map((p) => p.year))];
    const [picked, setPicked] = useState(0);
    const year = years.includes(picked) ? picked : years[0];
    const levels = new Set(papers.map((p) => p.level));
    if (papers.length === 0) return null;

    return (
        <section className="mt-6">
            <h2 className="text-lg font-bold">{t('Past board papers by subject')}</h2>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'These open on another study site, which is named on each one. The boards do not check them, so trust your book if an answer looks wrong.',
                )}
            </p>
            <div className="mt-3 flex flex-wrap gap-2" role="group" aria-label={t('Year')}>
                {years.map((y) => (
                    <button
                        key={y}
                        type="button"
                        className={`${y === year ? 'btn-pri' : 'btn-soft'} px-4 py-2`}
                        aria-pressed={y === year}
                        onClick={() => setPicked(y)}
                    >
                        {y}
                    </button>
                ))}
            </div>
            <ul className="mt-4 grid gap-3 sm:grid-cols-2">
                {papers
                    .filter((p) => p.year === year)
                    .map((p) => (
                        <li key={p.id}>
                            <a
                                href={p.link}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="card flex h-full items-start gap-3 p-4 hover:border-pri"
                            >
                                <span className="min-w-0 flex-1">
                                    <span className="block font-semibold">
                                        {say(p.subject_en, p.subject_bn)}
                                        {levels.size > 1 && ` · ${p.level === 'ssc' ? t('SSC') : t('HSC')}`}
                                    </span>
                                    {p.mcq_boards.length > 0 && (
                                        <span className="mt-1 block text-sm">
                                            <b className="font-medium">{t('Multiple choice')}:</b>{' '}
                                            {boardNames(p.mcq_boards)}
                                        </span>
                                    )}
                                    {p.cq_boards.length > 0 && (
                                        <span className="mt-1 block text-sm">
                                            <b className="font-medium">{t('Written')}:</b> {boardNames(p.cq_boards)}
                                        </span>
                                    )}
                                    <span className="mt-1 block text-sm text-mute">
                                        {t('Source: {0}', p.source_name)}
                                    </span>
                                </span>
                                <span className="shrink-0 text-sm font-medium text-pri">{t('Open ↗')}</span>
                            </a>
                        </li>
                    ))}
            </ul>
        </section>
    );
}
