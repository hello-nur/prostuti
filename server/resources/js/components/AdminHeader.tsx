import { Link, router, usePage } from '@inertiajs/react';
import { type FormEvent, useId, useState } from 'react';
import Icon from '@/components/Icon';
import { Avatar, focus, usePopover } from '@/components/SiteNav';
import { type AuthUser, roleText, type SharedProps, type StaffAlert } from '@/types';

const iconButton = `relative grid size-9 place-items-center rounded-full text-mute hover:bg-pri-soft/60 hover:text-ink ${focus}`;

function QuestionSearch() {
    const { url } = usePage();
    const current = url.startsWith('/admin/questions')
        ? (new URLSearchParams(url.split('?')[1] ?? '').get('search') ?? '')
        : '';
    const [text, setText] = useState(current);

    const submit = (e: FormEvent) => {
        e.preventDefault();
        router.get('/admin/questions', text.trim() ? { search: text.trim() } : {});
    };

    return (
        <form role="search" onSubmit={submit} className="relative w-full max-w-sm">
            <Icon
                name="search"
                className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-mute"
            />
            <input
                type="search"
                value={text}
                onChange={(e) => setText(e.target.value)}
                placeholder="Search questions"
                aria-label="Search questions"
                className="field h-9 w-full pl-9"
            />
        </form>
    );
}

function AlertBell({ alerts }: { alerts: StaffAlert[] }) {
    const { open, setOpen, ref } = usePopover();
    const id = useId();
    const total = alerts.reduce((n, a) => n + a.count, 0);
    const label = total > 0 ? `Waiting for you: ${total}` : 'Nothing waiting for you';

    return (
        <div ref={ref} className="relative">
            <button
                type="button"
                aria-expanded={open}
                aria-controls={id}
                aria-label={label}
                title={label}
                onClick={() => setOpen(!open)}
                className={`${iconButton} ${open ? 'bg-pri-soft text-pri' : ''}`}
            >
                <Icon name="bell" />
                {total > 0 && (
                    <span className="absolute -right-0.5 -top-0.5 grid h-4.5 min-w-4.5 place-items-center rounded-full bg-bad px-1 text-[10px] font-bold leading-none text-white">
                        {total > 99 ? '99+' : total}
                    </span>
                )}
            </button>
            {open && (
                <div id={id} className="card absolute right-0 top-full z-50 mt-2 w-72 p-1.5">
                    <p className="px-3 pb-2 pt-1.5 text-xs font-semibold uppercase tracking-wide text-mute">
                        Waiting for you
                    </p>
                    {alerts.length === 0 ? (
                        <p className="px-3 pb-3 text-sm text-mute">All clear. Nothing needs you right now.</p>
                    ) : (
                        alerts.map((a) => (
                            <Link
                                key={a.href}
                                href={a.href}
                                className={`flex items-center justify-between gap-3 rounded-lg px-3 py-2.5 text-sm hover:bg-pri-soft/60 ${focus}`}
                            >
                                <span>{a.label}</span>
                                <span className="rounded-full bg-bad-soft px-2 py-0.5 text-xs font-bold text-bad">
                                    {a.count}
                                </span>
                            </Link>
                        ))
                    )}
                </div>
            )}
        </div>
    );
}

function StaffMenu({ user }: { user: AuthUser }) {
    const { open, setOpen, ref } = usePopover();
    const id = useId();
    const row = `flex h-10 w-full items-center gap-3 rounded-lg px-3 text-sm font-medium text-ink hover:bg-pri-soft/60 ${focus}`;

    return (
        <div ref={ref} className="relative">
            <button
                type="button"
                aria-expanded={open}
                aria-controls={id}
                aria-label="Your account"
                onClick={() => setOpen(!open)}
                className={`flex items-center gap-2 rounded-full py-0.5 pl-0.5 pr-2 ${focus} ${open ? 'ring-2 ring-pri/40' : 'hover:bg-pri-soft/60'}`}
            >
                <Avatar user={user} className="size-8" />
                <span className="hidden text-left leading-tight md:block">
                    <span className="block max-w-40 truncate text-sm font-semibold">{user.name}</span>
                    <span className="block text-xs text-mute">{user.role_names.join(', ') || roleText[user.role]}</span>
                </span>
                <Icon name="chevron" className="size-4 text-mute" />
            </button>
            {open && (
                <div id={id} className="card absolute right-0 top-full z-50 mt-2 w-64 p-1.5">
                    <div className="border-b border-line px-3 pb-3 pt-2">
                        <p className="truncate text-sm font-semibold">{user.name}</p>
                        <p className="truncate text-xs text-mute">
                            {user.role_names.join(', ') || roleText[user.role]}
                            {user.email ? ` · ${user.email}` : ''}
                        </p>
                    </div>
                    <div className="pt-1.5">
                        <Link href="/two-factor" className={row}>
                            <Icon name="shield" className="size-5 text-mute" />
                            {user.has_two_factor ? 'Two-factor: on' : 'Set up two-factor'}
                        </Link>
                        <Link href="/password" className={row}>
                            <Icon name="key" className="size-5 text-mute" />
                            {user.has_password ? 'Change password' : 'Add a password'}
                        </Link>
                        <Link href={user.track ? '/dashboard' : '/profile/class'} className={row}>
                            <Icon name="external" className="size-5 text-mute" />
                            Student site
                        </Link>
                        <button
                            type="button"
                            onClick={() => router.post('/logout')}
                            className={`flex h-10 w-full items-center gap-3 rounded-lg px-3 text-sm font-medium text-bad hover:bg-bad-soft ${focus}`}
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

/** The admin panel's top bar: question search, a quick way to write a question, what is waiting, and the account. */
export default function AdminHeader() {
    const { auth, alerts } = usePage<SharedProps & { alerts?: StaffAlert[] }>().props;
    const user = auth.user!;

    return (
        <header className="sticky top-0 z-30 flex print:hidden h-16 items-center gap-3 border-b border-line bg-bg/85 px-4 backdrop-blur lg:px-8">
            <QuestionSearch />
            <div className="ml-auto flex items-center gap-2">
                <Link
                    href="/admin/questions/create"
                    className="btn-pri hidden h-9 items-center gap-1.5 py-0 sm:inline-flex"
                >
                    <Icon name="plus" className="size-4" />
                    New question
                </Link>
                <Link href="/admin/questions/create" aria-label="New question" className={`${iconButton} sm:hidden`}>
                    <Icon name="plus" />
                </Link>
                <AlertBell alerts={alerts ?? []} />
                <StaffMenu user={user} />
            </div>
        </header>
    );
}
