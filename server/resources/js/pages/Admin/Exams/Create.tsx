import { Link } from '@inertiajs/react';
import ExamDetails from '@/components/ExamDetails';
import AdminLayout from '@/layouts/AdminLayout';
import type { Track } from '@/types';

export default function Create({ tracks }: { tracks: Track[] }) {
    return (
        <AdminLayout title="New exam">
            <Link href="/admin/exams" className="text-sm text-mute hover:text-ink">
                ← Exams
            </Link>
            <h1 className="mt-2 text-2xl font-bold">New exam</h1>
            <p className="mt-1 text-sm text-mute">Save the details first. You pick the questions on the next page.</p>
            <div className="mt-4 max-w-3xl">
                <ExamDetails
                    initial={{
                        title: '',
                        description: '',
                        kind: 'live',
                        track_id: '',
                        duration_minutes: 30,
                        negative_mark: 0.25,
                        starts_at: '',
                        ends_at: '',
                        shuffle_questions: true,
                        shuffle_options: true,
                        entry_minutes: 0,
                        one_device: false,
                    }}
                    tracks={tracks}
                    action="/admin/exams"
                    method="post"
                    submit="Save and add questions"
                />
            </div>
        </AdminLayout>
    );
}
