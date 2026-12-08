import { useForm, usePage } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import type { Level, SharedProps } from '@/types';

export default function Edit({
    levels,
    districts,
    profile,
}: {
    levels: Level[];
    districts: string[];
    profile: { institution: string | null; district: string | null };
}) {
    const user = usePage<SharedProps>().props.auth.user!;
    const form = useForm({
        name: user.name,
        track: user.track ?? '',
        institution: profile.institution ?? '',
        district: profile.district ?? '',
    });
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
                                {l.tracks?.map((t) => (
                                    <label
                                        key={t.slug}
                                        className={`flex cursor-pointer items-center gap-3 rounded-xl border p-3 text-sm ${
                                            form.data.track === t.slug
                                                ? 'border-pri bg-pri-soft'
                                                : 'border-line bg-card'
                                        }`}
                                    >
                                        <input
                                            type="radio"
                                            name="track"
                                            value={t.slug}
                                            checked={form.data.track === t.slug}
                                            onChange={() => form.setData('track', t.slug)}
                                            className="accent-[var(--color-pri)]"
                                        />
                                        <span>
                                            {t.name_en}
                                            <span className="block text-xs text-mute">{t.name_bn}</span>
                                        </span>
                                    </label>
                                ))}
                            </div>
                        </div>
                    ))}
                    {form.errors.track && <p className="text-sm text-bad">{form.errors.track}</p>}
                </fieldset>

                <div className="grid gap-4 sm:grid-cols-2">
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
                </div>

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
