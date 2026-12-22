import { Link } from '@inertiajs/react';
import Icon, { type IconName } from '@/components/Icon';

/** What an empty page shows: why it is empty, in both languages, and one button to the next step. */
export default function EmptyState({
    icon = 'book',
    text,
    bn,
    href,
    action,
    className = 'mt-6',
}: {
    icon?: IconName;
    text: string;
    bn: string;
    href?: string;
    action?: string;
    className?: string;
}) {
    return (
        <div className={`card flex flex-col items-center gap-3 px-5 py-8 text-center ${className}`}>
            <span className="grid size-14 place-items-center rounded-2xl bg-pri-soft text-pri">
                <Icon name={icon} className="size-7" />
            </span>
            <p className="max-w-md font-medium">
                {text}
                <span className="mt-1 block text-mute">{bn}</span>
            </p>
            {href && action && (
                <Link href={href} className="btn-pri">
                    {action}
                </Link>
            )}
        </div>
    );
}
