import { Link } from '@inertiajs/react';
import LabView from '@/components/LabView';
import type { LabStage, LabSubject } from '@/lab/engine';
import AdminLayout from '@/layouts/AdminLayout';

const stages: [LabStage, string][] = [
    ['ssc', 'SSC'],
    ['hsc', 'HSC'],
    ['adm', 'Admission'],
];

export default function LabPreview({
    stage,
    subjects,
    readings,
}: {
    stage: LabStage;
    subjects: LabSubject[];
    readings: number;
}) {
    return (
        <AdminLayout title="Science lab preview">
            <h1 className="font-display text-3xl font-bold">Science lab preview</h1>
            <p className="mt-1 mb-4 text-mute">
                What students see, also while the lab is off. Nothing you do here is counted, and there is no limit.
            </p>
            <nav className="mb-3 flex flex-wrap items-center gap-2" aria-label="Class">
                {stages.map(([key, name]) => (
                    <Link
                        key={key}
                        href={`/admin/lab/preview?stage=${key}`}
                        aria-current={key === stage ? 'page' : undefined}
                        className={key === stage ? 'btn-pri' : 'btn-soft'}
                    >
                        {name}
                    </Link>
                ))}
                <Link href="/admin/lab" className="btn-soft ml-auto">
                    Lab settings
                </Link>
            </nav>
            <LabView
                key={stage}
                stage={stage}
                subjects={subjects.filter((s) => s.experiments.length > 0)}
                negative={0.25}
                readings={readings}
            />
        </AdminLayout>
    );
}
