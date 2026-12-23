import { Link, router, usePage } from '@inertiajs/react';
import { type FormEvent, useId, useState } from 'react';
import AdminArt from '@/components/AdminArt';
import { useAdminMenu } from '@/components/AdminNav';
import Icon from '@/components/Icon';
import Logo from '@/components/Logo';
import { Avatar, focus, usePopover } from '@/components/SiteNav';
import { ThemeButton, ThemeChoice } from '@/components/ThemeSwitch';
import { findPages } from '@/lib/adminMenu';
import { type AuthUser, can, roleText, type SharedProps, type StaffAlert } from '@/types';

const iconButton = `relative grid size-9 place-items-center rounded-full text-mute hover:bg-pri-soft/60 hover:text-ink ${focus}`;

/** One search for the whole panel: admin pages by name or purpose, and the words of a question. */
function Finder({ user }: { user: AuthUser }) {
    const { open, setOpen, ref } = usePopover();
    const [text, setText] = useState('');
    const { menu } = useAdminMenu();
    const typed = text.trim();
    const pages = typed ? findPages(menu, typed).slice(0, 7) : menu.flatMap((p) => p.items.slice(0, 1));
    const questions =
        typed && (can(user, 'questions.view') || can(user, 'questions.edit'))
            ? `/admin/questions?search=${encodeURIComponent(typed)}`
            : null;

    const submit = (e: FormEvent) => {
        e.preventDefault();
        const to = typed ? (pages[0]?.href ?? questions) : null;
        if (to) router.visit(to);
    };
    const row = `flex items-center gap-3 rounded-xl px-2 py-2 hover:bg-pri-soft/60 ${focus}`;

    return (
        <div ref={ref} className="ml-auto sm:relative sm:ml-0 sm:w-full sm:max-w-md">
            <button
                type="button"
                aria-expanded={open}
                aria-label="Find a page or a question"
                onClick={() => {
                    setText('');
                    setOpen(!open);
                }}
                className={`grid size-10 place-items-center rounded-full border border-line bg-card text-mute hover:text-ink sm:flex sm:w-full sm:justify-start sm:gap-2.5 sm:px-4 ${focus}`}
            >
                <Icon name="search" />
                <span className="hidden truncate text-sm sm:block">
                    Find a page or a question · <span lang="bn">খুঁজুন</span>
                </span>
            </button>
            {open && (
                <div className="absolute inset-x-2 top-2 z-50 rounded-3xl border border-line bg-card p-3 shadow-[0_12px_40px_rgb(0_0_0/.22)] sm:inset-x-0 sm:-top-1">
                    <form role="search" onSubmit={submit} className="flex items-center gap-2">
                        <input
                            type="search"
                            autoFocus
                            value={text}
                            onChange={(e) => setText(e.target.value)}
                            placeholder="Such as notice, password, SMS…"
                            aria-label="Find a page or a question"
                            className="field"
                        />
                        <button
                            type="button"
                            aria-label="Close"
                            onClick={() => setOpen(false)}
                            className={`${iconButton} shrink-0`}
                        >
                            <Icon name="close" />
                        </button>
                    </form>
                    <div className="mt-2 max-h-[60dvh] overflow-y-auto">
                        {pages.map((i) => (
                            <Link key={i.href} href={i.href} onClick={() => setOpen(false)} className={row}>
                                <AdminArt page={i} small />
                                <span className="min-w-0">
                                    <span className="block text-sm font-semibold">
                                        {i.label}{' '}
                                        <span lang="bn" className="font-normal text-mute">
                                            {i.labelBn}
                                        </span>
                                    </span>
                                    <span className="block text-xs text-mute">{i.hint}</span>
                                </span>
                            </Link>
                        ))}
                        {typed && pages.length === 0 && (
                            <p className="px-2 py-2 text-sm text-mute">No page has that name.</p>
                        )}
                        {questions && (
                            <Link href={questions} onClick={() => setOpen(false)} className={`${row} text-pri`}>
                                <span className="grid size-9 shrink-0 place-items-center">
                                    <Icon name="search" />
                                </span>
                                <span className="min-w-0 text-sm font-semibold break-words">
                                    Search questions for “{typed}”
                                </span>
                            </Link>
                        )}
                    </div>
                </div>
            )}
        </div>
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
                <div id={id} className="card absolute right-0 top-full z-50 mt-2 w-72 max-w-[calc(100vw-2rem)] p-1.5">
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
                <span className="hidden text-left leading-tight xl:block">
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
                    <div className="border-b border-line p-2 sm:hidden">
                        <ThemeChoice />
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

/** The admin panel's top bar: search, a quick way to write a question, light or dark, what is waiting, and the account. */
export default function AdminHeader() {
    const { auth, alerts } = usePage<SharedProps & { alerts?: StaffAlert[] }>().props;
    const user = auth.user!;

    return (
        <header className="sticky top-0 z-30 bg-bg/90 backdrop-blur print:hidden">
            <div className="mx-auto flex h-16 max-w-6xl items-center gap-1.5 px-4 sm:gap-3">
                <Link href="/admin" aria-label="Admin home" className="shrink-0">
                    <Logo />
                </Link>
                <Finder user={user} />
                <div className="flex shrink-0 items-center gap-1.5 sm:ml-auto sm:gap-2">
                    {can(user, 'questions.edit') && (
                        <Link href="/admin/questions/create" className="btn-pri hidden h-10 py-0 md:inline-flex">
                            <Icon name="plus" className="size-4" />
                            New question
                        </Link>
                    )}
                    <ThemeButton className="hidden size-10 place-items-center rounded-full border border-line bg-card text-mute outline-none hover:text-ink focus-visible:ring-2 focus-visible:ring-pri/40 sm:grid" />
                    <AlertBell alerts={alerts ?? []} />
                    <StaffMenu user={user} />
                </div>
            </div>
        </header>
    );
}
