import { Link, useForm } from '@inertiajs/react';
import StaffIELTSLink from '@/components/StaffIELTSLink';
import AppLayout from '@/layouts/AppLayout';

interface Past {
    id: number;
    status: string;
    bands: { overall: number } | null;
    created_at: string;
}

export default function Speaking({
    past,
    current,
    used,
    limit,
    closed,
}: {
    past: Past[];
    current: number | null;
    used: number;
    limit: number;
    closed: string;
}) {
    const form = useForm({});

    return (
        <AppLayout title="IELTS Speaking">
            <h1 className="text-2xl font-bold">IELTS Speaking · আইইএলটিএস স্পিকিং</h1>
            <p className="mt-1 text-sm text-mute">
                A practice test in three parts like the real one: a short interview, a one-to-two minute talk from a cue
                card, and a discussion. Answer each question aloud. A speech-to-text model writes down what you said and
                the AI estimates your bands for fluency, vocabulary, grammar and pronunciation. It is practice guidance,
                not an official score. · {used}/{limit} today
            </p>
            <p className="mt-2 text-sm text-mute">
                তিন অংশের অনুশীলন টেস্ট: প্রতিটি প্রশ্নের উত্তর মুখে বলো। এআই তোমার ফ্লুয়েন্সি, শব্দভান্ডার, ব্যাকরণ ও উচ্চারণের আনুমানিক
                ব্যান্ড দেবে। স্কোর করার পর রেকর্ডিং মুছে ফেলা হয়, যদি না তুমি রাখতে চাও।
            </p>

            <div className="card mt-6 p-5">
                {current ? (
                    <Link href={`/ielts/speaking/${current}`} className="btn-pri">
                        Continue your test · টেস্ট চালিয়ে যাও
                    </Link>
                ) : closed ? (
                    <>
                        <p className="text-sm">{closed}</p>
                        <StaffIELTSLink />
                    </>
                ) : (
                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            form.post('/ielts/speaking');
                        }}
                    >
                        <button className="btn-pri" disabled={form.processing}>
                            Start a Speaking test · স্পিকিং টেস্ট শুরু করো
                        </button>
                        {(form.errors as Record<string, string>).test && (
                            <p className="mt-2 text-sm text-bad">{(form.errors as Record<string, string>).test}</p>
                        )}
                    </form>
                )}
            </div>

            {past.length > 0 && (
                <section className="mt-6">
                    <h2 className="font-semibold">Your tests · তোমার টেস্ট</h2>
                    <ul className="mt-2 grid gap-2">
                        {past.map((t) => (
                            <li key={t.id}>
                                <Link
                                    href={`/ielts/speaking/${t.id}`}
                                    className="card flex justify-between p-3 text-sm"
                                >
                                    <span>
                                        {new Date(t.created_at).toLocaleDateString('en-GB', {
                                            day: 'numeric',
                                            month: 'short',
                                        })}
                                    </span>
                                    <span className="font-semibold">
                                        {t.bands ? `Band ${t.bands.overall}` : t.status}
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
