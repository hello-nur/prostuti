import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { t } from '@/lib/lang';
import type { SharedProps } from '@/types';

type Version = 'bn' | 'en';

/** The version of the curriculum the signed-in student studies in. */
export const useVersion = (): Version => usePage<SharedProps>().props.auth.user?.study_version ?? 'bn';

// The levels NCTB has an English version for, Class 1 to 12, as in models/version.go.
const englishLevels = ['primary', 'junior', 'ssc', 'hsc'];

/** Whether the student can choose a version: in Class 1 to 12, or before they pick a group. */
export function useHasVersions(): boolean {
    const level = usePage<SharedProps>().props.auth.user?.level;
    return !level || englishLevels.includes(level);
}

/**
 * Changes the version, Bangla or English, that questions and chapters are shown in. Menus keep their own language.
 * It draws nothing for groups that have one version, such as job exams and admission.
 */
export default function VersionSwitch({
    className = '',
    short = false,
}: {
    className?: string;
    /** Leaves out the word "version" on a phone, where the row has little room. */
    short?: boolean;
}) {
    const version = useVersion();
    const offered = useHasVersions();
    const [busy, setBusy] = useState(false);
    if (!offered) return null;

    return (
        <div
            role="group"
            aria-label={t('Choose your version')}
            className={`inline-flex shrink-0 rounded-xl bg-line/60 p-1 ${className}`}
        >
            {(['bn', 'en'] as const).map((key) => (
                <button
                    key={key}
                    type="button"
                    aria-pressed={key === version}
                    disabled={busy}
                    onClick={() =>
                        key !== version &&
                        router.put(
                            '/study-version',
                            { version: key },
                            {
                                preserveScroll: true,
                                preserveState: true,
                                onStart: () => setBusy(true),
                                onFinish: () => setBusy(false),
                            },
                        )
                    }
                    className={`flex-1 rounded-lg px-3 py-1.5 text-sm font-semibold whitespace-nowrap outline-none focus-visible:ring-2 focus-visible:ring-pri/40 ${
                        key === version ? 'bg-card text-pri shadow-sm' : 'text-mute hover:text-ink'
                    }`}
                >
                    <VersionName version={key} short={short} />
                </button>
            ))}
        </div>
    );
}

export function VersionName({ version, short }: { version: Version; short: boolean }) {
    const full = version === 'bn' ? t('Bangla version') : t('English version');
    if (!short) return full;

    return (
        <>
            <span className="sm:hidden">{version === 'bn' ? t('Bangla') : t('English')}</span>
            <span className="max-sm:hidden">{full}</span>
        </>
    );
}

/**
 * The version switch with a line that says what it changes, for the profile and the first steps. Give the level being
 * picked where it is not saved yet.
 */
export function VersionCard({ level, className = '' }: { level?: string; className?: string }) {
    const offered = useHasVersions();
    if (!offered || (level && !englishLevels.includes(level))) return null;

    return (
        <section className={`card flex flex-wrap items-center justify-between gap-3 p-5 sm:px-6 ${className}`}>
            <div className="min-w-0">
                <h2 className="text-lg font-semibold">{t('Your version')}</h2>
                <p className="mt-0.5 text-sm text-mute">
                    {t('Questions, chapters and tests come in this version, like your textbooks.')}
                </p>
            </div>
            <VersionSwitch />
        </section>
    );
}
