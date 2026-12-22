import { useForm } from '@inertiajs/react';
import ParentSteps from '@/components/ParentSteps';
import AdminLayout from '@/layouts/AdminLayout';

interface Parents {
    weekly_sms: boolean;
    max_children: number;
    sms_en: string;
    sms_bn: string;
}

export default function AdminParents({
    parents,
    defaults,
    stats,
}: {
    parents: Parents;
    defaults: Parents;
    stats: { links: number; parents: number; children: number; weekly_sms: number };
}) {
    const form = useForm<Parents>({ ...defaults, ...parents });

    return (
        <AdminLayout title="Parents">
            <h1 className="text-2xl font-bold">Parents · অভিভাবক</h1>
            <p className="mt-1 text-sm text-mute">
                Parents link to a child with the code on the child’s profile and get a read-only weekly summary. ·{' '}
                {stats.parents} parents follow {stats.children} children; {stats.weekly_sms} weekly texts.
            </p>
            <section className="card mt-6 p-5 text-sm">
                <h2 className="font-semibold">How a parent gets access · অভিভাবক যেভাবে যুক্ত হন</h2>
                <ParentSteps />
                <p className="mt-3 text-mute">
                    Send parents to{' '}
                    <a href="/for-parents" target="_blank" rel="noreferrer" className="text-pri hover:underline">
                        the parents’ guide
                    </a>
                    . You do not need to approve anyone: the child’s code is the permission. The child can remove a
                    parent or make a new code on their profile, and a parent can stop following on their own page.
                </p>
            </section>
            <form
                className="card mt-6 grid gap-4 p-5 text-sm"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/admin/parents', { preserveScroll: true });
                }}
            >
                <label className="flex items-center gap-2">
                    <input
                        type="checkbox"
                        checked={form.data.weekly_sms}
                        onChange={(e) => form.setData('weekly_sms', e.target.checked)}
                    />
                    Send the weekly summary by text message to parents who ask for it (Saturday morning) · সাপ্তাহিক এসএমএস
                </label>
                <label className="block">
                    <span className="font-medium">
                        Children one parent account may follow · এক অভিভাবকের সর্বোচ্চ সন্তান
                    </span>
                    <input
                        type="number"
                        className="field mt-1 w-32"
                        value={form.data.max_children}
                        onChange={(e) => form.setData('max_children', Number(e.target.value))}
                    />
                    {form.errors.max_children && <span className="text-xs text-bad">{form.errors.max_children}</span>}
                </label>
                {(['sms_bn', 'sms_en'] as const).map((k) => (
                    <label key={k} className="block">
                        <span className="font-medium">
                            {k === 'sms_bn' ? 'Text in Bangla · বাংলা বার্তা' : 'Text in English · ইংরেজি বার্তা'}
                        </span>
                        <textarea
                            className="field mt-1 h-20"
                            value={form.data[k]}
                            onChange={(e) => form.setData(k, e.target.value)}
                        />
                        {form.errors[k] && <span className="text-xs text-bad">{form.errors[k]}</span>}
                    </label>
                ))}
                <p className="text-xs text-mute">
                    Fill-ins: {'{name}'} (first name only), {'{streak}'}, {'{mastered}'}, {'{mocks}'}, {'{answers}'},{' '}
                    {'{link}'} (the private summary page; required).
                </p>
                <div>
                    <button className="btn-pri" disabled={form.processing}>
                        Save · সংরক্ষণ
                    </button>
                </div>
            </form>
        </AdminLayout>
    );
}
