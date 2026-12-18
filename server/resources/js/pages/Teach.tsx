import { useForm } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import AppLayout from '@/layouts/AppLayout';

interface Application {
    status: string;
    school?: { name_en: string; name_bn: string };
}

export default function Teach({
    application,
    subjects,
}: {
    application: Application | null;
    subjects: { id: number; name_en: string; name_bn: string }[];
}) {
    const form = useForm<{ school_id: number | null; subject_id: number | null; note: string }>({
        school_id: null,
        subject_id: null,
        note: '',
    });
    const [q, setQ] = useState('');
    const [found, setFound] = useState<{ id: number; name_en: string; district: string }[]>([]);
    const [schoolName, setSchoolName] = useState('');

    useEffect(() => {
        if (q.trim().length < 2) return;
        const t = setTimeout(() => {
            fetch(`/school-search?q=${encodeURIComponent(q)}`, { headers: { Accept: 'application/json' } })
                .then((r) => r.json())
                .then((d) => setFound(d.schools ?? []))
                .catch(() => setFound([]));
        }, 250);
        return () => clearTimeout(t);
    }, [q]);

    const status: Record<string, string> = {
        pending: 'We are checking your details. · আমরা তোমার তথ্য যাচাই করছি।',
        approved: 'You are an approved teacher. Open your classes from the admin panel. · তুমি অনুমোদিত শিক্ষক।',
        rejected: 'We could not approve this application. You can apply again with your school details.',
    };

    return (
        <AppLayout title="Teach on Prostuti">
            <div className="mx-auto max-w-xl">
                <h1 className="text-2xl font-bold">Teach on Prostuti · শিক্ষক হিসেবে যোগ দিন</h1>
                <p className="mt-1 text-sm text-mute">
                    Teachers open classes with an invite code, set practice and mock tests with due dates, follow every
                    student&apos;s progress and write questions for review. It is free.
                </p>
                {application && <p className="card mt-4 p-4 text-sm">{status[application.status]}</p>}
                {application?.status !== 'approved' && (
                    <form
                        className="card mt-4 grid gap-3 p-4 text-sm"
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.post('/teach');
                        }}
                    >
                        <label className="block">
                            <span className="font-medium">Your school · তোমার স্কুল</span>
                            <input
                                className="field mt-1"
                                placeholder="Search by name or EIIN"
                                value={schoolName || q}
                                onChange={(e) => {
                                    setSchoolName('');
                                    form.setData('school_id', null);
                                    setQ(e.target.value);
                                }}
                            />
                        </label>
                        {!form.data.school_id && found.length > 0 && (
                            <ul className="divide-y divide-line rounded border border-line">
                                {found.map((s) => (
                                    <li key={s.id}>
                                        <button
                                            type="button"
                                            className="w-full p-2 text-left hover:bg-pri-soft"
                                            onClick={() => {
                                                form.setData('school_id', s.id);
                                                setSchoolName(s.name_en);
                                            }}
                                        >
                                            {s.name_en} <span className="text-xs text-mute">{s.district}</span>
                                        </button>
                                    </li>
                                ))}
                            </ul>
                        )}
                        <label className="block">
                            <span className="font-medium">Subject you teach · বিষয়</span>
                            <select
                                className="field mt-1"
                                value={form.data.subject_id ?? ''}
                                onChange={(e) =>
                                    form.setData('subject_id', e.target.value ? Number(e.target.value) : null)
                                }
                            >
                                <option value="">—</option>
                                {subjects.map((s) => (
                                    <option key={s.id} value={s.id}>
                                        {s.name_en} · {s.name_bn}
                                    </option>
                                ))}
                            </select>
                        </label>
                        <label className="block">
                            <span className="font-medium">Anything we should know (optional)</span>
                            <textarea
                                className="field mt-1"
                                rows={3}
                                value={form.data.note}
                                onChange={(e) => form.setData('note', e.target.value)}
                            />
                        </label>
                        {Object.values(form.errors).length > 0 && (
                            <p className="text-bad">{Object.values(form.errors).join(' ')}</p>
                        )}
                        <button className="btn-pri" disabled={form.processing || !form.data.school_id}>
                            Apply · আবেদন করো
                        </button>
                    </form>
                )}
            </div>
        </AppLayout>
    );
}
