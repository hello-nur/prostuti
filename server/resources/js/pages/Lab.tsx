import { Link, router } from '@inertiajs/react';
import EmptyState from '@/components/EmptyState';
import LabView from '@/components/LabView';
import type { LabLeft, LabStage, LabSubject } from '@/lab/engine';
import AppLayout from '@/layouts/AppLayout';
import { t } from '@/lib/lang';
import { send } from '@/lib/notifications';

type Props =
    | { locked: true; subjects: [] }
    | { locked: false; subjects: LabSubject[]; stage: LabStage; negative: number; readings: number; more: boolean };

// The server knows the day in Bangladesh, so a practice done here has none.
async function count(subject: string, experiment: string) {
    const tries = [{ ref: Array.from(crypto.getRandomValues(new Uint32Array(3))).join('-'), subject, experiment }];
    return (await send<{ left: LabLeft }>('POST', '/lab/tries', { tries }))?.left ?? null;
}

export default function Lab(props: Props) {
    return (
        <AppLayout title={t('Science lab')} wide>
            <h1 className="font-display text-3xl font-bold">{t('Science lab')}</h1>
            <p className="mt-1 mb-4 text-mute">
                {t('Mix, measure and look around in 3D. This is a simulation: never try these at home.')}
            </p>
            {props.locked ? (
                <div className="card p-6 text-center">
                    <p className="font-medium">{t('The science lab comes with Prostuti Plus.')}</p>
                    <Link href="/plus" className="btn-pri mt-4">
                        {t('See Prostuti Plus')}
                    </Link>
                </div>
            ) : props.subjects.some((s) => s.experiments.length > 0) ? (
                <LabView
                    stage={props.stage}
                    subjects={props.subjects.filter((s) => s.experiments.length > 0)}
                    negative={props.negative}
                    readings={props.readings}
                    onTry={count}
                    onMore={props.more ? () => router.visit('/plus') : undefined}
                />
            ) : (
                <EmptyState
                    icon="flask"
                    text={t('The science lab is not open for your group right now.')}
                    href="/dashboard"
                    action={t('Back to home')}
                />
            )}
        </AppLayout>
    );
}
