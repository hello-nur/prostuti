import { siteName } from '@/lib/brand';
import { Link, useForm } from '@inertiajs/react';
import type { ReactNode } from 'react';
import AdminLayout from '@/layouts/AdminLayout';

type Who = 'everyone' | 'paid' | 'off';

interface Prices {
    month: number;
    quarter: number;
    year: number;
}

interface Way {
    on: boolean;
    number: string;
    business: boolean;
    senders: string;
    note_en: string;
    note_bn: string;
}

type WayKey = 'bkash' | 'nagad' | 'rocket' | 'bank' | 'other';

interface Plans {
    student: { on: boolean; prices: Prices; exam_plan: Who; battles_per_day: number; groups: number };
    teacher: {
        on: boolean;
        prices: Prices;
        clean_papers: Who;
        paper_sets: Who;
        papers_free: number;
        papers_pro: number;
    };
    pay: Record<WayKey, Way> & { other_en: string; other_bn: string; auto: boolean; trial_hours: number };
    remind_days: number;
    refund_days: number;
    helpers: {
        on: boolean;
        xp: number;
        per_day: number;
        weekly_top: number;
        weekly_min: number;
        weekly_days: number;
    };
}

const lengths: [keyof Prices, string][] = [
    ['month', '1 month (30 days)'],
    ['quarter', '3 months (90 days)'],
    ['year', '1 year (365 days)'],
];

const ways: [WayKey, string, string][] = [
    ['bkash', 'bKash', 'Number people send money to'],
    ['nagad', 'Nagad', 'Number people send money to'],
    ['rocket', 'Rocket', 'Number people send money to'],
    ['bank', 'Bank · ব্যাংক', 'Account name, number, bank and branch'],
    ['other', 'Another way · অন্য মাধ্যম', 'Account or number, and where it is'],
];

function Section({ title, hint, children }: { title: string; hint: string; children: ReactNode }) {
    return (
        <section className="card p-5" aria-label={title}>
            <h2 className="text-lg font-semibold">{title}</h2>
            <p className="mt-1 mb-4 text-sm text-mute">{hint}</p>
            {children}
        </section>
    );
}

function Tick({ label, checked, onChange }: { label: string; checked: boolean; onChange: (on: boolean) => void }) {
    return (
        <label className="flex items-center gap-2 font-medium">
            <input type="checkbox" checked={checked} onChange={(e) => onChange(e.target.checked)} />
            {label}
        </label>
    );
}

function Amount({
    label,
    hint,
    value,
    error,
    onChange,
}: {
    label: string;
    hint?: string;
    value: number;
    error?: string;
    onChange: (value: number) => void;
}) {
    return (
        <label className="block text-sm">
            <span className="font-medium">{label}</span>
            <input
                type="number"
                min={0}
                className="field mt-1"
                value={value}
                aria-invalid={!!error}
                onChange={(e) => onChange(Number(e.target.value))}
            />
            {hint && <span className="mt-1 block text-xs text-mute">{hint}</span>}
            {error && <span className="mt-1 block text-xs text-bad">{error}</span>}
        </label>
    );
}

function WhoGets({
    label,
    hint,
    value,
    paid,
    onChange,
}: {
    label: string;
    hint: string;
    value: Who;
    /** The name of the plan. */
    paid: string;
    onChange: (value: Who) => void;
}) {
    return (
        <label className="block text-sm">
            <span className="font-medium">{label}</span>
            <select className="field mt-1" value={value} onChange={(e) => onChange(e.target.value as Who)}>
                <option value="paid">Only with {paid}</option>
                <option value="everyone">Free for everyone</option>
                <option value="off">Off for everyone</option>
            </select>
            <span className="mt-1 block text-xs text-mute">{hint}</span>
        </label>
    );
}

export default function PlansPage({ plans, free }: { plans: Plans; free: { battles: number; groups: number } }) {
    const form = useForm(plans);
    const { data } = form;
    const errors = form.errors as Record<string, string | undefined>;
    const student = (change: Partial<Plans['student']>) => form.setData('student', { ...data.student, ...change });
    const teacher = (change: Partial<Plans['teacher']>) => form.setData('teacher', { ...data.teacher, ...change });
    const helpers = (change: Partial<Plans['helpers']>) => form.setData('helpers', { ...data.helpers, ...change });
    const pay = (change: Partial<Plans['pay']>) => form.setData('pay', { ...data.pay, ...change });
    const way = (key: WayKey, change: Partial<Way>) => pay({ [key]: { ...data.pay[key], ...change } });
    const open = ways.some(([key]) => data.pay[key].on && data.pay[key].number.trim());
    const prices = (plan: 'student' | 'teacher') => (
        <div className="grid gap-3 sm:grid-cols-3">
            {lengths.map(([key, label]) => (
                <Amount
                    key={key}
                    label={`${label}, taka`}
                    value={data[plan].prices[key]}
                    error={errors[`${plan}.prices.${key}`]}
                    onChange={(value) => {
                        const next = { ...data[plan].prices, [key]: value };
                        if (plan === 'student') student({ prices: next });
                        else teacher({ prices: next });
                    }}
                />
            ))}
        </div>
    );

    return (
        <AdminLayout title="Plans and prices">
            <h1 className="text-2xl font-bold">Plans and prices · প্ল্যান ও দাম</h1>
            <p className="mt-1 text-sm text-mute">
                What {siteName} Plus and Teacher Pro cost and add. Payments people sent are in{' '}
                <Link href="/admin/payments" className="font-medium text-pri hover:underline">
                    Payments
                </Link>
                .
            </p>
            {!open && (
                <p className="mt-4 rounded-xl bg-warn-soft p-4 text-sm">
                    <b>Nobody can pay yet.</b> The plan pages say “Payment opens soon”. Turn on a way to pay below and
                    write the number to open them.
                </p>
            )}

            <form
                className="mt-4 grid gap-4"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/admin/plans', { preserveScroll: true });
                }}
            >
                <Section
                    title="How people pay · পেমেন্টের মাধ্যম"
                    hint="People send the money themselves, then type the transaction ID. Write only the receiving number here, never a PIN, password or key."
                >
                    <div className="grid items-start gap-3 lg:grid-cols-3">
                        {ways.map(([key, label, box]) => (
                            <div
                                key={key}
                                role="group"
                                aria-label={label}
                                className="space-y-3 rounded-xl border border-line p-3"
                            >
                                <Tick label={label} checked={data.pay[key].on} onChange={(on) => way(key, { on })} />
                                {data.pay[key].on && (
                                    <>
                                        {key === 'other' && (
                                            <div className="grid grid-cols-2 gap-2">
                                                <label className="block text-sm">
                                                    Name
                                                    <input
                                                        className="field mt-1"
                                                        maxLength={30}
                                                        placeholder="Upay"
                                                        value={data.pay.other_en}
                                                        onChange={(e) => pay({ other_en: e.target.value })}
                                                    />
                                                </label>
                                                <label className="block text-sm">
                                                    নাম বাংলায়
                                                    <input
                                                        className="field mt-1"
                                                        maxLength={30}
                                                        placeholder="উপায়"
                                                        value={data.pay.other_bn}
                                                        onChange={(e) => pay({ other_bn: e.target.value })}
                                                    />
                                                </label>
                                            </div>
                                        )}
                                        <label className="block text-sm">
                                            {box}
                                            {key === 'bank' || key === 'other' ? (
                                                <textarea
                                                    className="field mt-1 h-24"
                                                    value={data.pay[key].number}
                                                    onChange={(e) => way(key, { number: e.target.value })}
                                                />
                                            ) : (
                                                <input
                                                    className="field mt-1"
                                                    inputMode="tel"
                                                    value={data.pay[key].number}
                                                    onChange={(e) => way(key, { number: e.target.value })}
                                                />
                                            )}
                                        </label>
                                        {errors[`pay.${key}`] && (
                                            <p className="text-sm text-bad">{errors[`pay.${key}`]}</p>
                                        )}
                                        {key !== 'bank' && key !== 'other' && (
                                            <label className="block text-sm">
                                                Kind of account
                                                <select
                                                    className="field mt-1"
                                                    value={data.pay[key].business ? 'business' : 'personal'}
                                                    onChange={(e) =>
                                                        way(key, { business: e.target.value === 'business' })
                                                    }
                                                >
                                                    <option value="personal">Personal: people use Send Money</option>
                                                    <option value="business">Business: people use Payment</option>
                                                </select>
                                            </label>
                                        )}
                                        <details className="space-y-3">
                                            <summary className="text-sm font-medium text-pri">
                                                Notes and message names
                                            </summary>
                                            <label className="block text-sm">
                                                Its messages come from
                                                <input
                                                    className="field mt-1"
                                                    value={data.pay[key].senders}
                                                    onChange={(e) => way(key, { senders: e.target.value })}
                                                />
                                                <span className="mt-1 block text-xs text-mute">
                                                    The sender name on your phone. Put a comma between two.
                                                </span>
                                            </label>
                                            <label className="block text-sm">
                                                Note under the number, English
                                                <textarea
                                                    className="field mt-1 h-16"
                                                    value={data.pay[key].note_en}
                                                    onChange={(e) => way(key, { note_en: e.target.value })}
                                                />
                                            </label>
                                            <label className="block text-sm">
                                                একই কথা বাংলায়
                                                <textarea
                                                    className="field mt-1 h-16"
                                                    value={data.pay[key].note_bn}
                                                    onChange={(e) => way(key, { note_bn: e.target.value })}
                                                />
                                            </label>
                                        </details>
                                    </>
                                )}
                            </div>
                        ))}
                    </div>
                </Section>

                <Section
                    title="Checking payments · পেমেন্ট যাচাই"
                    hint="The system compares each transaction ID, amount and number with the money that really arrived."
                >
                    <div className="grid items-start gap-4 sm:grid-cols-2">
                        <div className="text-sm">
                            <Tick
                                label="Approve by itself when everything matches"
                                checked={data.pay.auto}
                                onChange={(auto) => pay({ auto })}
                            />
                            <p className="mt-2 text-mute">
                                Connect a phone or paste a statement in{' '}
                                <Link href="/admin/payments/received" className="font-medium text-pri hover:underline">
                                    Money received
                                </Link>
                                . Anything that does not match waits for you.
                            </p>
                        </div>
                        <Amount
                            label="Plan on while we look, in hours"
                            hint="So nobody waits while you are away. Once for each person until a payment of theirs is approved. 0 turns it off."
                            value={data.pay.trial_hours}
                            error={errors['pay.trial_hours']}
                            onChange={(trial_hours) => pay({ trial_hours })}
                        />
                    </div>
                </Section>

                <Section
                    title={`${siteName} Plus, for students · শিক্ষার্থীদের প্লাস`}
                    hint="For Class 6 and up. Class 1–5 students never see it. A price of 0 does not offer that length."
                >
                    <div className="space-y-4">
                        <Tick
                            label="Show Plus to students"
                            checked={data.student.on}
                            onChange={(on) => student({ on })}
                        />
                        {prices('student')}
                        <div className="grid gap-3 sm:grid-cols-3">
                            <WhoGets
                                label="My exam plan"
                                hint="What to study each day until the exam, and the weakest topics."
                                paid="Plus"
                                value={data.student.exam_plan}
                                onChange={(exam_plan) => student({ exam_plan })}
                            />
                            <Amount
                                label="Live battles a day with Plus"
                                hint={`Free: ${free.battles}. Less than the free number changes nothing.`}
                                value={data.student.battles_per_day}
                                error={errors['student.battles_per_day']}
                                onChange={(battles_per_day) => student({ battles_per_day })}
                            />
                            <Amount
                                label="Study groups with Plus"
                                hint={`Free: ${free.groups}. Less than the free number changes nothing.`}
                                value={data.student.groups}
                                error={errors['student.groups']}
                                onChange={(groups) => student({ groups })}
                            />
                        </div>
                        <p className="text-sm text-mute">
                            Free and Plus limits of other features are on their own pages:{' '}
                            <Link href="/admin/chat-settings" className="font-medium text-pri hover:underline">
                                Chat settings
                            </Link>
                            ,{' '}
                            <Link href="/admin/study-groups" className="font-medium text-pri hover:underline">
                                Community
                            </Link>{' '}
                            for photos and files in groups, and{' '}
                            <Link href="/admin/ai-services" className="font-medium text-pri hover:underline">
                                AI services
                            </Link>
                            . The Plus page lists each one by itself when Plus gives more than free.
                        </p>
                    </div>
                </Section>

                <Section
                    title="Teacher Pro · শিক্ষকদের প্রো"
                    hint="For approved teachers. Admins and other staff who also teach have it without paying."
                >
                    <div className="space-y-4">
                        <Tick
                            label="Show Teacher Pro to teachers"
                            checked={data.teacher.on}
                            onChange={(on) => teacher({ on })}
                        />
                        {prices('teacher')}
                        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                            <WhoGets
                                label="Sets A, B, C and D"
                                hint="One paper with its questions in four orders."
                                paid="Teacher Pro"
                                value={data.teacher.paper_sets}
                                onChange={(paper_sets) => teacher({ paper_sets })}
                            />
                            <WhoGets
                                label="Papers without our line"
                                hint={`“Made with ${siteName}” is printed only while teachers can buy the plan.`}
                                paid="Teacher Pro"
                                value={data.teacher.clean_papers}
                                onChange={(clean_papers) => teacher({ clean_papers })}
                            />
                            <Amount
                                label="New papers in 30 days, free"
                                hint="0 means no limit."
                                value={data.teacher.papers_free}
                                error={errors['teacher.papers_free']}
                                onChange={(papers_free) => teacher({ papers_free })}
                            />
                            <Amount
                                label="New papers in 30 days, Pro"
                                hint="0 means no limit."
                                value={data.teacher.papers_pro}
                                error={errors['teacher.papers_pro']}
                                onChange={(papers_pro) => teacher({ papers_pro })}
                            />
                        </div>
                    </div>
                </Section>

                <Section
                    title="XP for helping others · অন্যকে সাহায্য করে XP"
                    hint="When a student picks the best answer to their post in a study group, its writer earns XP. One post pays once, and the same two students once a day. Every Saturday the best helpers of the week get Plus free."
                >
                    <div className="space-y-4">
                        <Tick
                            label="Give XP for best answers"
                            checked={data.helpers.on}
                            onChange={(on) => helpers({ on })}
                        />
                        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
                            <Amount
                                label="XP for each"
                                value={data.helpers.xp}
                                error={errors['helpers.xp']}
                                onChange={(xp) => helpers({ xp })}
                            />
                            <Amount
                                label="Paid answers a day"
                                value={data.helpers.per_day}
                                error={errors['helpers.per_day']}
                                onChange={(per_day) => helpers({ per_day })}
                            />
                            <Amount
                                label="Winners a week"
                                value={data.helpers.weekly_top}
                                error={errors['helpers.weekly_top']}
                                onChange={(weekly_top) => helpers({ weekly_top })}
                            />
                            <Amount
                                label="Best answers to win"
                                value={data.helpers.weekly_min}
                                error={errors['helpers.weekly_min']}
                                onChange={(weekly_min) => helpers({ weekly_min })}
                            />
                            <Amount
                                label="Free Plus days"
                                value={data.helpers.weekly_days}
                                error={errors['helpers.weekly_days']}
                                onChange={(weekly_days) => helpers({ weekly_days })}
                            />
                        </div>
                    </div>
                </Section>

                <Section title="Reminders and refunds · রিমাইন্ডার ও টাকা ফেরত" hint="The same for both plans.">
                    <div className="grid gap-3 sm:grid-cols-2">
                        <Amount
                            label="Remind this many days before the end"
                            hint="0 sends no reminder before the end."
                            value={data.remind_days}
                            error={errors.remind_days}
                            onChange={(value) => form.setData('remind_days', value)}
                        />
                        <Amount
                            label="Money back within this many days"
                            hint="The plan pages promise this. 0 promises nothing."
                            value={data.refund_days}
                            error={errors.refund_days}
                            onChange={(value) => form.setData('refund_days', value)}
                        />
                    </div>
                </Section>

                <div
                    data-bottom-bar
                    className="sticky bottom-[calc(var(--tabbar)+0.75rem)] flex flex-wrap items-center gap-3 rounded-2xl border border-line bg-card p-3 shadow-[0_8px_24px_rgb(0_0_0/.14)]"
                >
                    <button className="btn-pri" disabled={form.processing || !form.isDirty}>
                        Save plans
                    </button>
                    <span className="text-sm text-mute" role="status">
                        {Object.keys(form.errors).length > 0
                            ? 'Something needs fixing above.'
                            : form.isDirty
                              ? 'You have changes that are not saved.'
                              : 'Everything is saved.'}
                    </span>
                </div>
            </form>
        </AdminLayout>
    );
}
