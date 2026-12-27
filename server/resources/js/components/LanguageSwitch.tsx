import { router } from '@inertiajs/react';
import { useState } from 'react';
import { type Language, language, t } from '@/lib/lang';

const choices: [Language, string][] = [
    ['bn', 'বাংলা'],
    ['en', 'English'],
];

/** Changes the one language every page is shown in. The page loads again in it. */
export default function LanguageSwitch({
    onBand = false,
    inHeader = onBand,
    className = '',
}: {
    onBand?: boolean;
    /** Smaller on phones, next to the logo and the sign-in link. */
    inHeader?: boolean;
    className?: string;
}) {
    const [busy, setBusy] = useState(false);
    const change = (to: Language) =>
        router.put(
            '/language',
            { language: to },
            {
                preserveScroll: true,
                onStart: () => setBusy(true),
                onSuccess: () => window.location.reload(),
                onFinish: () => setBusy(false),
            },
        );

    return (
        <div
            role="group"
            aria-label={t('Choose your language')}
            className={`inline-flex shrink-0 rounded-xl p-1 ${onBand ? 'bg-white/10' : 'bg-line/60'} ${className}`}
        >
            {choices.map(([key, name]) => {
                const on = key === language;
                const tone = onBand
                    ? on
                        ? 'bg-paper text-paper-ink'
                        : 'text-band-ink hover:bg-white/10'
                    : on
                      ? 'bg-card text-pri shadow-sm'
                      : 'text-mute hover:text-ink';

                return (
                    <button
                        key={key}
                        type="button"
                        lang={key}
                        aria-pressed={on}
                        disabled={busy}
                        onClick={() => !on && change(key)}
                        className={`flex-1 rounded-lg py-1.5 font-semibold outline-none focus-visible:ring-2 focus-visible:ring-pri/40 ${inHeader ? 'px-2 text-xs sm:px-3 sm:text-sm' : 'px-3 text-sm'} ${tone}`}
                    >
                        {name}
                    </button>
                );
            })}
        </div>
    );
}
