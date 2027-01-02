import LanguageSwitch from '@/components/LanguageSwitch';
import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useId, useRef, useState } from 'react';
import AvatarArt from '@/components/AvatarArt';
import ColorChoice from '@/components/ColorChoice';
import Icon, { type IconName } from '@/components/Icon';
import MenuArt, { hasMenuArt } from '@/components/MenuArt';
import { t } from '@/lib/lang';
import type { Attempt, AuthUser, SharedProps } from '@/types';
import { can, roleText } from '@/types';

type Category = 'school' | 'board' | 'admission' | 'job' | 'ielts' | 'english';
type Tone = 'green' | 'amber' | 'red' | 'blue' | 'purple';
type Item = {
    href: string;
    label: string;
    hint: string;
    icon: IconName;
    tone: Tone;
    /** A page the server renders itself (not Inertia), which needs a full page load. */
    plain?: boolean;
    /** Shown to other tracks only while the admin keeps IELTS open to everyone. */
    ielts?: boolean;
    /** Track categories that see this item. Empty means every signed-in student. */
    categories?: Category[];
};
type Group = { label: string; icon: IconName; items: Item[] };

const tones: Record<Tone, string> = {
    green: 'bg-pri-soft text-pri',
    amber: 'bg-warn-soft text-warn',
    red: 'bg-bad-soft text-bad',
    blue: 'bg-sky-soft text-sky',
    purple: 'bg-grape-soft text-grape',
};

// Students from SSC up see IELTS too while the admin keeps it open to everyone; school classes never do.
const olderStudents: Category[] = ['board', 'admission', 'job', 'english'];

// Every student page sits under one of these four places; Home is beside them.
const groups: Group[] = [
    {
        label: t('Study'),
        icon: 'book',
        items: [
            {
                href: '/dashboard#subjects',
                label: t('Subjects'),
                hint: t('Chapters to read and practise'),
                icon: 'book',
                tone: 'green',
            },
            {
                href: '/admission',
                label: t('Admission'),
                hint: t('University units, past questions, mock tests and dates'),
                icon: 'award',
                tone: 'purple',
                // Hidden for SSC groups by the server, which knows the student's level.
                categories: ['board', 'admission'],
            },
            {
                href: '/admission/medical',
                label: t('Medical and dental'),
                hint: t('MBBS and BDS: mock test, past questions, seats'),
                icon: 'award',
                tone: 'red',
                categories: ['board', 'admission'],
            },
            {
                href: '/books',
                label: t('Books'),
                hint: t('NCTB textbooks of your class'),
                icon: 'book',
                tone: 'amber',
            },
            {
                href: '/bank',
                label: t('Board questions'),
                hint: t('Past SSC, HSC and admission MCQs'),
                icon: 'list',
                tone: 'blue',
                categories: ['board', 'admission'],
            },
            {
                href: '/papers',
                label: t('Past papers'),
                hint: t('Board papers by subject and year'),
                icon: 'book',
                tone: 'blue',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/creative',
                label: t('Creative questions'),
                hint: t('CQ with model answers'),
                icon: 'pen',
                tone: 'purple',
                categories: ['board', 'admission'],
            },
            {
                href: '/lab',
                label: t('Science lab'),
                hint: t('3D experiments you do yourself'),
                icon: 'flask',
                tone: 'purple',
                categories: ['board', 'admission'],
            },
            {
                href: '/tutor',
                label: t('AI tutor'),
                hint: t('Ask anything in your syllabus'),
                icon: 'chat',
                tone: 'amber',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/ask',
                label: t('Ask a question'),
                hint: t('The AI tutor answers, teachers check'),
                icon: 'chat',
                tone: 'green',
            },
            {
                href: '/ielts/writing',
                label: t('IELTS Writing'),
                hint: t('Band scores and feedback on your essay'),
                icon: 'pen',
                tone: 'purple',
                ielts: true,
                categories: ['ielts', ...olderStudents],
            },
            {
                href: '/ielts/speaking',
                label: t('IELTS Speaking'),
                hint: t('Speak, then get band estimates'),
                icon: 'mic',
                tone: 'red',
                ielts: true,
                categories: ['ielts', ...olderStudents],
            },
            {
                href: '/snap',
                label: t('Snap a question'),
                hint: t('Photograph any question for a step-by-step answer'),
                icon: 'search',
                tone: 'blue',
                categories: ['school'],
            },
            {
                href: '/current-affairs',
                label: t('Current affairs'),
                hint: t('Each month’s news, 100 questions a month'),
                icon: 'megaphone',
                tone: 'red',
                categories: ['job'],
            },
        ],
    },
    {
        label: t('Practise'),
        icon: 'pen',
        items: [
            {
                href: '/mistakes',
                label: t('My mistakes'),
                hint: t('Wrong answers due for review today'),
                icon: 'refresh',
                tone: 'red',
            },
            {
                href: '/ai-practice',
                label: t('AI practice'),
                hint: t('Fresh questions on one chapter'),
                icon: 'sparkles',
                tone: 'purple',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/bookmarks',
                label: t('Saved'),
                hint: t('Questions you kept, with notes'),
                icon: 'bookmark',
                tone: 'blue',
            },
            {
                href: '/friends',
                label: t('Friends'),
                hint: t('Friends and challenges'),
                icon: 'user',
                tone: 'green',
            },
            {
                href: '/groups',
                label: t('Study groups'),
                hint: t('Posts, notes and practice with your group'),
                icon: 'grid',
                tone: 'purple',
            },
            {
                href: '/chats',
                label: t('Messages'),
                hint: t('Write to friends and your teachers'),
                icon: 'chat',
                tone: 'blue',
            },
            {
                href: '/battles',
                label: t('Live battle'),
                hint: t('Same questions, same time, 2 or more students'),
                icon: 'timer',
                tone: 'red',
            },
            {
                href: '/quests',
                label: t('Quests'),
                hint: t('Goals, badges and pictures to share'),
                icon: 'award',
                tone: 'amber',
            },
            {
                href: '/school-battle',
                label: t('School battle'),
                hint: t('Your school against the rest'),
                icon: 'trophy',
                tone: 'red',
                categories: ['school'],
            },
        ],
    },
    {
        label: t('Exams'),
        icon: 'timer',
        items: [
            {
                href: '/tests/new',
                label: t('Mock test'),
                hint: t('Timed, with negative marking'),
                icon: 'timer',
                tone: 'green',
            },
            {
                href: '/exams',
                label: t('Live and model exams'),
                hint: t('Sit with everyone, see your rank'),
                icon: 'calendar',
                tone: 'red',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/exam-calendar',
                label: t('Exam calendar'),
                hint: t('Admission and job exam dates, with reminders'),
                icon: 'calendar',
                tone: 'purple',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/exam-plan',
                label: t('My exam plan'),
                hint: t('What to study each day until the exam'),
                icon: 'calendar',
                tone: 'green',
            },
            {
                href: '/tests',
                label: t('My tests'),
                hint: t('Every test you have taken'),
                icon: 'list',
                tone: 'blue',
            },
            {
                href: '/results',
                label: t('Results'),
                hint: t('Board, BCS and job results by roll'),
                icon: 'award',
                tone: 'amber',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/notices',
                label: t('Notices'),
                hint: t('Exam dates and announcements'),
                icon: 'megaphone',
                tone: 'blue',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/official',
                label: t('Board notices and routines'),
                hint: t('From the education boards and NCTB'),
                icon: 'list',
                tone: 'red',
                categories: ['board', 'admission'],
            },
            {
                href: '/jobs',
                label: t('Job circulars'),
                hint: t('Government, bank and other jobs, with deadlines'),
                icon: 'list',
                tone: 'green',
                plain: true,
                categories: ['job'],
            },
            {
                href: '/circulars',
                label: t('Circulars'),
                hint: t('Admission and job circulars for your group'),
                icon: 'list',
                tone: 'purple',
                plain: true,
                categories: ['admission', 'job'],
            },
        ],
    },
    {
        label: t('Me'),
        icon: 'user',
        items: [
            {
                href: '/progress',
                label: t('Progress'),
                hint: t('Strong and weak chapters'),
                icon: 'chart',
                tone: 'green',
            },
            {
                href: '/leaderboard',
                label: t('Leaderboard'),
                hint: t('This week in your group and district'),
                icon: 'trophy',
                tone: 'amber',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/classes',
                label: t('My classes'),
                hint: t('Homework from your teachers'),
                icon: 'book',
                tone: 'purple',
                categories: ['school'],
            },
            {
                href: '/plus',
                label: t('Prostuti Plus'),
                hint: t('An exam plan and higher limits'),
                icon: 'sparkles',
                tone: 'amber',
            },
            {
                href: '/profile',
                label: t('Profile'),
                hint: t('Your details, class and group'),
                icon: 'user',
                tone: 'red',
            },
            {
                href: '/help',
                label: t('Help'),
                hint: t('How Prostuti works'),
                icon: 'chat',
                tone: 'purple',
            },
        ],
    },
];

// What Home offers first, best first; a student sees the first few that their group has.
const quickPages = [
    '/tests/new',
    '/mistakes',
    '/admission',
    '/admission/medical',
    '/bank',
    '/books',
    '/lab',
    '/tutor',
    '/current-affairs',
    '/ielts/writing',
    '/snap',
    '/friends',
    '/groups',
    '/quests',
    '/bookmarks',
    '/ask',
];

// Pages that are not in the menu themselves light up the menu place they belong to.
const belongsTo: [RegExp, string][] = [
    [/^\/learn(\/|$)/, '/dashboard#subjects'],
    [/^\/read\//, '/books'],
    [/^\/cq-answers\//, '/creative'],
    [/^\/today$/, '/dashboard'],
    [/^\/placement$/, '/progress'],
    [/^\/support$/, '/help'],
];

// A test lights up where it was started: a chapter's practice under Subjects, a mock under Mock test, and so on.
const attemptPlace: Record<Attempt['mode'], string> = {
    practice: '/dashboard#subjects',
    ai: '/ai-practice',
    daily: '/dashboard',
    mock: '/tests/new',
    exam: '/exams',
    placement: '/progress',
    battle: '/battles',
};

/** usePath is the menu address of the page shown: its own path, or the place in the menu it belongs to. */
function usePath() {
    const { url, component, props } = usePage<{ attempt?: Partial<Attempt> }>();
    const path = url.split(/[?#]/)[0];
    const mode = props.attempt?.mode;
    if (component === 'Attempts/Show' && mode && attemptPlace[mode]) return attemptPlace[mode];
    return belongsTo.find(([pattern]) => pattern.test(path))?.[1] ?? path;
}

/** Map a track slug to its category: school, board, admission, job, ielts, english, or none. */
function trackCategory(slug: string | null): Category | 'none' {
    if (!slug) return 'none';
    if (slug.startsWith('class-') || slug === 'primary' || slug === 'ebtedayi' || slug === 'dakhil' || slug === 'alim')
        return 'school';
    if (/^(ssc|hsc|diploma|o-level|a-level)-/.test(slug)) return 'board';
    if (
        slug.startsWith('du-') ||
        slug === 'engg' ||
        slug === 'med' ||
        slug.startsWith('gst-') ||
        slug === 'agri' ||
        slug === 'iba'
    )
        return 'admission';
    if (slug.startsWith('job-')) return 'job';
    if (slug.startsWith('ielts-')) return 'ielts';
    if (slug.startsWith('english-')) return 'english';
    return 'none';
}

/** Whether an item is visible for the given track category. */
function visibleFor(categories: Category[] | undefined, cat: Category | 'none') {
    if (!categories || categories.length === 0) return true;
    if (cat === 'none') return false;
    return categories.includes(cat);
}

// A running test (/tests/12) belongs to My tests; the test builder (/tests/new) is Mock test.
function isActive(path: string, href: string) {
    if (path === href) return true;
    if (href === '/tests') return /^\/tests\/[0-9A-Za-z]{17}/.test(path);
    if (href === '/dashboard#subjects') return path.startsWith('/subjects/');
    if (href === '/admission' && path === '/admission/medical') return false;
    return path.startsWith(href + '/');
}

export function useGroups() {
    const { ieltsForAll, hiddenPages = [], auth } = usePage<SharedProps>().props;
    const cat = trackCategory(auth.user?.track ?? null);
    return groups.map((g) => ({
        ...g,
        items: g.items.filter(
            (i) =>
                visibleFor(i.categories, cat) &&
                !hiddenPages.includes(i.href) &&
                (!i.ielts || ieltsForAll || cat === 'ielts'),
        ),
    }));
}

/** Open state for a popover that closes on outside click, Escape and page change. */
export function usePopover() {
    const [open, setOpen] = useState(false);
    const ref = useRef<HTMLDivElement>(null);
    const path = usePath();

    useEffect(() => setOpen(false), [path]);
    useEffect(() => {
        if (!open) return;
        const outside = (e: PointerEvent) => ref.current?.contains(e.target as Node) || setOpen(false);
        const escape = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false);
        document.addEventListener('pointerdown', outside);
        document.addEventListener('keydown', escape);
        return () => {
            document.removeEventListener('pointerdown', outside);
            document.removeEventListener('keydown', escape);
        };
    }, [open]);

    return { open, setOpen, ref };
}

export const focus = 'outline-none focus-visible:ring-2 focus-visible:ring-pri/40';

/** A group's pages: the first four as large pictures, the rest as short rows. */
function GroupPages({ group, onSelect }: { group: Group; onSelect: () => void }) {
    const path = usePath();
    const link = (item: Item) => ({
        href: item.href,
        onClick: onSelect,
        'aria-current': isActive(path, item.href) ? ('page' as const) : undefined,
    });
    const main = group.items.slice(0, 4);
    const more = group.items.slice(4);

    return (
        <>
            <div className="grid grid-cols-2 gap-2.5">
                {main.map((i) => {
                    const Tag = i.plain ? 'a' : Link;
                    return (
                        <Tag
                            key={i.href}
                            {...link(i)}
                            className={`flex flex-col gap-1 rounded-2xl border p-3 transition-colors ${focus} ${
                                isActive(path, i.href)
                                    ? 'border-pri bg-pri-soft'
                                    : 'border-transparent bg-bg hover:border-pri/50'
                            }`}
                        >
                            <Picture item={i} />
                            <span className="mt-0.5 font-semibold leading-tight">{i.label}</span>
                            <span className="text-xs text-mute">{i.hint}</span>
                        </Tag>
                    );
                })}
            </div>
            {more.length > 0 && (
                <ul className="mt-2.5 divide-y divide-line">
                    {more.map((i) => {
                        const Tag = i.plain ? 'a' : Link;
                        return (
                            <li key={i.href}>
                                <Tag
                                    {...link(i)}
                                    className={`flex min-h-12 items-center gap-3 rounded-lg px-2 text-sm font-semibold ${focus} ${
                                        isActive(path, i.href) ? 'text-pri' : 'hover:text-pri'
                                    }`}
                                >
                                    <Picture item={i} small />
                                    {i.label}
                                    <Icon name="chevron" className="ml-auto size-4 -rotate-90 text-mute" />
                                </Tag>
                            </li>
                        );
                    })}
                </ul>
            )}
        </>
    );
}

function Picture({ item, small = false }: { item: Item; small?: boolean }) {
    if (hasMenuArt(item.href)) return <MenuArt href={item.href} className={small ? 'size-8' : 'size-13'} />;
    return (
        <span
            className={`grid shrink-0 place-items-center ${small ? 'size-8 rounded-lg' : 'size-13 rounded-2xl'} ${tones[item.tone]}`}
        >
            <Icon name={item.icon} className={small ? 'size-5' : 'size-7'} />
        </span>
    );
}

/** The first pages of the menu to offer on Home, without the ones hidden from this student. */
export function useQuickPages(count: number) {
    const shown = useGroups().flatMap((g) => g.items);
    return quickPages
        .map((href) => shown.find((i) => i.href === href))
        .filter((i) => i !== undefined)
        .slice(0, count);
}

/** Whether a page is in this student's menu. */
export function useInMenu(href: string) {
    return useGroups().some((g) => g.items.some((i) => i.href === href));
}

/** A parent who has not picked a class sees only their children, not the study pages. */
function useParentOnly() {
    const user = usePage<SharedProps>().props.auth.user;
    return !!user?.is_parent && !user.track;
}

/** Every study page needs a class or exam group, so the menu waits until one is picked. */
const useNoGroup = () => !usePage<SharedProps>().props.auth.user?.track;

/** Whether the menu is drawn, which the layout leaves room for. */
export function useHasMenu() {
    const user = usePage<SharedProps>().props.auth.user;
    return !!user?.track;
}

const place = (active: boolean) =>
    `flex min-w-0 flex-1 flex-col items-center justify-center gap-0.5 text-xs font-semibold ${focus} ${
        active ? 'text-pri' : 'text-mute hover:text-ink'
    }`;
const bubble = (active: boolean) =>
    `grid h-8 w-13 place-items-center rounded-full transition-colors ${active ? 'bg-pri-soft' : ''}`;

/** The one link a parent account needs; it has no study menu. */
export function ParentNav() {
    const path = usePath();
    if (!useParentOnly()) return null;

    return (
        <nav aria-label={t('Main')}>
            <Link
                href="/parent"
                className={`flex min-h-11 items-center rounded-lg px-3 text-sm font-medium whitespace-nowrap sm:min-h-9 ${focus} ${
                    isActive(path, '/parent') ? 'bg-pri-soft text-pri' : 'text-mute hover:text-ink'
                }`}
            >
                <Icon name="user" className="size-5 sm:hidden" />
                <span className="sr-only sm:not-sr-only">{t('My children')}</span>
            </Link>
        </nav>
    );
}

/** Computer navigation: Home and the four places down the left side, each opening its pages beside it. */
export function SideMenu() {
    const path = usePath();
    const shown = useGroups();
    const { open, setOpen, ref } = usePopover();
    const [name, setName] = useState('');
    const id = useId();
    const group = open ? shown.find((g) => g.label === name) : undefined;
    const onHome = !group && path === '/dashboard';
    const spot = 'h-17 w-full flex-none';

    if (!useHasMenu()) return null;

    return (
        <div ref={ref} className="hidden lg:block print:hidden">
            <nav
                aria-label={t('Main')}
                className="fixed inset-y-0 left-0 z-40 flex w-24 flex-col gap-2 border-r border-line bg-card pt-5"
            >
                <Link
                    href="/dashboard"
                    onClick={() => setOpen(false)}
                    aria-current={onHome ? 'page' : undefined}
                    className={`${place(onHome)} ${spot}`}
                >
                    <span className={bubble(onHome)}>
                        <Icon name="home" className="size-6" />
                    </span>
                    {t('Home')}
                </Link>
                {shown.map((g) => {
                    const active = group ? group === g : !onHome && g.items.some((i) => isActive(path, i.href));
                    return (
                        <button
                            key={g.label}
                            type="button"
                            aria-expanded={group === g}
                            aria-controls={id}
                            onClick={() => {
                                setOpen(group !== g);
                                setName(g.label);
                            }}
                            className={`${place(active)} ${spot}`}
                        >
                            <span className={bubble(active)}>
                                <Icon name={g.icon} className="size-6" />
                            </span>
                            {g.label}
                        </button>
                    );
                })}
            </nav>
            <div id={id}>
                {group && (
                    <div className="fixed top-4 left-26 z-50 max-h-[calc(100dvh-2rem)] w-100 overflow-y-auto rounded-3xl border border-line bg-card p-4 shadow-[0_12px_40px_rgb(0_0_0/.22)]">
                        <h2 className="px-1 pb-3 font-display text-xl font-bold">{group.label}</h2>
                        <GroupPages group={group} onSelect={() => setOpen(false)} />
                    </div>
                )}
            </div>
        </div>
    );
}

export function Avatar({
    user,
    className = 'size-9',
}: {
    user: Pick<AuthUser, 'name' | 'avatar' | 'avatar_icon'>;
    className?: string;
}) {
    if (user.avatar_icon) return <AvatarArt icon={user.avatar_icon} className={className} />;
    return user.avatar ? (
        <img src={user.avatar} alt="" className={`${className} rounded-full`} referrerPolicy="no-referrer" />
    ) : (
        <span className={`${className} grid place-items-center rounded-full bg-pri-soft font-semibold text-pri`}>
            {user.name.slice(0, 1).toUpperCase()}
        </span>
    );
}

export function AccountMenu({ user }: { user: AuthUser }) {
    const { open, setOpen, ref } = usePopover();
    const id = useId();
    const visiting = !!usePage<SharedProps>().props.loginAs;
    const plus = useInMenu('/plus') && !!user.track && !user.is_staff;
    const row = `flex h-10 w-full items-center gap-3 rounded-lg px-3 text-sm font-medium ${focus}`;

    return (
        <div ref={ref} className="relative">
            <button
                type="button"
                aria-expanded={open}
                aria-controls={id}
                aria-label={t('Your account')}
                onClick={() => setOpen(!open)}
                className={`flex items-center gap-1 rounded-full p-0.5 ${focus} ${open ? 'ring-2 ring-pri/40' : ''}`}
            >
                <Avatar user={user} />
                <Icon name="chevron" className="hidden size-4 text-mute sm:block" />
            </button>
            {open && (
                <div id={id} className="card absolute right-0 top-full z-50 mt-2 w-64 p-1.5">
                    <div className="flex items-center gap-3 border-b border-line px-3 pb-3 pt-2">
                        <Avatar user={user} className="size-10" />
                        <div className="min-w-0">
                            <p className="truncate text-sm font-semibold">{user.name}</p>
                            <p className="truncate text-xs text-mute">
                                {user.is_staff
                                    ? user.role_names.join(', ') || roleText[user.role]
                                    : (user.email ?? user.phone ?? t('Student'))}
                            </p>
                        </div>
                    </div>

                    <div className="border-b border-line p-2">
                        <LanguageSwitch className="flex" />
                    </div>
                    <div className="border-b border-line px-2 py-1">
                        <ColorChoice />
                    </div>
                    <div className="pt-1.5">
                        {(plus || user.only_teaches) && (
                            <Link
                                href={user.only_teaches ? '/teacher/plan' : '/plus'}
                                className={`${row} text-ink hover:bg-pri-soft/60`}
                            >
                                <Icon name="sparkles" className="size-5 text-warn" />
                                {user.only_teaches ? t('Teacher Pro') : t('Prostuti Plus')}
                            </Link>
                        )}
                        <Link href="/profile" className={`${row} text-ink hover:bg-pri-soft/60`}>
                            <Icon name="user" className="size-5 text-mute" />
                            {t('Profile')}
                        </Link>
                        <Link href="/profile?section=look" className={`${row} text-ink hover:bg-pri-soft/60`}>
                            <Icon name="sun" className="size-5 text-mute" />
                            {t('Theme and language')}
                        </Link>
                        <Link href="/profile/class" className={`${row} text-ink hover:bg-pri-soft/60`}>
                            <Icon name="book" className="size-5 text-mute" />
                            {t('Class and group')}
                        </Link>
                        <Link href="/parent" className={`${row} text-ink hover:bg-pri-soft/60`}>
                            <Icon name="user" className="size-5 text-mute" />
                            {t('For parents')}
                        </Link>
                        {can(user, 'classes.teach') ? (
                            <Link href="/teacher" className={`${row} text-ink hover:bg-pri-soft/60`}>
                                <Icon name="pen" className="size-5 text-mute" />
                                {t('Teacher panel')}
                            </Link>
                        ) : (
                            !user.is_staff && (
                                <Link href="/for-teachers" className={`${row} text-ink hover:bg-pri-soft/60`}>
                                    <Icon name="pen" className="size-5 text-mute" />
                                    {t('For teachers')}
                                </Link>
                            )
                        )}
                        {user.only_teaches && !visiting && (
                            <Link href="/two-factor" className={`${row} text-ink hover:bg-pri-soft/60`}>
                                <Icon name="shield" className="size-5 text-mute" />
                                {t('Two-step sign-in')}
                            </Link>
                        )}
                        {user.is_staff && !user.only_teaches && (
                            <Link href="/admin" className={`${row} text-warn hover:bg-warn-soft`}>
                                <Icon name="shield" className="size-5" />
                                {t('Admin panel')}
                            </Link>
                        )}
                        <Link href="/" className={`${row} text-ink hover:bg-pri-soft/60`}>
                            <Icon name="home" className="size-5 text-mute" />
                            {t('Prostuti home page')}
                        </Link>
                        <button
                            type="button"
                            onClick={() => router.post('/logout')}
                            className={`${row} text-bad hover:bg-bad-soft`}
                        >
                            <Icon name="logout" className="size-5" />
                            {t('Sign out')}
                        </button>
                    </div>
                </div>
            )}
        </div>
    );
}

/** Phone and tablet navigation: Home and the four places, each opening its pages as large tiles. */
export function TabBar() {
    const path = usePath();
    const all = useGroups();
    const noGroup = useNoGroup();
    const [sheet, setSheet] = useState<string | null>(null);
    const open = all.find((g) => g.label === sheet);

    useEffect(() => setSheet(null), [path]);
    useEffect(() => {
        if (!sheet) return;
        const escape = (e: KeyboardEvent) => e.key === 'Escape' && setSheet(null);
        document.addEventListener('keydown', escape);
        document.body.style.overflow = 'hidden';
        return () => {
            document.removeEventListener('keydown', escape);
            document.body.style.overflow = '';
        };
    }, [sheet]);

    if (noGroup) return null;

    const onHome = !sheet && path === '/dashboard';

    return (
        <>
            <nav
                aria-label={t('Main')}
                className="fixed inset-x-0 bottom-0 z-40 border-t border-line bg-bg/95 pb-[env(safe-area-inset-bottom)] backdrop-blur lg:hidden print:hidden"
            >
                <div className="mx-auto flex h-16 max-w-xl">
                    <Link
                        href="/dashboard"
                        onClick={() => setSheet(null)}
                        aria-current={onHome ? 'page' : undefined}
                        className={place(onHome)}
                    >
                        <span className={bubble(onHome)}>
                            <Icon name="home" />
                        </span>
                        <span>{t('Home')}</span>
                    </Link>
                    {all.map((g) => {
                        const active = sheet ? sheet === g.label : g.items.some((i) => isActive(path, i.href));
                        return (
                            <button
                                key={g.label}
                                type="button"
                                aria-expanded={sheet === g.label}
                                onClick={() => setSheet(sheet === g.label ? null : g.label)}
                                className={place(active)}
                            >
                                <span className={bubble(active)}>
                                    <Icon name={g.icon} />
                                </span>
                                <span className="truncate">{g.label}</span>
                            </button>
                        );
                    })}
                </div>
            </nav>
            {open && (
                <div
                    className="fixed inset-0 z-30 lg:hidden"
                    role="dialog"
                    aria-modal="true"
                    aria-label={t('{0} pages', open.label)}
                >
                    <button
                        type="button"
                        tabIndex={-1}
                        aria-hidden="true"
                        className="absolute inset-0 bg-black/40"
                        onClick={() => setSheet(null)}
                    />
                    <div className="absolute inset-x-0 bottom-[var(--tabbar)] mx-auto max-h-[78dvh] max-w-xl overflow-y-auto rounded-t-3xl bg-card p-4 shadow-[0_-8px_30px_rgb(0_0_0/.18)]">
                        <div className="flex items-center justify-between pb-3 pl-1">
                            <h2 className="font-display text-2xl font-bold">{open.label}</h2>
                            <button
                                type="button"
                                aria-label={t('Close')}
                                onClick={() => setSheet(null)}
                                className={`grid size-11 place-items-center rounded-full border border-line text-mute hover:text-ink ${focus}`}
                            >
                                <Icon name="close" />
                            </button>
                        </div>
                        <GroupPages group={open} onSelect={() => setSheet(null)} />
                    </div>
                </div>
            )}
        </>
    );
}
