import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useId, useRef, useState } from 'react';
import Icon, { type IconName } from '@/components/Icon';
import type { AuthUser, SharedProps } from '@/types';
import { roleText } from '@/types';

type Category = 'school' | 'board' | 'admission' | 'job' | 'ielts' | 'english';
type Tone = 'green' | 'amber' | 'red' | 'blue' | 'purple';
type Item = {
    href: string;
    label: string;
    bn: string;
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
type Group = { label: string; bn: string; icon: IconName; items: Item[] };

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
        label: 'Study',
        bn: 'পড়াশোনা',
        icon: 'book',
        items: [
            {
                href: '/dashboard#subjects',
                label: 'Subjects',
                bn: 'বিষয়',
                hint: 'Chapters to read and practise',
                icon: 'book',
                tone: 'green',
            },
            {
                href: '/bank',
                label: 'Board questions',
                bn: 'বোর্ড প্রশ্ন',
                hint: 'Past SSC, HSC and admission MCQs',
                icon: 'list',
                tone: 'blue',
                categories: ['board', 'admission'],
            },
            {
                href: '/creative',
                label: 'Creative questions',
                bn: 'সৃজনশীল প্রশ্ন',
                hint: 'CQ with model answers',
                icon: 'pen',
                tone: 'purple',
                categories: ['board', 'admission'],
            },
            {
                href: '/tutor',
                label: 'AI tutor',
                bn: 'AI শিক্ষক',
                hint: 'Ask anything in your syllabus',
                icon: 'chat',
                tone: 'amber',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/ask',
                label: 'Ask a question',
                bn: 'প্রশ্ন করো',
                hint: 'The AI tutor answers, teachers check',
                icon: 'chat',
                tone: 'green',
            },
            {
                href: '/ielts/writing',
                label: 'IELTS Writing',
                bn: 'IELTS রাইটিং',
                hint: 'Band scores and feedback on your essay',
                icon: 'pen',
                tone: 'purple',
                ielts: true,
                categories: ['ielts', ...olderStudents],
            },
            {
                href: '/ielts/speaking',
                label: 'IELTS Speaking',
                bn: 'IELTS স্পিকিং',
                hint: 'Speak, then get band estimates',
                icon: 'mic',
                tone: 'red',
                ielts: true,
                categories: ['ielts', ...olderStudents],
            },
            {
                href: '/snap',
                label: 'Snap a question',
                bn: 'ছবি তুলে প্রশ্ন',
                hint: 'Photograph any question for a step-by-step answer',
                icon: 'search',
                tone: 'blue',
                categories: ['school'],
            },
            {
                href: '/current-affairs',
                label: 'Current affairs',
                bn: 'সাম্প্রতিক ঘটনা',
                hint: 'Each month’s news, 100 questions a month',
                icon: 'megaphone',
                tone: 'red',
                categories: ['job'],
            },
        ],
    },
    {
        label: 'Practise',
        bn: 'অনুশীলন',
        icon: 'pen',
        items: [
            {
                href: '/mistakes',
                label: 'My mistakes',
                bn: 'আমার ভুল',
                hint: 'Wrong answers due for review today',
                icon: 'refresh',
                tone: 'red',
            },
            {
                href: '/ai-practice',
                label: 'AI practice',
                bn: 'AI অনুশীলন',
                hint: 'Fresh questions on one chapter',
                icon: 'sparkles',
                tone: 'purple',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/bookmarks',
                label: 'Saved',
                bn: 'সংরক্ষিত',
                hint: 'Questions you kept, with notes',
                icon: 'bookmark',
                tone: 'blue',
            },
            {
                href: '/friends',
                label: 'Friends',
                bn: 'বন্ধু',
                hint: 'Challenges and study groups',
                icon: 'user',
                tone: 'green',
            },
            {
                href: '/quests',
                label: 'Quests',
                bn: 'লক্ষ্য ও ব্যাজ',
                hint: 'Goals, badges and pictures to share',
                icon: 'award',
                tone: 'amber',
            },
            {
                href: '/school-battle',
                label: 'School battle',
                bn: 'স্কুলের লড়াই',
                hint: 'Your school against the rest',
                icon: 'trophy',
                tone: 'red',
                categories: ['school'],
            },
        ],
    },
    {
        label: 'Exams',
        bn: 'পরীক্ষা',
        icon: 'timer',
        items: [
            {
                href: '/tests/new',
                label: 'Mock test',
                bn: 'মডেল টেস্ট',
                hint: 'Timed, with negative marking',
                icon: 'timer',
                tone: 'green',
            },
            {
                href: '/exams',
                label: 'Live and model exams',
                bn: 'লাইভ পরীক্ষা',
                hint: 'Sit with everyone, see your rank',
                icon: 'calendar',
                tone: 'red',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/tests',
                label: 'My tests',
                bn: 'আমার পরীক্ষা',
                hint: 'Every test you have taken',
                icon: 'list',
                tone: 'blue',
            },
            {
                href: '/results',
                label: 'Results',
                bn: 'ফলাফল',
                hint: 'Board, BCS and job results by roll',
                icon: 'award',
                tone: 'amber',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/notices',
                label: 'Notices',
                bn: 'নোটিশ',
                hint: 'Exam dates and announcements',
                icon: 'megaphone',
                tone: 'blue',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/circulars',
                label: 'Circulars',
                bn: 'বিজ্ঞপ্তি',
                hint: 'Admission and job circulars for your group',
                icon: 'list',
                tone: 'purple',
                plain: true,
                categories: ['admission', 'job'],
            },
        ],
    },
    {
        label: 'Me',
        bn: 'আমি',
        icon: 'user',
        items: [
            {
                href: '/progress',
                label: 'Progress',
                bn: 'অগ্রগতি',
                hint: 'Strong and weak chapters',
                icon: 'chart',
                tone: 'green',
            },
            {
                href: '/leaderboard',
                label: 'Leaderboard',
                bn: 'লিডারবোর্ড',
                hint: 'This week in your group and district',
                icon: 'trophy',
                tone: 'amber',
                categories: ['board', 'admission', 'job'],
            },
            {
                href: '/classes',
                label: 'My classes',
                bn: 'আমার ক্লাস',
                hint: 'Homework from your teachers',
                icon: 'book',
                tone: 'purple',
                categories: ['school'],
            },
            {
                href: '/profile',
                label: 'Profile',
                bn: 'প্রোফাইল',
                hint: 'Your details, class and group',
                icon: 'user',
                tone: 'red',
            },
            {
                href: '/help',
                label: 'Help',
                bn: 'সাহায্য',
                hint: 'How Prostuti works',
                icon: 'chat',
                tone: 'purple',
            },
        ],
    },
];

function usePath() {
    return usePage().url.split(/[?#]/)[0];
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
    if (href === '/tests') return /^\/tests\/\d+/.test(path);
    if (href === '/dashboard#subjects') return path.startsWith('/subjects/');
    return path.startsWith(href + '/');
}

function useGroups() {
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

const pill =
    'inline-flex h-9 items-center gap-1.5 whitespace-nowrap rounded-lg px-3 text-sm font-medium transition-colors';
const pillState = (active: boolean, open = false) =>
    active
        ? 'bg-pri-soft text-pri'
        : open
          ? 'bg-pri-soft/60 text-ink'
          : 'text-mute hover:bg-pri-soft/60 hover:text-ink';
export const focus = 'outline-none focus-visible:ring-2 focus-visible:ring-pri/40';

function MenuItem({ item, active, onSelect }: { item: Item; active: boolean; onSelect: () => void }) {
    const Tag = item.plain ? 'a' : Link;
    return (
        <Tag
            href={item.href}
            onClick={onSelect}
            aria-current={active ? 'page' : undefined}
            className={`flex items-center gap-3 rounded-xl px-3 py-2.5 ${focus} ${active ? 'bg-pri-soft' : 'hover:bg-pri-soft/60'}`}
        >
            <span className={`grid size-10 shrink-0 place-items-center rounded-xl ${tones[item.tone]}`}>
                <Icon name={item.icon} />
            </span>
            <span className="min-w-0">
                <span className={`block text-sm font-semibold ${active ? 'text-pri' : 'text-ink'}`}>
                    {item.label} · {item.bn}
                </span>
                <span className="block text-xs text-mute">{item.hint}</span>
            </span>
        </Tag>
    );
}

/** A large colour tile for the phone sheets. */
function MenuTile({ item, active, onSelect }: { item: Item; active: boolean; onSelect: () => void }) {
    const Tag = item.plain ? 'a' : Link;
    return (
        <Tag
            href={item.href}
            onClick={onSelect}
            aria-current={active ? 'page' : undefined}
            className={`flex flex-col items-center gap-1.5 rounded-2xl px-1 py-3 text-center ${focus} ${active ? 'bg-pri-soft' : 'active:bg-pri-soft/60'}`}
        >
            <span className={`grid size-14 place-items-center rounded-2xl ${tones[item.tone]}`}>
                <Icon name={item.icon} className="size-7" />
            </span>
            <span className="text-sm font-semibold leading-tight">{item.label}</span>
            <span className="text-[13px] leading-tight text-mute">{item.bn}</span>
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
                <div id={id} className="card absolute left-0 top-full z-50 mt-2 w-80 p-1.5">
                    {group.items.map((i) => (
                        <MenuItem
                            key={i.href}
                            item={i}
                            active={isActive(path, i.href)}
                            onSelect={() => setOpen(false)}
                        />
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

/** Every study page needs a class or exam group, so the menu waits until one is picked. */
const useNoGroup = () => !usePage<SharedProps>().props.auth.user?.track;

export function DesktopNav() {
    const path = usePath();
    const shown = useGroups();
    const parentOnly = useParentOnly();
    const noGroup = useNoGroup();

    if (parentOnly) {
        return (
            <nav aria-label="Main" className="flex items-center gap-1">
                <Link href="/parent" className={`${pill} ${focus} ${pillState(isActive(path, '/parent'))}`}>
                    My children · সন্তান
                </Link>
            </nav>
        );
    }
    if (noGroup) return null;

    return (
        <nav aria-label="Main" className="hidden items-center gap-1 lg:flex">
            <Link
                href="/dashboard"
                aria-current={path === '/dashboard' ? 'page' : undefined}
                className={`${pill} ${focus} ${pillState(path === '/dashboard')}`}
            >
                Home
            </Link>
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

    const tab = (active: boolean) =>
        `flex min-w-0 flex-1 flex-col items-center justify-center gap-0.5 text-xs font-medium ${focus} ${
            active ? 'text-pri' : 'text-mute'
        }`;
    const bubble = (active: boolean) => `grid h-7 w-12 place-items-center rounded-full ${active ? 'bg-pri-soft' : ''}`;
    const onHome = !sheet && path === '/dashboard';

    return (
        <>
            <nav
                aria-label="Main"
                className="fixed inset-x-0 bottom-0 z-40 border-t border-line bg-bg/95 pb-[env(safe-area-inset-bottom)] backdrop-blur lg:hidden print:hidden"
            >
                <div className="mx-auto flex h-16 max-w-xl">
                    <Link
                        href="/dashboard"
                        onClick={() => setSheet(null)}
                        aria-current={onHome ? 'page' : undefined}
                        className={tab(onHome)}
                    >
                        <span className={bubble(onHome)}>
                            <Icon name="home" />
                        </span>
                        <span>Home</span>
                    </Link>
                    {all.map((g) => {
                        const active = sheet ? sheet === g.label : g.items.some((i) => isActive(path, i.href));
                        return (
                            <button
                                key={g.label}
                                type="button"
                                aria-expanded={sheet === g.label}
                                onClick={() => setSheet(sheet === g.label ? null : g.label)}
                                className={tab(active)}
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
                    aria-label={`${open.label} pages`}
                >
                    <button
                        type="button"
                        aria-label="Close"
                        className="absolute inset-0 bg-black/40"
                        onClick={() => setSheet(null)}
                    />
                    <div className="absolute inset-x-0 bottom-[var(--tabbar)] mx-auto max-h-[75dvh] max-w-xl overflow-y-auto rounded-t-2xl border border-b-0 border-line bg-card p-3 pb-4 shadow-[0_-8px_30px_rgb(0_0_0/.18)]">
                        <h2 className="px-2 pb-2 pt-1 font-semibold">
                            {open.label} · {open.bn}
                        </h2>
                        <div className="grid grid-cols-3 gap-1">
                            {open.items.map((i) => (
                                <MenuTile
                                    key={i.href}
                                    item={i}
                                    active={isActive(path, i.href)}
                                    onSelect={() => setSheet(null)}
                                />
                            ))}
                        </div>
                    </div>
                </div>
            )}
        </>
    );
}
