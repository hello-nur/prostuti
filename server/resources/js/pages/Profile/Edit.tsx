import { Link, useForm, usePage } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import type { Level, SharedProps } from '@/types';

export default function Edit({
    levels,
    openTracks,
    districts,
    profile,
    hasPassword,
}: {
    levels: Level[];
    openTracks: string[];
    districts: string[];
    hasPassword: boolean;
    profile: {
        institution: string | null;
        district: string | null;
        class_no: number | null;
        target_exam: string | null;
        guardian_phone: string | null;
    };
}) {
    const user = usePage<SharedProps>().props.auth.user!;
    const form = useForm({
        name: user.name,
        track: user.track,
        class_no: profile.class_no ? String(profile.class_no) : '',
        target_exam: profile.target_exam ?? '',
        institution: profile.institution ?? '',
        district: profile.district ?? '',
        guardian_phone: profile.guardian_phone ?? '',
    });
    form.transform((data) => ({
        ...data,
        class_no: data.class_no ? Number(data.class_no) : null,
        target_exam: data.target_exam || null,
        institution: data.institution || null,
        district: data.district || null,
        guardian_phone: data.guardian_phone || null,
    }));
    const level = levels.find((l) => l.tracks?.some((t) => t.slug === form.data.track));

    return (
        <AppLayout title="Your profile">
            <form
                className="card mx-auto max-w-2xl space-y-6 p-6"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/profile');
                }}
            >
                <div>
                    <h1 className="text-xl font-semibold">{user.track ? 'Your profile' : 'Welcome to Prostuti!'}</h1>
                    <p className="mt-1 text-sm text-mute">
                        Choose what you are preparing for. You can change it any time.
                    </p>
                </div>

                <div>
                    <label className="label" htmlFor="name">
                        Your name
                    </label>
                    <input
                        id="name"
                        className="field"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                    />
                    {form.errors.name && <p className="mt-1 text-sm text-bad">{form.errors.name}</p>}
                </div>

                <fieldset className="space-y-4">
                    <legend className="label">I am preparing for</legend>
                    {levels.map((l) => (
                        <div key={l.slug}>
                            <p className="mb-2 text-sm font-semibold text-mute">
                                {l.name_en} · {l.name_bn}
                            </p>
                            <div className="grid gap-2 sm:grid-cols-2">
                                {l.tracks?.map((t) => {
                                    const open = openTracks.includes(t.slug);
                                    return (
                                        <label
                                            key={t.slug}
                                            className={`flex items-center gap-3 rounded-xl border p-3 text-sm ${
                                                form.data.track === t.slug
                                                    ? 'border-pri bg-pri-soft'
                                                    : 'border-line bg-card'
                                            } ${open ? 'cursor-pointer' : 'cursor-not-allowed opacity-60'}`}
                                        >
                                            <input
                                                type="radio"
                                                name="track"
                                                value={t.slug}
                                                disabled={!open}
                                                checked={form.data.track === t.slug}
                                                onChange={() => form.setData('track', t.slug)}
                                                className="accent-[var(--color-pri)]"
                                            />
                                            <span className="min-w-0 flex-1">
                                                {t.name_en}
                                                <span className="block text-xs text-mute">{t.name_bn}</span>
                                            </span>
                                            {!open && <span className="chip bg-warn-soft text-warn">Coming soon</span>}
                                        </label>
                                    );
                                })}
                            </div>
                        </div>
                    ))}
                    {form.errors.track && <p className="text-sm text-bad">{form.errors.track}</p>}
                </fieldset>

                <div className="grid gap-4 sm:grid-cols-2">
                    <div>
                        <label className="label" htmlFor="class_no">
                            Class <span className="font-normal text-mute">(optional)</span>
                        </label>
                        <select
                            id="class_no"
                            className="field"
                            value={form.data.class_no}
                            onChange={(e) => form.setData('class_no', e.target.value)}
                        >
                            <option value="">Choose…</option>
                            {Array.from({ length: 12 }, (_, i) => i + 1).map((n) => (
                                <option key={n} value={n}>
                                    Class {n}
                                </option>
                            ))}
                        </select>
                        {form.errors.class_no && <p className="mt-1 text-sm text-bad">{form.errors.class_no}</p>}
                    </div>
                    <div>
                        <label className="label" htmlFor="target_exam">
                            Target exam <span className="font-normal text-mute">(optional)</span>
                        </label>
                        <input
                            id="target_exam"
                            className="field"
                            placeholder="SSC 2027, DU admission, 46th BCS…"
                            value={form.data.target_exam}
                            onChange={(e) => form.setData('target_exam', e.target.value)}
                        />
                        {form.errors.target_exam && <p className="mt-1 text-sm text-bad">{form.errors.target_exam}</p>}
                    </div>
                    <div>
                        <label className="label" htmlFor="institution">
                            School or college <span className="font-normal text-mute">(optional)</span>
                        </label>
                        <input
                            id="institution"
                            className="field"
                            value={form.data.institution}
                            onChange={(e) => form.setData('institution', e.target.value)}
                        />
                    </div>
                    <div>
                        <label className="label" htmlFor="district">
                            District <span className="font-normal text-mute">(optional)</span>
                        </label>
                        <select
                            id="district"
                            className="field"
                            value={form.data.district}
                            onChange={(e) => form.setData('district', e.target.value)}
                        >
                            <option value="">Choose…</option>
                            {districts.map((d) => (
                                <option key={d}>{d}</option>
                            ))}
                        </select>
                    </div>
                    <div>
                        <label className="label" htmlFor="guardian_phone">
                            Guardian's mobile <span className="font-normal text-mute">(optional)</span>
                        </label>
                        <input
                            id="guardian_phone"
                            type="tel"
                            inputMode="tel"
                            className="field"
                            placeholder="01XXXXXXXXX"
                            value={form.data.guardian_phone}
                            onChange={(e) => form.setData('guardian_phone', e.target.value)}
                        />
                        {form.errors.guardian_phone && (
                            <p className="mt-1 text-sm text-bad">{form.errors.guardian_phone}</p>
                        )}
                    </div>
                </div>

                {user.is_staff && (
                    <p className="rounded-lg bg-bg p-3 text-sm">
                        Staff account · You only need a group here to try the student pages. Two-factor sign-in is{' '}
                        {user.has_two_factor ? 'on' : 'off'}.{' '}
                        <Link href="/two-factor" className="text-pri hover:underline">
                            {user.has_two_factor ? 'Manage' : 'Set it up'}
                        </Link>{' '}
                        ·{' '}
                        <Link href="/password" className="text-pri hover:underline">
                            {hasPassword ? 'Change password' : 'Add a password'}
                        </Link>
                    </p>
                )}

                <div className="flex items-center justify-between gap-4">
                    <p className="text-sm text-mute">{level ? `${level.name_en} selected` : 'Pick one option above'}</p>
                    <button className="btn-pri" disabled={form.processing}>
                        Save and continue
                    </button>
                </div>
            </form>
        </AppLayout>
    );
}
