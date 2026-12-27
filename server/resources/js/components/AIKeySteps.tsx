import { usePage } from '@inertiajs/react';
import Icon from '@/components/Icon';
import { say, t } from '@/lib/lang';
import type { KeyService, SharedProps } from '@/types';

/** The AI services an admin lets students add a key for. */
export const useKeyServices = () => usePage<SharedProps>().props.keyServices ?? [];

export function PriceChip({ free }: { free: boolean }) {
    return (
        <span className={`chip ${free ? 'bg-ok-soft text-ok' : 'bg-warn-soft text-warn'}`}>
            {free ? t('Free') : t('Paid')}
        </span>
    );
}

/** How to get a key for one service, in the admin's words. */
export default function AIKeySteps({ service, last }: { service: KeyService; last: string }) {
    const steps = say(service.steps_en, service.steps_bn)
        .split('\n')
        .map((s) => s.trim())
        .filter(Boolean);
    return (
        <ol className="mt-3 list-decimal space-y-1.5 pl-5 text-sm">
            <li>
                {t('Open this page:')}{' '}
                <a
                    href={service.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="break-all font-medium text-pri underline"
                >
                    {service.url.replace(/^https:\/\//, '')}
                    <Icon name="external" className="ml-0.5 inline size-3.5 align-[-2px]" />
                </a>
            </li>
            {steps.map((step) => (
                <li key={step}>{step}</li>
            ))}
            <li>{last}</li>
        </ol>
    );
}

/** Groq, Google and Anthropic all ask that a key's owner is an adult. */
export function KeyAgeNote() {
    return (
        <p className="mt-4 rounded-xl bg-warn-soft p-3 text-sm">
            {t(
                'These companies ask that the person who makes a key is 18 or older. If you are younger, do not make one yourself. Ask your parents.',
            )}
        </p>
    );
}
