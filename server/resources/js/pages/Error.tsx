import { Head, Link } from '@inertiajs/react';
import { SiteFooter, SiteHeader } from '@/components/SiteChrome';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

const bangla: Record<number, string> = {
    403: 'এই পাতায় আপনার প্রবেশাধিকার নেই।',
    404: 'পাতাটি খুঁজে পাওয়া যায়নি।',
    419: 'পাতার মেয়াদ শেষ, আবার চেষ্টা করুন।',
    429: 'অনেকবার চেষ্টা হয়েছে, একটু পরে আবার করুন।',
    500: 'কিছু একটা ভুল হয়েছে।',
    503: 'প্রস্তুতি এখন রক্ষণাবেক্ষণে আছে।',
};

export default function Error({ error }: Props) {
    return (
        <div className="flex min-h-dvh flex-col">
            <Head title={`${error.status} · Prostuti`} />
            <SiteHeader />
            <main className="grid flex-1 place-items-center px-5 py-20">
                <div className="max-w-md text-center">
                    <p className="font-display text-7xl leading-none font-extrabold text-omr-ink tabular-nums">
                        {error.status}
                    </p>
                    {bangla[error.status] && (
                        <p className="mt-5 font-display text-2xl font-bold">{bangla[error.status]}</p>
                    )}
                    <p className="mt-2 text-mute">{error.message}</p>
                    <Link href="/" className="btn-omr mt-8 px-6 py-3">
                        Go to the home page
                    </Link>
                </div>
            </main>
            <SiteFooter />
        </div>
    );
}
