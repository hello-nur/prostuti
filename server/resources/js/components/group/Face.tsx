import AvatarArt from '@/components/AvatarArt';
import { t } from '@/lib/lang';

/** A student's picture, or the first letter of their name, with a green dot while they are online. */
export default function Face({
    name,
    icon,
    online,
    className = 'size-10',
}: {
    name: string;
    icon?: string | null;
    online?: boolean;
    className?: string;
}) {
    return (
        <span className={`relative block shrink-0 ${className}`}>
            {(icon && <AvatarArt icon={icon} className="size-full" />) || (
                <span
                    aria-hidden="true"
                    className="grid size-full place-items-center rounded-full bg-pri-soft font-bold text-pri"
                >
                    {Array.from(name)[0]?.toUpperCase()}
                </span>
            )}
            {online && (
                <span
                    role="img"
                    aria-label={t('Online')}
                    className="absolute right-0 bottom-0 size-3 rounded-full bg-ok ring-2 ring-card"
                />
            )}
        </span>
    );
}
