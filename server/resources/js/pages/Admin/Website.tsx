import { Link, useForm } from '@inertiajs/react';
import { type ReactNode, useEffect, useState } from 'react';
import Logo from '@/components/Logo';
import { Field } from '@/components/ProfileParts';
import AdminLayout from '@/layouts/AdminLayout';
import type { Brand } from '@/types';

type Picture = 'logo' | 'logo_dark' | 'icon';

/** The address of a file that was picked but not saved yet. */
function usePreview(file: File | null): string {
    const [url, setUrl] = useState('');
    useEffect(() => {
        if (!file) return setUrl('');
        const next = URL.createObjectURL(file);
        setUrl(next);
        return () => URL.revokeObjectURL(next);
    }, [file]);

    return url;
}

function PictureField({
    name,
    label,
    hint,
    shown,
    dark = false,
    canRemove,
    error,
    onPick,
    onRemove,
}: {
    name: string;
    label: ReactNode;
    hint: string;
    shown: string;
    dark?: boolean;
    canRemove: boolean;
    error?: string;
    onPick: (file: File | null) => void;
    onRemove: () => void;
}) {
    // A new key empties the file box, so the same file can be picked again after it was removed.
    const [round, setRound] = useState(0);

    return (
        <div>
            <label className="label" htmlFor={name}>
                {label}
            </label>
            <div className="flex flex-wrap items-center gap-3">
                {shown && (
                    <img
                        src={shown}
                        alt=""
                        className={`h-14 max-w-48 rounded-lg border border-line object-contain p-1.5 ${dark ? 'bg-[#0b5d45]' : 'bg-white'}`}
                    />
                )}
                <input
                    key={round}
                    id={name}
                    type="file"
                    accept="image/png,image/jpeg,image/webp"
                    aria-describedby={`${name}-hint`}
                    aria-invalid={!!error}
                    className="field min-w-0 flex-1 basis-60 cursor-pointer file:mr-3 file:cursor-pointer file:rounded-md file:border-0 file:bg-pri-soft file:px-3 file:py-1.5 file:font-medium file:text-pri"
                    onChange={(e) => onPick(e.target.files?.[0] ?? null)}
                />
                {canRemove && (
                    <button
                        type="button"
                        className="btn-soft"
                        onClick={() => {
                            setRound(round + 1);
                            onRemove();
                        }}
                    >
                        Remove
                    </button>
                )}
            </div>
            <p id={`${name}-hint`} className="mt-1 text-xs text-mute">
                {hint}
            </p>
            {error && <p className="mt-1 text-sm text-bad">{error}</p>}
        </div>
    );
}

export default function Website({ website }: { website: Brand }) {
    const form = useForm({
        name_en: website.name_en,
        name_bn: website.name_bn,
        tagline_en: website.tagline_en,
        tagline_bn: website.tagline_bn,
        show_name: website.show_name,
        address: website.address,
        facebook: website.facebook,
        youtube: website.youtube,
        logo_file: null as File | null,
        logo_dark_file: null as File | null,
        icon_file: null as File | null,
        remove: [] as Picture[],
    });
    const { data, setData, errors } = form;
    const saved: Record<Picture, string> = {
        logo: website.logo_url,
        logo_dark: website.logo_dark_url,
        icon: website.icon_url,
    };
    const picked: Record<Picture, string> = {
        logo: usePreview(data.logo_file),
        logo_dark: usePreview(data.logo_dark_file),
        icon: usePreview(data.icon_file),
    };
    const shown = (name: Picture) => picked[name] || (data.remove.includes(name) ? '' : saved[name]);

    const draft: Brand = {
        ...website,
        name_en: data.name_en,
        name_bn: data.name_bn,
        show_name: data.show_name,
        logo_url: shown('logo'),
        logo_dark_url: shown('logo_dark'),
    };

    const picture = (name: Picture) => ({
        name,
        shown: shown(name),
        canRemove: !!shown(name),
        error: errors[`${name}_file`],
        onPick: (file: File | null) => {
            setData((d) => ({ ...d, [`${name}_file`]: file, remove: d.remove.filter((r) => r !== name) }));
        },
        onRemove: () => {
            setData((d) => ({ ...d, [`${name}_file`]: null, remove: [...d.remove.filter((r) => r !== name), name] }));
        },
    });
    const text = (
        name: 'name_en' | 'name_bn' | 'tagline_en' | 'tagline_bn' | 'address' | 'facebook' | 'youtube',
        label: string,
        more: { max: number; placeholder?: string; type?: string },
    ) => (
        <Field id={name} label={label} error={errors[name]}>
            <input
                id={name}
                className="field"
                type={more.type}
                maxLength={more.max}
                placeholder={more.placeholder}
                lang={name.endsWith('_bn') ? 'bn' : undefined}
                value={data[name]}
                onChange={(e) => setData(name, e.target.value)}
            />
        </Field>
    );

    return (
        <AdminLayout title="Name and logo">
            <h1 className="text-2xl font-bold">
                Name and logo <span className="font-normal text-mute">নাম ও লোগো</span>
            </h1>
            <p className="mt-1 max-w-2xl text-sm text-mute">
                What you save here shows on every page of the website, in emails and messages. The name also shows
                inside the Android app.
            </p>
            <form
                className="mt-5 max-w-3xl space-y-5"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/admin/website', {
                        forceFormData: true,
                        preserveScroll: true,
                        onSuccess: () => {
                            const now = {
                                ...form.data,
                                logo_file: null,
                                logo_dark_file: null,
                                icon_file: null,
                                remove: [],
                            };
                            form.setDefaults(now);
                            form.setData(now);
                        },
                    });
                }}
            >
                <section className="card p-5 sm:p-6">
                    <h2 className="text-xl font-bold">
                        Name <span className="font-normal text-mute">নাম</span>
                    </h2>
                    <div className="mt-4 grid gap-x-4 gap-y-5 sm:grid-cols-2">
                        {text('name_en', 'Name in English', { max: 40 })}
                        {text('name_bn', 'Name in Bangla', { max: 40 })}
                        {text('tagline_en', 'Short line in English', { max: 160 })}
                        {text('tagline_bn', 'Short line in Bangla', { max: 160 })}
                    </div>
                    <p className="mt-2 text-xs text-mute">
                        The short line stands under the logo at the foot of the page.
                    </p>
                </section>

                <section className="card p-5 sm:p-6">
                    <h2 className="text-xl font-bold">
                        Logo and icon <span className="font-normal text-mute">লোগো ও আইকন</span>
                    </h2>
                    <div className="mt-4 space-y-6">
                        <PictureField
                            {...picture('logo')}
                            label="Logo"
                            hint="PNG, JPEG or WebP, up to 5 MB. A PNG with a transparent background looks best. Empty edges are cut off for you."
                        />
                        <PictureField
                            {...picture('logo_dark')}
                            dark
                            label="Logo for dark backgrounds (optional)"
                            hint="A light-colored version for the green bar and dark mode. Without it, your logo stands on a small white box there."
                        />
                        <label className="flex items-center gap-3 text-sm">
                            <input
                                type="checkbox"
                                className="size-5"
                                checked={data.show_name}
                                onChange={(e) => setData('show_name', e.target.checked)}
                            />
                            <span>
                                Write the name beside the logo
                                <span className="block text-xs text-mute">
                                    Turn this off if your logo already has the name in it.
                                </span>
                            </span>
                        </label>
                        <div className="grid gap-3 sm:grid-cols-2" aria-label="Preview" role="group">
                            <div className="overflow-hidden rounded-xl border border-line bg-card p-4">
                                <p className="mb-2 text-xs text-mute">Inside the site</p>
                                <Logo brand={draft} />
                            </div>
                            <div className="overflow-hidden rounded-xl bg-band p-4 text-band-ink">
                                <p className="mb-2 text-xs text-band-mute">On the green bar</p>
                                <Logo brand={draft} onBand />
                            </div>
                        </div>
                        <PictureField
                            {...picture('icon')}
                            label="Favicon (icon in the browser tab and on phones)"
                            hint="A square picture, at least 192 by 192 pixels; 512 by 512 is best. Use only the symbol, because words are too small to read."
                        />
                    </div>
                </section>

                <section className="card p-5 sm:p-6">
                    <h2 className="text-xl font-bold">
                        Address and pages <span className="font-normal text-mute">ঠিকানা ও পেজ</span>
                    </h2>
                    <p className="mt-0.5 text-sm text-mute">
                        These show at the foot of the public pages. Leave one empty to hide it. The support email and
                        phone are in{' '}
                        <Link href="/admin/settings?section=site" className="text-pri underline">
                            Notice and contacts
                        </Link>
                        .
                    </p>
                    <div className="mt-4 grid gap-x-4 gap-y-5 sm:grid-cols-2">
                        <div className="sm:col-span-2">{text('address', 'Address', { max: 200 })}</div>
                        {text('facebook', 'Facebook page', {
                            max: 300,
                            type: 'url',
                            placeholder: 'https://www.facebook.com/…',
                        })}
                        {text('youtube', 'YouTube channel', {
                            max: 300,
                            type: 'url',
                            placeholder: 'https://www.youtube.com/@…',
                        })}
                    </div>
                </section>

                <p className="text-sm text-mute">
                    The Android app’s own icon and name on a phone’s home screen are built into the app, so they change
                    only with a new version on Google Play.
                </p>
                <button className="btn-pri" disabled={form.processing || !form.isDirty}>
                    {form.processing ? 'Saving…' : 'Save'}
                </button>
            </form>
        </AdminLayout>
    );
}
