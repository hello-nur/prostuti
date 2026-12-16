import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Flash from '@/components/Flash';
import { SiteFooter, SiteHeader } from '@/components/SiteChrome';

const letters = ['ক', 'খ', 'গ', 'ঘ'];

/** A strip of an answer sheet: four bubbles with one filled in pencil, the way students mark the board exam. */
function SheetStrip() {
    return (
        <div className="absolute -bottom-6 -left-6 w-[78%] rounded-2xl bg-paper p-4 pl-7 text-paper-ink shadow-[0_24px_48px_-20px_rgb(0_0_0/.55)] animate-sheet-in [animation-delay:250ms]">
            <span aria-hidden="true" className="timing-marks absolute top-4 bottom-4 left-2.5 w-2.5" />
            <p className="border-b border-omr-ink/40 pb-2 text-[11px] font-semibold tracking-wide text-omr-ink uppercase">
                উত্তরপত্র · Answer sheet
            </p>
            <div className="mt-3 flex items-center gap-2.5" aria-hidden="true">
                {letters.map((l, i) => (
                    <span
                        key={l}
                        className={`relative grid size-9 place-items-center overflow-hidden rounded-full border-2 text-sm font-semibold ${
                            i === 2 ? 'border-graphite bg-graphite text-paper' : 'border-omr-ink text-omr-ink'
                        }`}
                    >
                        {l}
                    </span>
                ))}
            </div>
            <p className="mt-3 text-sm leading-snug text-paper-mute">
                প্রতিটি উত্তরের সাথে ব্যাখ্যা।
                <span className="block text-paper-ink">An explanation with every answer.</span>
            </p>
        </div>
    );
}

export default function AuthShell({
    title,
    titleBn,
    lead,
    children,
    footer,
}: {
    title: string;
    titleBn: string;
    lead?: ReactNode;
    children: ReactNode;
    footer?: ReactNode;
}) {
    return (
        <div className="flex min-h-dvh flex-col">
            <Head title={`${title} · Prostuti`} />
            <SiteHeader />

            <div className="flex-1 lg:grid lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]">
                <aside className="relative hidden overflow-hidden bg-band text-band-ink lg:flex lg:flex-col lg:px-12 lg:pt-4 lg:pb-12 xl:px-16">
                    <span
                        aria-hidden="true"
                        className="timing-marks absolute top-12 bottom-12 right-5 w-2.5 opacity-20 [--color-paper-ink:var(--color-band-ink)]"
                    />
                    <div className="relative mt-auto mb-auto py-6">
                        <p className="font-display text-[clamp(2rem,3.4vw,3.25rem)] leading-[1.05] font-bold animate-rise">
                            প্রতিটি অধ্যায়,
                            <br />
                            প্রতিদিন অনুশীলন।
                        </p>
                        <p className="mt-3 max-w-sm text-lg text-band-mute animate-rise [animation-delay:120ms]">
                            Free practice for Class 1 to HSC, admission and job exams.
                        </p>

                        <figure className="relative mt-10 mr-6 max-w-md">
                            <img
                                src="/images/home/student-home-760.webp"
                                alt="A schoolgirl in uniform answering practice questions on her phone at her study table"
                                width={760}
                                height={760}
                                className="aspect-[5/4] w-full rounded-[28px] object-cover object-[40%_60%]"
                            />
                            <SheetStrip />
                        </figure>
                    </div>

                    <p className="relative text-sm text-band-mute">বিনামূল্যে · No subscription · Bangla & English</p>
                </aside>

                <main className="flex flex-col">
                    <p className="bg-band px-5 pt-1 pb-8 font-display text-2xl leading-tight font-bold text-band-ink sm:px-8 lg:hidden">
                        প্রতিটি অধ্যায়, প্রতিদিন অনুশীলন।
                    </p>

                    <div className="-mt-4 flex flex-1 flex-col rounded-t-3xl bg-bg px-5 pt-8 pb-14 sm:px-8 lg:mt-0 lg:justify-center lg:rounded-none lg:px-12 lg:py-14">
                        <div className="mx-auto w-full max-w-[26rem] animate-rise">
                            <h1 className="font-display text-[2rem] leading-tight font-bold tracking-tight">
                                {title}
                                <span className="ml-2 text-xl font-semibold text-mute">{titleBn}</span>
                            </h1>
                            {lead && <div className="mt-2 text-[15px] leading-relaxed text-mute">{lead}</div>}
                            <div className="mt-7">{children}</div>
                            {footer && <div className="mt-8 border-t border-line pt-6 text-sm text-mute">{footer}</div>}
                        </div>
                    </div>
                </main>
            </div>

            <SiteFooter />
            <Flash />
        </div>
    );
}
