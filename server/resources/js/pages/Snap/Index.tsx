import { Link, useForm } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';

interface Snap {
    id: number;
    status: string;
    read: string | null;
    created_at: string;
}

export default function SnapIndex({
    recent,
    used,
    limit,
    closed,
}: {
    recent: Snap[];
    used: number;
    limit: number;
    closed: string;
}) {
    const form = useForm({ photo: null as File | null, language: 'bn' });

    return (
        <AppLayout title="Snap a question">
            <h1 className="text-2xl font-bold">Snap a question · প্রশ্নের ছবি তোলো</h1>
            <p className="mt-1 text-sm text-mute">
                Photograph a question from any book. You get a step-by-step explanation and three similar questions to
                practise. {limit > 0 && `${Math.max(limit - used, 0)} of ${limit} left today.`}
            </p>

            {closed ? (
                <p className="card mt-4 p-4 text-sm">{closed}</p>
            ) : (
                <form
                    className="card mt-4 grid gap-3 p-4 text-sm"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/snap', { forceFormData: true });
                    }}
                >
                    <input
                        type="file"
                        accept="image/jpeg,image/png,image/webp"
                        capture="environment"
                        onChange={(e) => form.setData('photo', e.target.files?.[0] ?? null)}
                    />
                    {form.errors.photo && <span className="text-xs text-bad">{form.errors.photo}</span>}
                    <label className="flex items-center gap-2">
                        Explain in
                        <select
                            className="field w-auto"
                            value={form.data.language}
                            onChange={(e) => form.setData('language', e.target.value)}
                        >
                            <option value="bn">বাংলা</option>
                            <option value="en">English</option>
                        </select>
                    </label>
                    <div>
                        <button className="btn-pri" disabled={form.processing || !form.data.photo}>
                            {form.processing ? 'Sending…' : 'Explain it · ব্যাখ্যা করো'}
                        </button>
                    </div>
                </form>
            )}

            {recent.length > 0 && (
                <>
                    <h2 className="mt-6 text-lg font-semibold">Earlier · আগের</h2>
                    <ul className="card mt-2 divide-y divide-line text-sm">
                        {recent.map((s) => (
                            <li key={s.id}>
                                <Link href={`/snap/${s.id}`} className="flex gap-3 p-3 hover:bg-pri-soft/40">
                                    <span className="min-w-0 flex-1 truncate">
                                        {s.read || (s.status === 'pending' ? 'Working on it…' : 'Could not read')}
                                    </span>
                                    <span className="text-xs text-mute">
                                        {new Date(s.created_at).toLocaleDateString('en-GB')}
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </AppLayout>
    );
}
