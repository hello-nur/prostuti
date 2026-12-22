import { Link, useForm } from '@inertiajs/react';
import StaffIELTSLink from '@/components/StaffIELTSLink';
import AppLayout from '@/layouts/AppLayout';

interface Prompt {
    id: number;
    task: number;
    stem: string;
    image: string | null;
}

interface Past {
    id: number;
    task: number;
    status: string;
    words: number;
    bands: { overall: number } | null;
    created_at: string;
}

export default function Writing({
    prompts,
    past,
    used,
    limit,
    closed,
}: {
    prompts: Prompt[];
    past: Past[];
    used: number;
    limit: number;
    closed: string;
}) {
    const form = useForm({ question_id: prompts[0]?.id ?? 0, essay: '' });
    const chosen = prompts.find((p) => p.id === form.data.question_id);
    const words = form.data.essay.trim() ? form.data.essay.trim().split(/\s+/).length : 0;
    const need = chosen?.task === 1 ? 150 : 250;

    return (
        <AppLayout title="IELTS Writing">
            <h1 className="text-2xl font-bold">IELTS Writing · আইইএলটিএস রাইটিং</h1>
            <p className="mt-1 text-sm text-mute">
                Write your answer and the AI scores it against the four public band criteria: Task Achievement or
                Response, Coherence and Cohesion, Lexical Resource, and Grammatical Range and Accuracy. It is practice
                guidance, not an official score. · {used}/{limit} today
            </p>

            {prompts.length === 0 ? (
                <div className="card mt-6 p-6 text-center">
                    <p className="font-semibold">Writing tasks are coming soon · রাইটিং টাস্ক শিগগিরই আসছে</p>
                    <p className="mt-1 text-sm text-mute">
                        We are still adding tasks. Please come back in a few days. · টাস্ক যোগ করা হচ্ছে, কয়েক দিন পর আবার
                        এসো।
                    </p>
                    <StaffIELTSLink />
                </div>
            ) : (
                <form
                    className="card mt-6 space-y-4 p-5"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/ielts/writing');
                    }}
                >
                    <label className="block text-sm">
                        <span className="font-medium">Task · টাস্ক</span>
                        <select
                            className="field mt-1"
                            value={form.data.question_id}
                            onChange={(e) => form.setData('question_id', Number(e.target.value))}
                        >
                            {prompts.map((p) => (
                                <option key={p.id} value={p.id}>
                                    Task {p.task}: {p.stem.slice(0, 80)}
                                    {p.stem.length > 80 ? '…' : ''}
                                </option>
                            ))}
                        </select>
                    </label>
                    {chosen && (
                        <div className="rounded-lg bg-bg p-4 text-sm whitespace-pre-line">
                            {chosen.stem}
                            {chosen.image && (
                                <img src={chosen.image} alt="Task 1 chart" className="mt-3 max-h-80 rounded-lg" />
                            )}
                        </div>
                    )}
                    <label className="block text-sm">
                        <span className="font-medium">Your answer · তোমার উত্তর</span>
                        <textarea
                            className="field mt-1 h-72"
                            value={form.data.essay}
                            onChange={(e) => form.setData('essay', e.target.value)}
                        />
                        <span className={`text-xs ${words < need ? 'text-warn' : 'text-ok'}`}>
                            {words} words · aim for at least {need}
                        </span>
                        {form.errors.essay && <span className="block text-bad">{form.errors.essay}</span>}
                    </label>
                    {closed && <p className="text-sm text-warn">{closed}</p>}
                    <button className="btn-pri px-5 py-2" disabled={form.processing || !!closed}>
                        Score my answer · স্কোর দেখাও
                    </button>
                </form>
            )}

            {past.length > 0 && (
                <section className="mt-8">
                    <h2 className="font-semibold">Your answers · তোমার উত্তরগুলো</h2>
                    <ul className="card mt-2 divide-y divide-line text-sm">
                        {past.map((w) => (
                            <li key={w.id}>
                                <Link
                                    href={`/ielts/writing/${w.id}`}
                                    className="flex justify-between p-3 hover:bg-pri-soft/40"
                                >
                                    <span>
                                        Task {w.task} · {w.words} words
                                    </span>
                                    <span className="font-semibold">
                                        {w.status === 'scored'
                                            ? `Band ${w.bands?.overall}`
                                            : w.status === 'failed'
                                              ? 'Could not score'
                                              : 'Scoring…'}
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
        </AppLayout>
    );
}
