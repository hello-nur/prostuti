import { Link, usePage } from '@inertiajs/react';
import { useEffect, useId, useState } from 'react';
import AdminArt from '@/components/AdminArt';
import Icon from '@/components/Icon';
import { focus, usePopover } from '@/components/SiteNav';
import { type AdminPage, type AdminPlace, adminMenu, groupsOf, isOpen, menuPath, whereIs } from '@/lib/adminMenu';
import type { SharedProps } from '@/types';

/** The places this staff member sees, and where the open page sits in them. */
export function useAdminMenu() {
    const page = usePage<SharedProps>();
    const path = menuPath(page.url);
    const menu = adminMenu(page.props.auth.user!);

    return { path, menu, here: whereIs(menu, path) };
}

/** Pages as rows, each with what it is for. */
function PageRows({ items, path, onSelect }: { items: AdminPage[]; path: string; onSelect: () => void }) {
    return (
        <ul className="mt-2.5 divide-y divide-line">
            {items.map((i) => (
                <li key={i.href}>
                    <Link
                        href={i.href}
                        onClick={onSelect}
                        aria-current={isOpen(path, i.href) ? 'page' : undefined}
                        className={`flex min-h-14 items-center gap-3 rounded-lg px-2 py-2 ${focus} ${
                            isOpen(path, i.href) ? 'text-pri' : 'hover:text-pri'
                        }`}
                    >
                        <AdminArt page={i} small />
                        <span className="min-w-0 flex-1">
                            <span className="block text-sm font-semibold">
                                {i.label}{' '}
                                <span lang="bn" className="font-normal text-mute">
                                    {i.labelBn}
                                </span>
                            </span>
                            <span className="block text-xs text-mute">{i.hint}</span>
                        </span>
                        <Icon name="chevron" className="size-4 -rotate-90 text-mute" />
                    </Link>
                </li>
            ))}
        </ul>
    );
}

/** A place's sub-menus, one open at a time, starting with the one that holds the open page. */
function GroupPages({ place, path, onSelect }: { place: AdminPlace; path: string; onSelect: () => void }) {
    const groups = groupsOf(place);
    const [open, setOpen] = useState(
        () => (groups.find((g) => g.items.some((i) => isOpen(path, i.href))) ?? groups[0])?.key,
    );
    const id = useId();
    return (
        <ul className="space-y-2">
            {groups.map((g) => (
                <li key={g.key} className="rounded-2xl bg-bg">
                    <button
                        type="button"
                        aria-expanded={open === g.key}
                        aria-controls={`${id}-${g.key}`}
                        onClick={() => setOpen(open === g.key ? '' : g.key)}
                        className={`flex min-h-14 w-full items-center gap-3 rounded-2xl px-3 py-2 text-left ${focus} ${
                            open === g.key ? 'text-pri' : 'hover:text-pri'
                        }`}
                    >
                        <Icon name={g.icon} />
                        <span className="min-w-0 flex-1 font-semibold">
                            {g.label}{' '}
                            <span lang="bn" className="text-sm font-normal text-mute">
                                {g.labelBn}
                            </span>
                        </span>
                        <Icon
                            name="chevron"
                            className={`size-4 text-mute transition-transform ${open === g.key ? 'rotate-180' : ''}`}
                        />
                    </button>
                    <div id={`${id}-${g.key}`} hidden={open !== g.key} className="px-1 pb-1">
                        <PageRows items={g.items} path={path} onSelect={onSelect} />
                    </div>
                </li>
            ))}
        </ul>
    );
}

/** A place's pages: the first four large, the rest as rows, each with what it is for. */
function PlacePages({ place, path, onSelect }: { place: AdminPlace; path: string; onSelect: () => void }) {
    if (place.groups) return <GroupPages place={place} path={path} onSelect={onSelect} />;
    return (
        <>
            <div className="grid grid-cols-2 gap-2.5">
                {place.items.slice(0, 4).map((i) => (
                    <Link
                        key={i.href}
                        href={i.href}
                        onClick={onSelect}
                        aria-current={isOpen(path, i.href) ? 'page' : undefined}
                        className={`flex flex-col rounded-2xl border p-3 transition-colors ${focus} ${
                            isOpen(path, i.href)
                                ? 'border-pri bg-pri-soft'
                                : 'border-transparent bg-bg hover:border-pri/50'
                        }`}
                    >
                        <AdminArt page={i} />
                        <span className="mt-1.5 font-semibold leading-tight">{i.label}</span>
                        <span lang="bn" className="text-sm text-mute">
                            {i.labelBn}
                        </span>
                        <span className="mt-1 text-xs text-mute">{i.hint}</span>
                    </Link>
                ))}
            </div>
            {place.items.length > 4 && <PageRows items={place.items.slice(4)} path={path} onSelect={onSelect} />}
        </>
    );
}

const spot = (active: boolean) =>
    `flex min-w-0 flex-col items-center justify-center gap-0.5 text-xs font-semibold ${focus} ${
        active ? 'text-pri' : 'text-mute hover:text-ink'
    }`;
const bubble = (active: boolean) =>
    `grid h-8 w-13 place-items-center rounded-full transition-colors ${active ? 'bg-pri-soft' : ''}`;

/** Computer navigation: Home and the places down the left side, each opening its pages beside it. */
export function AdminSideMenu() {
    const { path, menu, here } = useAdminMenu();
    const { open, setOpen, ref } = usePopover();
    const [key, setKey] = useState('');
    const id = useId();
    const place = open ? menu.find((p) => p.key === key) : undefined;
    const links = [
        { href: '/admin', icon: 'home', label: 'Home', labelBn: 'হোম' },
        { href: '/admin/menu', icon: 'grid', label: 'All pages', labelBn: 'সব পাতা' },
    ] as const;
    const [home, all] = links.map((l) => {
        const active = !place && path === l.href;
        return (
            <Link
                key={l.href}
                href={l.href}
                onClick={() => setOpen(false)}
                aria-current={active ? 'page' : undefined}
                className={`${spot(active)} w-full py-1`}
            >
                <span className={bubble(active)}>
                    <Icon name={l.icon} className="size-6" />
                </span>
                {l.label}
                <span lang="bn" className="font-normal">
                    {l.labelBn}
                </span>
            </Link>
        );
    });

    return (
        <div ref={ref} className="hidden lg:block print:hidden">
            <nav
                aria-label="Main"
                className="fixed inset-y-0 left-0 z-40 flex w-24 flex-col gap-2 overflow-y-auto border-r border-line bg-card py-4"
            >
                {home}
                {menu.map((p) => {
                    const active = place ? place.key === p.key : here?.place.key === p.key;
                    return (
                        <button
                            key={p.key}
                            type="button"
                            aria-expanded={place?.key === p.key}
                            aria-controls={id}
                            onClick={() => {
                                setOpen(place?.key !== p.key);
                                setKey(p.key);
                            }}
                            className={`${spot(active)} w-full py-1`}
                        >
                            <span className={bubble(active)}>
                                <Icon name={p.icon} className="size-6" />
                            </span>
                            {p.label}
                            <span lang="bn" className="font-normal">
                                {p.labelBn}
                            </span>
                        </button>
                    );
                })}
                <span className="mt-auto w-full border-t border-line pt-2">{all}</span>
            </nav>
            <div id={id}>
                {place && (
                    <div className="fixed top-4 left-26 z-50 max-h-[calc(100dvh-2rem)] w-110 overflow-y-auto rounded-3xl border border-line bg-card p-4 shadow-[0_12px_40px_rgb(0_0_0/.22)]">
                        <h2 className="px-1 pb-3 text-xl font-bold">
                            {place.title}{' '}
                            <span lang="bn" className="text-base font-normal text-mute">
                                {place.titleBn}
                            </span>
                        </h2>
                        <PlacePages place={place} path={path} onSelect={() => setOpen(false)} />
                    </div>
                )}
            </div>
        </div>
    );
}

/** Phone and tablet navigation: the same places along the bottom, each opening its pages over the screen. */
export function AdminTabBar() {
    const { path, menu, here } = useAdminMenu();
    const [sheet, setSheet] = useState<string | null>(null);
    const open = menu.find((p) => p.key === sheet);
    const onHome = !sheet && path === '/admin';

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

    return (
        <>
            <nav
                aria-label="Main"
                className="fixed inset-x-0 bottom-0 z-40 border-t border-line bg-bg/95 pb-[env(safe-area-inset-bottom)] backdrop-blur lg:hidden print:hidden"
            >
                <div className="mx-auto flex h-16 max-w-xl">
                    <Link
                        href="/admin"
                        onClick={() => setSheet(null)}
                        aria-current={onHome ? 'page' : undefined}
                        className={`${spot(onHome)} flex-1`}
                    >
                        <span className={bubble(onHome)}>
                            <Icon name="home" />
                        </span>
                        Home
                    </Link>
                    {menu.map((p) => {
                        const active = sheet ? sheet === p.key : here?.place.key === p.key;
                        return (
                            <button
                                key={p.key}
                                type="button"
                                aria-expanded={sheet === p.key}
                                onClick={() => setSheet(sheet === p.key ? null : p.key)}
                                className={`${spot(active)} flex-1`}
                            >
                                <span className={bubble(active)}>
                                    <Icon name={p.icon} />
                                </span>
                                <span className="max-w-full truncate">{p.label}</span>
                            </button>
                        );
                    })}
                </div>
            </nav>
            {open && (
                <div className="fixed inset-0 z-30 lg:hidden" role="dialog" aria-modal="true" aria-label={open.title}>
                    <button
                        type="button"
                        tabIndex={-1}
                        aria-hidden="true"
                        className="absolute inset-0 bg-black/40"
                        onClick={() => setSheet(null)}
                    />
                    <div className="absolute inset-x-0 bottom-[var(--tabbar)] mx-auto max-h-[78dvh] max-w-xl overflow-y-auto rounded-t-3xl bg-card p-4 shadow-[0_-8px_30px_rgb(0_0_0/.18)]">
                        <div className="flex items-center justify-between gap-3 pb-3 pl-1">
                            <h2 className="text-xl font-bold">
                                {open.title}
                                <span lang="bn" className="block text-base font-normal text-mute">
                                    {open.titleBn}
                                </span>
                            </h2>
                            <button
                                type="button"
                                aria-label="Close"
                                onClick={() => setSheet(null)}
                                className={`grid size-11 shrink-0 place-items-center rounded-full border border-line text-mute hover:text-ink ${focus}`}
                            >
                                <Icon name="close" />
                            </button>
                        </div>
                        <PlacePages place={open} path={path} onSelect={() => setSheet(null)} />
                    </div>
                </div>
            )}
        </>
    );
}

/** Where the open page sits, such as Questions › Review queue, so nobody gets lost. */
export function AdminTrail() {
    const { path, here } = useAdminMenu();
    if (!here) return null;
    const step = `rounded hover:text-ink hover:underline ${focus}`;

    return (
        <nav
            aria-label="Where you are"
            className="mb-3 flex flex-wrap items-center gap-x-1.5 text-sm text-mute print:hidden"
        >
            <Link href="/admin" className={step}>
                Home
            </Link>
            <span aria-hidden="true">›</span>
            <Link href={`/admin/menu#${here.place.key}`} className={step}>
                {here.place.title}
            </Link>
            <span aria-hidden="true">›</span>
            {path === here.page.href ? (
                <span aria-current="page" className="font-medium text-ink">
                    {here.page.label}
                </span>
            ) : (
                <Link href={here.page.href} className={step}>
                    {here.page.label}
                </Link>
            )}
            <span lang="bn" className="hidden sm:inline">
                · {here.page.labelBn}
            </span>
        </nav>
    );
}
