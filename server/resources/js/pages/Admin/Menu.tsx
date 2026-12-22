import { Link, usePage } from '@inertiajs/react';
import Icon from '@/components/Icon';
import AdminLayout from '@/layouts/AdminLayout';
import { adminMenu } from '@/lib/adminMenu';
import type { SharedProps } from '@/types';

/** Every admin page the staff member may open, on one screen, with what each is for. */
export default function AdminMenu() {
    const user = usePage<SharedProps>().props.auth.user!;

    return (
        <AdminLayout title="All pages">
            <h1 className="text-2xl font-bold">All admin pages · সব পাতা</h1>
            <p className="mt-1 text-sm text-mute">
                Everything you can manage, with what each page is for. The same groups are in the menu.
            </p>
            {adminMenu(user).map((c) => (
                <section key={c.key} className="mt-7">
                    <h2 className="flex items-center gap-2 font-semibold">
                        <Icon name={c.icon} className="size-5 text-pri" />
                        {c.label} <span className="font-normal text-mute">· {c.labelBn}</span>
                    </h2>
                    <div className="mt-3 grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
                        {c.items.map((i) => (
                            <Link
                                key={i.href}
                                href={i.href}
                                className="card flex items-start gap-3 p-4 hover:border-pri"
                            >
                                <Icon name={i.icon} className="mt-0.5 size-5 shrink-0 text-mute" />
                                <span>
                                    <span className="block text-sm font-semibold">{i.label}</span>
                                    <span className="mt-0.5 block text-xs text-mute">{i.hint}</span>
                                </span>
                            </Link>
                        ))}
                    </div>
                </section>
            ))}
        </AdminLayout>
    );
}
