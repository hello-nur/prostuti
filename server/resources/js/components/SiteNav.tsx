import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useId, useRef, useState } from 'react';
import Icon, { type IconName } from '@/components/Icon';
import type { AuthUser, SharedProps } from '@/types';
import { roleText } from '@/types';

type Category = 'school' | 'board' | 'admission' | 'job' | 'ielts' | 'english';

// plain marks pages the server renders itself (not Inertia), which need a full page load.
type Item = {
    href: string;
    label: string;
    hint: string;
    icon: IconName;
    plain?: boolean;
    /** Track categories that see this item. Empty means everyone in the group's categories. */
    categories?: Category[];
};
type Group = {
    label: string;
    icon: IconName;
    ai?: boolean;
    /** Track categories that see this group. Empty means every logged-in student. */
    categories?: Category[];
    items: Item[];
};

const home: Item = { href: '/dashboard', label: 'Home', hint: '', icon: 'home' };
const mock: Item = { href: '/tests/new', label: 'Mock test', hint: '', icon: 'timer' };

// Students from SSC up see IELTS too while the admin keeps it open to everyone; school classes never do.
const olderStudents: Category[] = ['board', 'admission', 'job', 'english'];

const groups: Group[] = [
    {
        label: 'Questions',
        icon: 'book',
        categories: ['board', 'admission'],
        items: [
            {
                href: '/bank',
                label: 'Board questions',
                hint: 'Past SSC, HSC and admission MCQs',
                icon: 'book',
                categories: ['board', 'admission'],
            },
            {
                href: '/creative',
                label: 'Creative questions',
                hint: 'CQ with model answers',
                icon: 'pen',
                categories: ['board', 'admission'],
            },
        ],
    },
    {
        label: 'AI',
        icon: 'sparkles',
        ai: true,
        items: [
            {
                href: '/ai-practice',
                label: 'AI practice',
                hint: 'Fresh questions on one chapter',
                icon: 'sparkles',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/tutor',
                label: 'AI tutor',
                hint: 'Ask anything in your syllabus',
                icon: 'chat',
                categories: ['board', 'admission', 'job'],
            },
        ],
    },
    {
        label: 'IELTS',
        icon: 'mic',
        ai: true,
        categories: ['ielts', ...olderStudents],
        items: [
            {
                href: '/ielts/writing',
                label: 'IELTS Writing',
                hint: 'Band scores and feedback on your essay · রাইটিং',
                icon: 'pen',
            },
            {
                href: '/ielts/speaking',
                label: 'IELTS Speaking',
                hint: 'Speak, then get band estimates · স্পিকিং',
                icon: 'mic',
            },
        ],
    },
    {
        label: 'Exams',
        icon: 'trophy',
        categories: ['board', 'admission', 'job'],
        items: [
            {
                href: '/exams',
                label: 'Live and model exams',
                hint: 'Sit with everyone, see your rank',
                icon: 'calendar',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/leaderboard',
                label: 'Leaderboard',
                hint: 'This week in your group and district',
                icon: 'trophy',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/results',
                label: 'Results',
                hint: 'Board, BCS and job results by roll',
                icon: 'award',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/notices',
                label: 'Notices',
                hint: 'Exam dates and announcements',
                icon: 'megaphone',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/circulars',
                label: 'Circulars',
                hint: 'Admission and job circulars for your group',
                icon: 'calendar',
                plain: true,
                categories: ['admission', 'job'],
            },
            {
                href: '/current-affairs',
                label: 'Current affairs',
                hint: 'Each month’s news, 100 questions a month',
                icon: 'book',
                categories: ['job'],
            },
        ],
    },
    {
        label: 'My study',
        icon: 'chart',
        items: [
            { href: '/today', label: 'Daily Dose', hint: 'Today’s short set and your streak', icon: 'check' },
            { href: '/quests', label: 'Quests', hint: 'Goals, badges and pictures to share', icon: 'award' },
            { href: '/friends', label: 'Friends', hint: 'Challenges and study groups', icon: 'user' },
            { href: '/ask', label: 'Ask a question', hint: 'The AI tutor answers, teachers check', icon: 'chat' },
            {
                href: '/classes',
                label: 'My classes',
                hint: 'Homework from your teachers',
                icon: 'list',
                categories: ['school'],
            },
            {
                href: '/snap',
                label: 'Snap a question',
                hint: 'Photograph any question for a step-by-step answer',
                icon: 'search',
                categories: ['school'],
            },
            {
                href: '/school-battle',
                label: 'School battle',
                hint: 'Your school against the rest',
                icon: 'award',
                categories: ['school'],
            },
            { href: '/mistakes', label: 'My mistakes', hint: 'Wrong answers due for review today', icon: 'list' },
            { href: '/tests', label: 'My tests', hint: 'Every test you have taken', icon: 'list' },
            { href: '/progress', label: 'Progress', hint: 'Strong and weak chapters', icon: 'chart' },
            { href: '/bookmarks', label: 'Saved', hint: 'Questions you kept, with notes', icon: 'bookmark' },
        ],
    },
];

function usePath() {
    return usePage().url.split('?')[0];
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

/** Whether a group or item is visible for the given track category. */
function visibleFor(categories: string[] | undefined, cat: Category | 'none') {
    if (!categories || categories.length === 0) return true;
    if (cat === 'none') return false;
    return categories.includes(cat);
}

// A running test (/tests/12) belongs to My tests; the test builder (/tests/new) is Mock test.
function isActive(path: string, href: string) {
    if (path === href) return true;
    if (href === '/tests') return /^\/tests\/\d+/.test(path);
    if (href === '/dashboard') return path.startsWith('/subjects/');
    return path.startsWith(href + '/');
}

function useGroups() {
    const { studyAI, ieltsForAll } = usePage<SharedProps>().props;
    const user = usePage<SharedProps>().props.auth.user;
    const cat = trackCategory(user?.track ?? null);
    return groups
        .map((g) => ({
            ...g,
            items: g.items.filter((i) => visibleFor(i.categories, cat)),
        }))
        .filter((g) => g.items.length > 0 && visibleFor(g.categories, cat) && (!g.ai || studyAI))
        .filter((g) => g.label !== 'IELTS' || ieltsForAll || cat === 'ielts');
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

const pill =
    'inline-flex h-9 items-center gap-1.5 whitespace-nowrap rounded-lg px-3 text-sm font-medium transition-colors';
const pillState = (active: boolean, open = false) =>
    active
        ? 'bg-pri-soft text-pri'
        : open
          ? 'bg-pri-soft/60 text-ink'
          : 'text-mute hover:bg-pri-soft/60 hover:text-ink';
export const focus = 'outline-none focus-visible:ring-2 focus-visible:ring-pri/40';

function MenuItem({ item, active }: { item: Item; active: boolean }) {
    const Tag = item.plain ? 'a' : Link;
    return (
        <Tag
            href={item.href}
            aria-current={active ? 'page' : undefined}
            className={`flex items-start gap-3 rounded-xl px-3 py-2.5 ${focus} ${active ? 'bg-pri-soft' : 'hover:bg-pri-soft/60'}`}
        >
            <span className={`mt-0.5 ${active ? 'text-pri' : 'text-mute'}`}>
                <Icon name={item.icon} />
            </span>
            <span className="min-w-0">
                <span className={`block text-sm font-semibold ${active ? 'text-pri' : 'text-ink'}`}>{item.label}</span>
                <span className="block text-xs text-mute">{item.hint}</span>
            </span>
        </Tag>
    );
}

function GroupMenu({ group }: { group: Group }) {
    const { open, setOpen, ref } = usePopover();
    const path = usePath();
    const id = useId();
    const active = group.items.some((i) => isActive(path, i.href));

    return (
        <div ref={ref} className="relative">
            <button
                type="button"
                aria-expanded={open}
                aria-controls={id}
                onClick={() => setOpen(!open)}
                className={`${pill} ${focus} ${pillState(active, open)}`}
            >
                {group.label}
                <Icon name="chevron" className={`size-4 transition-transform ${open ? 'rotate-180' : ''}`} />
            </button>
            {open && (
                <div id={id} className="card absolute left-0 top-full z-50 mt-2 w-72 p-1.5">
                    {group.items.map((i) => (
                        <MenuItem key={i.href} item={i} active={isActive(path, i.href)} />
                    ))}
                </div>
            )}
        </div>
    );
}

/** A parent who has not picked a class sees only their children, not the study pages. */
function useParentOnly() {
    const user = usePage<SharedProps>().props.auth.user;
    return !!user?.is_parent && !user.track;
}

export function DesktopNav() {
    const path = usePath();
    const shown = useGroups();
    const parentOnly = useParentOnly();

    if (parentOnly) {
        return (
            <nav aria-label="Main" className="flex items-center gap-1">
                <Link href="/parent" className={`${pill} ${focus} ${pillState(isActive(path, '/parent'))}`}>
                    My children · সন্তান
                </Link>
            </nav>
        );
    }

    return (
        <nav aria-label="Main" className="hidden items-center gap-1 lg:flex">
            {[home, mock].map((l) => (
                <Link
                    key={l.href}
                    href={l.href}
                    aria-current={isActive(path, l.href) ? 'page' : undefined}
                    className={`${pill} ${focus} ${pillState(isActive(path, l.href))}`}
                >
                    {l.label}
                </Link>
            ))}
            {shown.map((g) => (
                <GroupMenu key={g.label} group={g} />
            ))}
        </nav>
    );
}

export function Avatar({ user, className = 'size-9' }: { user: AuthUser; className?: string }) {
    return user.avatar ? (
        <img src={user.avatar} alt="" className={`${className} rounded-full`} referrerPolicy="no-referrer" />
    ) : (
        <span className={`${className} grid place-items-center rounded-full bg-pri-soft font-semibold text-pri`}>
            {user.name.slice(0, 1).toUpperCase()}
        </span>
    );
}

/** The notice bell, with how many notices arrived since the student last opened the board. */
export function NoticeBell({
    count: unread,
    href = '/notices',
    name = 'Notices',
    icon = 'bell',
}: {
    count: number;
    href?: string;
    name?: string;
    icon?: 'bell' | 'mail';
}) {
    const active = usePath() === href;
    // Opening the page marks everything read, though this page's shared props were counted just before.
    const count = active ? 0 : unread;
    const label = count > 0 ? `${name}, ${count} new` : name;

    return (
        <Link
            href={href}
            aria-label={label}
            title={label}
            aria-current={active ? 'page' : undefined}
            className={`relative grid size-9 place-items-center rounded-full ${focus} ${active ? 'bg-pri-soft text-pri' : 'text-mute hover:bg-pri-soft/60 hover:text-ink'}`}
        >
            <Icon name={icon} />
            {count > 0 && (
                <span className="absolute -right-0.5 -top-0.5 grid h-4.5 min-w-4.5 place-items-center rounded-full bg-bad px-1 text-[10px] font-bold leading-none text-white">
                    {count > 9 ? '9+' : count}
                </span>
            )}
        </Link>
    );
}

export function AccountMenu({ user }: { user: AuthUser }) {
    const { open, setOpen, ref } = usePopover();
    const id = useId();
    const row = `flex h-10 w-full items-center gap-3 rounded-lg px-3 text-sm font-medium ${focus}`;

    return (
        <div ref={ref} className="relative">
            <button
                type="button"
                aria-expanded={open}
                aria-controls={id}
                aria-label="Your account"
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
                                    : (user.email ?? user.phone ?? 'Student')}
                            </p>
                        </div>
                    </div>
                    <div className="pt-1.5">
                        <Link href="/profile" className={`${row} text-ink hover:bg-pri-soft/60`}>
                            <Icon name="user" className="size-5 text-mute" />
                            Profile
                        </Link>
                        <Link href="/profile/class" className={`${row} text-ink hover:bg-pri-soft/60`}>
                            <Icon name="book" className="size-5 text-mute" />
                            Class and group
                        </Link>
                        <Link href="/parent" className={`${row} text-ink hover:bg-pri-soft/60`}>
                            <Icon name="user" className="size-5 text-mute" />
                            For parents · অভিভাবক
                        </Link>
                        {user.is_staff && (
                            <Link href="/admin" className={`${row} text-warn hover:bg-warn-soft`}>
                                <Icon name="shield" className="size-5" />
                                Admin panel
                            </Link>
                        )}
                        <button
                            type="button"
                            onClick={() => router.post('/logout')}
                            className={`${row} text-bad hover:bg-bad-soft`}
                        >
                            <Icon name="logout" className="size-5" />
                            Sign out
                        </button>
                    </div>
                </div>
            )}
        </div>
    );
}

/** Phone and tablet navigation: the four most used places within thumb reach, everything else under More. */
export function TabBar() {
    const path = usePath();
    const all = useGroups();
    const parentOnly = useParentOnly();
    const [sheet, setSheet] = useState(false);

    useEffect(() => setSheet(false), [path]);
    useEffect(() => {
        if (!sheet) return;
        const escape = (e: KeyboardEvent) => e.key === 'Escape' && setSheet(false);
        document.addEventListener('keydown', escape);
        document.body.style.overflow = 'hidden';
        return () => {
            document.removeEventListener('keydown', escape);
            document.body.style.overflow = '';
        };
    }, [sheet]);

    if (parentOnly) return null;

    const questionsGroup = all.find((g) => g.label === 'Questions');
    const questions = questionsGroup ? questionsGroup.items : [];
    const tabs: { href: string; label: string; icon: IconName; active: boolean }[] = [
        { href: home.href, label: 'Home', icon: 'home', active: !sheet && isActive(path, home.href) },
        { href: mock.href, label: 'Mock test', icon: 'timer', active: !sheet && isActive(path, mock.href) },
        ...(questions.length > 0
            ? [
                  {
                      href: '/bank',
                      label: 'Questions',
                      icon: 'book' as IconName,
                      active: !sheet && questions.some((i) => isActive(path, i.href)),
                  },
              ]
            : []),
        { href: '/progress', label: 'Progress', icon: 'chart', active: !sheet && isActive(path, '/progress') },
    ];
    const moreActive =
        !sheet && !tabs.some((t) => t.active) && all.some((g) => g.items.some((i) => isActive(path, i.href)));
    const tab = (active: boolean) =>
        `flex min-w-0 flex-1 flex-col items-center justify-center gap-0.5 text-[11px] font-medium ${focus} ${
            active ? 'text-pri' : 'text-mute'
        }`;

    return (
        <>
            <nav
                aria-label="Main"
                className="fixed inset-x-0 bottom-0 z-40 border-t border-line bg-bg/95 pb-[env(safe-area-inset-bottom)] backdrop-blur lg:hidden print:hidden"
            >
                <div className="mx-auto flex h-16 max-w-xl">
                    {tabs.map((t) => (
                        <Link
                            key={t.label}
                            href={t.href}
                            aria-current={t.active ? 'page' : undefined}
                            className={tab(t.active)}
                        >
                            <span
                                className={`grid h-7 w-12 place-items-center rounded-full ${t.active ? 'bg-pri-soft' : ''}`}
                            >
                                <Icon name={t.icon} />
                            </span>
                            <span className="truncate">{t.label}</span>
                        </Link>
                    ))}
                    <button
                        type="button"
                        aria-expanded={sheet}
                        onClick={() => setSheet(!sheet)}
                        className={tab(sheet || moreActive)}
                    >
                        <span
                            className={`grid h-7 w-12 place-items-center rounded-full ${sheet || moreActive ? 'bg-pri-soft' : ''}`}
                        >
                            <Icon name="grid" />
                        </span>
                        <span>More</span>
                    </button>
                </div>
            </nav>
            {sheet && (
                <div className="fixed inset-0 z-30 lg:hidden" role="dialog" aria-modal="true" aria-label="All pages">
                    <button
                        type="button"
                        aria-label="Close"
                        className="absolute inset-0 bg-black/40"
                        onClick={() => setSheet(false)}
                    />
                    <div className="absolute inset-x-0 bottom-[var(--tabbar)] mx-auto max-h-[75dvh] max-w-xl overflow-y-auto rounded-t-2xl border border-b-0 border-line bg-card p-3 pb-4 shadow-[0_-8px_30px_rgb(0_0_0/.18)]">
                        {all.map((g) => (
                            <section key={g.label} className="mb-2 last:mb-0">
                                <h2 className="px-3 pb-1 pt-2 text-xs font-semibold text-mute">{g.label}</h2>
                                {g.items.map((i) => (
                                    <MenuItem key={i.href} item={i} active={isActive(path, i.href)} />
                                ))}
                            </section>
                        ))}
                    </div>
                </div>
            )}
        </>
    );
}
