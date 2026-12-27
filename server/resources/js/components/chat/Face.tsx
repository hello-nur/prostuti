import { t } from '@/lib/lang';

/** The first letter of a name in a circle, with a dot while the person is online. */
export default function Face({ name, online = false }: { name: string; online?: boolean }) {
    return (
        <span className="relative shrink-0">
            <span
                aria-hidden="true"
                className="grid size-11 place-items-center rounded-full bg-pri-soft text-lg font-bold text-pri"
            >
                {Array.from(name)[0]?.toUpperCase()}
            </span>
            {online && (
                <span className="absolute right-0 bottom-0 size-3.5 rounded-full border-2 border-card bg-ok">
                    <span className="sr-only">{t('Online')}</span>
                </span>
            )}
        </span>
    );
}
