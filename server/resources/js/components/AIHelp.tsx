import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import AIKeySteps, { KeyAgeNote, PriceChip, useKeyServices } from '@/components/AIKeySteps';
import BirthDate from '@/components/BirthDate';
import Icon from '@/components/Icon';
import { t } from '@/lib/lang';
import type { AITask, SharedProps } from '@/types';

/** Opens a message to the support team that already says it is about AI, and from which page. */
export function AskSupport({ className = 'btn-soft' }: { className?: string }) {
    const { url, props } = usePage<SharedProps>();
    if (!props.site.support_form) return null;
    return (
        <Link href={`/support?category=ai&page=${encodeURIComponent(url)}`} className={className}>
            <Icon name="chat" className="size-4" />
            {t('Message support')}
        </Link>
    );
}

/** Shown instead of an AI feature until the student has a key of their own. */
export function AIKeyNeeded({ className = 'mt-6' }: { className?: string }) {
    const { site, asksBirthDate } = usePage<SharedProps>().props;
    const services = useKeyServices();
    if (asksBirthDate && services.length === 0) return <BirthDate className={className} />;
    return (
        <>
            {asksBirthDate && <BirthDate className={className} />}
            <section className={`card p-5 sm:p-6 ${className}`} aria-labelledby="ai-key-needed">
                <h2 id="ai-key-needed" className="flex items-center gap-2 text-lg font-semibold">
                    <Icon name="key" className="size-5 shrink-0 text-warn" />
                    {t('AI needs your own key')}
                </h2>
                <p className="mt-1 text-sm text-mute">
                    {t(
                        'A key lets AI work on your account only. You add it once, and one key is enough. Until then nothing is sent to AI, and the question bank works as always.',
                    )}
                </p>
                {services.map((service) => (
                    <details
                        key={service.key}
                        className="mt-3 rounded-xl border border-line p-4"
                        open={services.length === 1}
                    >
                        <summary className="cursor-pointer font-semibold">
                            {t('How to get a {0} key', service.name)} <PriceChip free={service.free} />
                        </summary>
                        <AIKeySteps
                            service={service}
                            last={t(
                                'Press “Add my key” below, paste the key in the {0} box, and press Save.',
                                service.name,
                            )}
                        />
                    </details>
                ))}
                <KeyAgeNote />
                <div className="mt-5 flex flex-wrap gap-2">
                    <Link href="/profile?section=ai" className="btn-pri">
                        <Icon name="key" className="size-4" />
                        {t('Add my key')}
                    </Link>
                    <AskSupport />
                </div>
                {site.support_form && (
                    <p className="mt-2 text-xs text-mute">
                        {t('Stuck on a step? Message support and we will help you.')}
                    </p>
                )}
            </section>
        </>
    );
}

/** The way to a key of one's own, when the site takes any. */
export function OwnKeyLink() {
    const { keyServices } = usePage<SharedProps>().props;
    if (!keyServices?.length) return null;
    return (
        <Link href="/profile?section=ai" className="font-medium text-pri underline">
            {t('Add your own AI key')}
        </Link>
    );
}

/** Why a request to the AI failed, and what the student can do. Text says it for a problem that is not about the key. */
export function AIFailed({ problem, text, children }: { problem: string; text: string; children?: ReactNode }) {
    if (problem === 'no_key') return <AIKeyNeeded />;
    const about: Record<string, [string, string]> = {
        key: [
            t('Your AI key did not work'),
            t(
                'The AI service says this key is not valid. It may have been deleted. Make a new one and save it on your profile.',
            ),
        ],
        limit: [
            t('Your AI limit is used up for now'),
            t(
                'The AI service gives each key an amount per minute and per day. Try again in a few minutes. If it still says this, try again tomorrow.',
            ),
        ],
        credit: [
            t('The AI account has no credit left'),
            t('This AI service costs money. Add credit on its website, or use a key of another service.'),
        ],
        today: [t('You have used today’s AI limit'), t('Try again tomorrow, or practise from the question bank.')],
        off: [t('AI is turned off right now'), t('Please try again later. The question bank works as always.')],
    };
    const [title, why] = about[problem] ?? [t('The AI could not do this'), text];
    return (
        <section className="card mt-4 p-5" role="alert">
            <h2 className="font-semibold text-bad">{title}</h2>
            <p className="mt-1 text-sm text-mute">{why}</p>
            <div className="mt-4 flex flex-wrap gap-2">
                {problem === 'key' && (
                    <Link href="/profile?section=ai" className="btn-pri">
                        <Icon name="key" className="size-4" />
                        {t('Change my key')}
                    </Link>
                )}
                {children}
                {problem !== 'photo' && <AskSupport />}
            </div>
        </section>
    );
}

/** About how long a request still takes, such as "about 20 seconds left". */
export function timeLeft(seconds: number) {
    return seconds < 60
        ? t('about {0} seconds left', Math.ceil(seconds / 5) * 5)
        : t('about {0} minutes left', Math.ceil(seconds / 60));
}

/** Where a request is: its place in the queue, or that the AI is on it, with the time left. */
export function progressOf(task: Pick<AITask, 'started' | 'ahead' | 'seconds_left'>) {
    const place = task.started
        ? t('Working on it')
        : task.ahead > 0
          ? t('{0} before you in the queue', task.ahead)
          : t('You are next');
    return `${place} · ${timeLeft(task.seconds_left)}`;
}

/** The waiting card on the page of one request. */
export function AIWaiting({ title, wait }: { title: string; wait: AITask | null }) {
    return (
        <div className="card mt-4 p-5 text-sm" role="status">
            <p className="flex items-center gap-3 font-semibold">
                <span
                    aria-hidden
                    className="size-5 shrink-0 animate-spin rounded-full border-2 border-pri-soft border-t-pri"
                />
                {title}
            </p>
            {wait && <p className="mt-2">{progressOf(wait)}</p>}
            <LeaveNote />
        </div>
    );
}

export function LeaveNote() {
    return (
        <p className="mt-2 text-sm text-mute">
            {t('You can leave this page and keep studying. We will tell you when it is ready.')}
        </p>
    );
}
