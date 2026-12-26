import { router, usePage } from '@inertiajs/react';
import Icon from '@/components/Icon';
import { t } from '@/lib/lang';
import type { SharedProps } from '@/types';

type Color = SharedProps['panelColor'];

/** Shows the color at once, then saves it on the account. */
function choose(color: Color) {
    document.documentElement.dataset.color = color;
    router.put('/panel-color', { color }, { preserveScroll: true, preserveState: true });
}

/** The panel colors: dots alone in the account menu, and with their names on the profile. */
export default function ColorChoice({ named = false }: { named?: boolean }) {
    const { panelColor } = usePage<SharedProps>().props;
    const colors: [Color, string][] = [
        ['green', t('Green')],
        ['blue', t('Blue')],
        ['purple', t('Purple')],
        ['pink', t('Pink')],
        ['orange', t('Orange')],
        ['gray', t('Gray')],
    ];

    return (
        <div
            role="group"
            aria-label={t('Panel color')}
            className={`grid ${named ? 'grid-cols-3 gap-2 sm:grid-cols-6' : 'grid-cols-6'}`}
        >
            {colors.map(([key, name]) => (
                <button
                    key={key}
                    type="button"
                    aria-pressed={key === panelColor}
                    aria-label={name}
                    title={name}
                    onClick={() => key !== panelColor && choose(key)}
                    className={`flex min-h-11 flex-col items-center justify-center gap-1.5 rounded-xl text-sm font-semibold outline-none hover:bg-pri-soft/60 focus-visible:ring-2 focus-visible:ring-pri/40 ${
                        named ? 'border py-3' : ''
                    } ${key === panelColor ? 'border-pri text-ink' : 'border-line text-mute'}`}
                >
                    {/* Its own data-color gives each dot the color it stands for, whatever the page is in now. */}
                    <span
                        data-color={key}
                        className={`grid place-items-center rounded-full bg-pri text-pri-ink ${named ? 'size-9' : 'size-7'}`}
                    >
                        {key === panelColor && <Icon name="check" className="size-4" />}
                    </span>
                    {named && name}
                </button>
            ))}
        </div>
    );
}
