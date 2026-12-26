import { Link } from '@inertiajs/react';
import AdminArt from '@/components/AdminArt';
import { useAdminMenu } from '@/components/AdminNav';
import { focus } from '@/components/SiteNav';
import AdminLayout from '@/layouts/AdminLayout';
import { type AdminPage, groupsOf } from '@/lib/adminMenu';

function Cards({ items }: { items: AdminPage[] }) {
    return (
        <div className="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {items.map((i) => (
                <Link
                    key={i.href}
                    href={i.href}
                    className={`card flex items-center gap-3 p-4 hover:border-pri ${focus}`}
                >
                    <AdminArt page={i} />
                    <span className="min-w-0">
                        <span className="block font-semibold leading-snug">{i.label}</span>
                        <span lang="bn" className="block text-sm text-mute">
                            {i.labelBn}
                        </span>
                        <span className="mt-0.5 block text-xs text-mute">{i.hint}</span>
                    </span>
                </Link>
            ))}
        </div>
    );
}

/** Every admin page the staff member may open, on one screen, with what each is for. */
export default function AdminMenu() {
    const { menu } = useAdminMenu();

    return (
        <AdminLayout title="All pages">
            <h1 className="text-2xl font-bold">All pages · সব পাতা</h1>
            <p className="mt-1 text-sm text-mute">Everything you can manage, in the same places as the menu.</p>
            {menu.map((p) => (
                <section key={p.key} id={p.key} className="mt-8 scroll-mt-20">
                    <h2 className="text-xl font-bold">
                        {p.title}{' '}
                        <span lang="bn" className="text-base font-normal text-mute">
                            {p.titleBn}
                        </span>
                    </h2>
                    {p.groups ? (
                        groupsOf(p).map((g) => (
                            <div key={g.key}>
                                <h3 className="mt-5 font-semibold">
                                    {g.label}{' '}
                                    <span lang="bn" className="font-normal text-mute">
                                        {g.labelBn}
                                    </span>
                                </h3>
                                <Cards items={g.items} />
                            </div>
                        ))
                    ) : (
                        <Cards items={p.items} />
                    )}
                </section>
            ))}
        </AdminLayout>
    );
}
