import { Head, Link, router, usePage } from '@inertiajs/react';
import LabView from '@/components/LabView';
import { SiteFooter, SiteHeader } from '@/components/SiteChrome';
import type { LabLeft, LabStage, LabSubject } from '@/lab/engine';
import { digits, t } from '@/lib/lang';
import { send } from '@/lib/notifications';
import type { SharedProps } from '@/types';

const stages: [LabStage, string][] = [
    ['ssc', t('SSC')],
    ['hsc', t('HSC')],
    ['adm', t('Admission')],
];

const count = async (subject: string) => (await send<{ left: LabLeft }>('POST', '/try-lab', { subject }))?.left ?? null;

/** The 3D lab for people without an account: a few practices a day, then an invitation to make one. */
export default function TryLab({
    stage,
    subjects,
    negative,
    readings,
    per_day,
    free_per_day,
}: {
    stage: LabStage;
    subjects: LabSubject[];
    negative: number;
    readings: number;
    per_day: number;
    /** 0 is no limit for the whole lab, though a subject may still have its own. */
    free_per_day: number;
}) {
    const signedIn = !!usePage<SharedProps>().props.auth.user;
    const open = subjects.filter((s) => s.experiments.length > 0);

    return (
        <div className="student flex min-h-dvh flex-col">
            <Head title={t('3D science lab · Prostuti')}>
                <meta
                    name="description"
                    content={t(
                        'Mix chemicals, swing a pendulum and look inside a cell in a free 3D lab for SSC, HSC and admission students. No account needed.',
                    )}
                />
            </Head>
            <SiteHeader />
            <main className="mx-auto w-full max-w-6xl flex-1 px-4 pt-6 pb-12">
                <h1 className="font-display text-3xl font-bold sm:text-4xl">{t('3D science lab')}</h1>
                <p className="mt-1 text-mute">
                    {t('Mix, measure and look around in 3D. This is a simulation: never try these at home.')}
                </p>
                <nav className="my-4 flex flex-wrap items-center gap-2" aria-label={t('Your class')}>
                    {stages.map(([key, name]) => (
                        <Link
                            key={key}
                            href={`/try-lab?stage=${key}`}
                            preserveScroll
                            aria-current={key === stage ? 'page' : undefined}
                            className={key === stage ? 'btn-pri' : 'btn-soft'}
                        >
                            {name}
                        </Link>
                    ))}
                </nav>
                {open.length > 0 ? (
                    <LabView
                        key={stage}
                        stage={stage}
                        subjects={open}
                        negative={negative}
                        readings={readings}
                        onTry={count}
                        onMore={signedIn ? undefined : () => router.visit('/register')}
                        moreText={
                            free_per_day
                                ? t('Free account: {0} practices a day', digits(free_per_day))
                                : t('Create a free account')
                        }
                    />
                ) : (
                    <p className="card p-6 text-center text-mute">
                        {t('The lab has nothing for this class yet. Choose another class.')}
                    </p>
                )}
                {!signedIn && (
                    <div className="card mt-6 flex flex-wrap items-center justify-between gap-4 p-5">
                        <div>
                            <p className="font-display text-xl font-bold">{t('Do more with a free account')}</p>
                            <p className="mt-1 text-mute">
                                <b className="text-ink">
                                    {free_per_day
                                        ? t(
                                              'Practices a day: {0} without an account, {1} with a free account.',
                                              digits(per_day),
                                              digits(free_per_day),
                                          )
                                        : t(
                                              'Practices a day: {0} without an account, more with a free account.',
                                              digits(per_day),
                                          )}
                                </b>{' '}
                                {t('An account also gives you questions, mock tests and your progress.')}
                            </p>
                        </div>
                        <div className="flex flex-wrap gap-2">
                            <Link href="/register" className="btn-pri">
                                {t('Create a free account')}
                            </Link>
                            <Link href="/login" className="btn-soft">
                                {t('Sign in')}
                            </Link>
                        </div>
                    </div>
                )}
            </main>
            <SiteFooter />
        </div>
    );
}
