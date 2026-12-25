import { Link, usePage } from '@inertiajs/react';
import Icon, { type IconName } from '@/components/Icon';
import { focus } from '@/components/SiteNav';
import { t } from '@/lib/lang';

/** The few places of the teacher panel. Writing a question opens the question editor staff share. */
export const teacherPages: {
    href: string;
    under?: string;
    label: string;
    short: string;
    hint: string;
    icon: IconName;
}[] = [
    {
        href: '/teacher/classes',
        label: t('My classes'),
        short: t('Classes'),
        hint: t('Open a class, give homework, see marks'),
        icon: 'book',
    },
    {
        href: '/teacher/papers',
        label: t('Question papers'),
        short: t('Papers'),
        hint: t('Choose chapters, print a paper with its answer sheet'),
        icon: 'paper',
    },
    {
        href: '/teacher/questions',
        label: t('Student questions'),
        short: t('Answer'),
        hint: t('Answer what students asked'),
        icon: 'chat',
    },
    {
        href: '/teacher/written-answers',
        label: t('Written answers'),
        short: t('Written'),
        hint: t('Read your students’ answers and change marks'),
        icon: 'pen',
    },
    {
        href: '/admin/questions/create',
        under: '/admin/questions',
        label: t('Write a question'),
        short: t('Write'),
        hint: t('We check it, then students can practise it'),
        icon: 'plus',
    },
];

const spot = (active: boolean) =>
    `flex min-w-0 flex-col items-center justify-center gap-0.5 text-center text-xs font-semibold ${focus} ${
        active ? 'text-pri' : 'text-mute hover:text-ink'
    }`;
const bubble = (active: boolean) =>
    `grid h-8 w-13 place-items-center rounded-full transition-colors ${active ? 'bg-pri-soft' : ''}`;

function useSpots() {
    const path = usePage().url.split(/[?#]/)[0];
    const inside = (href: string) => path === href || path.startsWith(`${href}/`);

    return [
        { href: '/teacher', short: t('Home'), icon: 'home' as IconName, active: path === '/teacher' },
        ...teacherPages.map((p) => ({ ...p, active: inside(p.under ?? p.href) })),
    ];
}

/** Computer navigation: every teacher page is one click away, down the left side. */
export function TeacherSideMenu() {
    return (
        <nav
            aria-label={t('Main')}
            className="fixed inset-y-0 left-0 z-40 hidden w-24 flex-col gap-3 overflow-y-auto border-r border-line bg-card py-5 lg:flex print:hidden"
        >
            {useSpots().map((s) => (
                <Link
                    key={s.href}
                    href={s.href}
                    aria-current={s.active ? 'page' : undefined}
                    className={`${spot(s.active)} w-full py-1`}
                >
                    <span className={bubble(s.active)}>
                        <Icon name={s.icon} className="size-6" />
                    </span>
                    {s.short}
                </Link>
            ))}
        </nav>
    );
}

/** Phone and tablet navigation: the same places along the bottom. */
export function TeacherTabBar() {
    return (
        <nav
            aria-label={t('Main')}
            className="fixed inset-x-0 bottom-0 z-40 border-t border-line bg-bg/95 pb-[env(safe-area-inset-bottom)] backdrop-blur lg:hidden print:hidden"
        >
            <div className="mx-auto flex h-16 max-w-xl">
                {useSpots().map((s) => (
                    <Link
                        key={s.href}
                        href={s.href}
                        aria-current={s.active ? 'page' : undefined}
                        className={`${spot(s.active)} flex-1`}
                    >
                        <span className={bubble(s.active)}>
                            <Icon name={s.icon} />
                        </span>
                        <span className="max-w-full truncate">{s.short}</span>
                    </Link>
                ))}
            </div>
        </nav>
    );
}
