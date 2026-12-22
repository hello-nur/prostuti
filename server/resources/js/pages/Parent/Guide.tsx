import { Head, Link, usePage } from '@inertiajs/react';
import Flash from '@/components/Flash';
import ParentSteps from '@/components/ParentSteps';
import { SiteFooter, SiteHeader } from '@/components/SiteChrome';
import type { SharedProps } from '@/types';

/** The public page that shows a parent how to follow a child. The link a child sends opens it with their code. */
export default function ParentGuide({
    code,
    registration,
    sms,
}: {
    code: string;
    registration: boolean;
    sms: boolean;
}) {
    const { user } = usePage<SharedProps>().props.auth;

    return (
        <div className="flex min-h-dvh flex-col">
            <Head title="For parents · Prostuti" />
            <SiteHeader />
            <main className="mx-auto w-full max-w-3xl flex-1 px-4 py-10 sm:py-14">
                <h1 className="font-display text-3xl font-bold">Follow your child’s study · সন্তানের পড়াশোনা দেখুন</h1>
                <p className="mt-2 text-mute">
                    A free weekly summary of your child on Prostuti. · প্রস্তুতিতে সন্তানের সাপ্তাহিক অগ্রগতি, বিনামূল্যে।
                </p>

                {code && (
                    <p className="card mt-6 border-l-4 border-l-ok p-4 text-sm">
                        Your child’s code is{' '}
                        <span className="font-mono text-base font-bold tracking-widest">{code}</span>. It will be filled
                        in for you after you sign in. · সাইন ইন করলে কোডটি নিজে থেকেই বসে যাবে।
                    </p>
                )}

                <section className="card mt-6 p-5 sm:p-6">
                    <h2 className="text-lg font-semibold">Three steps · তিনটি ধাপ</h2>
                    <ParentSteps />
                    <div className="mt-6 flex flex-wrap gap-3">
                        {user ? (
                            <Link href="/parent" className="btn-pri">
                                Add my child · সন্তান যুক্ত করুন
                            </Link>
                        ) : (
                            <>
                                {registration && (
                                    <Link href="/register?as=parent" className="btn-pri">
                                        Create a parent account · অ্যাকাউন্ট খুলুন
                                    </Link>
                                )}
                                <Link href="/parent" className="btn-soft">
                                    I have an account · সাইন ইন
                                </Link>
                            </>
                        )}
                    </div>
                </section>

                <div className="mt-6 grid gap-4 text-sm sm:grid-cols-2">
                    <section className="card p-5">
                        <h2 className="font-semibold">What you see · যা দেখবেন</h2>
                        <ul className="mt-2 list-disc space-y-1 pl-5">
                            <li>Days studied this week and the streak</li>
                            <li>Chapters mastered and strong</li>
                            <li>Mock tests, questions answered and how many were right</li>
                            {sms && <li>A text message every week, if you ask for it</li>}
                        </ul>
                    </section>
                    <section className="card p-5">
                        <h2 className="font-semibold">What stays private · যা গোপন থাকে</h2>
                        <ul className="mt-2 list-disc space-y-1 pl-5">
                            <li>Your child’s answers, messages and friends</li>
                            <li>Every other student</li>
                        </ul>
                        <p className="mt-2 text-mute">
                            Your child sees who follows them and can remove a parent on their profile.
                        </p>
                    </section>
                </div>
            </main>
            <SiteFooter />
            <Flash />
        </div>
    );
}
