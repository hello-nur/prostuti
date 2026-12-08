import { Head, Link } from '@inertiajs/react';
import Logo from '@/components/Logo';

const features = [
    {
        title: 'Chapter-wise practice',
        text: 'MCQs for every SSC, HSC and admission subject, with the answer and explanation right after you choose.',
    },
    {
        title: 'Timed mock tests',
        text: 'Pick subjects and chapters, set the time and negative marking, and see your score with every answer explained.',
    },
    {
        title: 'Checked questions',
        text: 'Every question is reviewed before it reaches you. Spot a mistake? Report it in one tap.',
    },
    { title: 'Free for everyone', text: 'No subscription. Prostuti is free for every student in Bangladesh.' },
];

export default function Home() {
    return (
        <div className="min-h-dvh">
            <Head title="Prostuti · Free SSC, HSC and admission preparation" />
            <header className="mx-auto flex max-w-5xl items-center justify-between px-4 py-5">
                <Logo />
                <Link href="/login" className="btn-soft">
                    Sign in
                </Link>
            </header>
            <main className="mx-auto max-w-5xl px-4 pb-16">
                <section className="py-12 text-center sm:py-20">
                    <p className="chip mb-4 bg-pri-soft text-pri">SSC · HSC · University admission</p>
                    <h1 className="mx-auto max-w-2xl text-4xl font-bold tracking-tight sm:text-5xl">
                        Prepare for your exams, free.
                    </h1>
                    <p className="mx-auto mt-3 max-w-xl text-lg text-mute">
                        পরীক্ষার প্রস্তুতি নাও বিনামূল্যে। Practice MCQs chapter by chapter and take timed mock tests.
                    </p>
                    <div className="mt-8 flex justify-center gap-3">
                        <Link href="/login" className="btn-pri px-6 py-3 text-base">
                            Start practising
                        </Link>
                    </div>
                </section>
                <section className="grid gap-4 sm:grid-cols-2">
                    {features.map((f) => (
                        <div key={f.title} className="card p-5">
                            <h2 className="font-semibold">{f.title}</h2>
                            <p className="mt-1 text-sm text-mute">{f.text}</p>
                        </div>
                    ))}
                </section>
            </main>
        </div>
    );
}
