import { siteName } from '@/lib/brand';
import { router, useForm } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';

interface Line {
    kind: 'ai' | 'sms' | 'server';
    key: string;
    taka: number[];
    count: number[];
    sum: number;
}

interface Costs {
    days: string[];
    lines: Line[] | null;
    total: number[];
    week: number;
    weekly_active: number;
    per_student: number | null;
}

interface Prices {
    ai_taka_per_million: number;
    sms_taka: number;
    server_taka_per_month: number;
}

interface Sponsor {
    id: ID;
    name: string;
    link: string;
    logo: string;
    tracks: string[];
    active: boolean;
}

interface TrackOption {
    slug: string;
    name: string;
    young: boolean;
}

const features: Record<string, string> = {
    write: 'AI question writing',
    examine: 'AI answer checking',
    'pool-write': 'Question pools: writing',
    'pool-examine': 'Question pools: checking',
    'lesson-write': 'Chapter lessons: writing',
    tutor: 'AI tutor',
    'cq-marking': 'Creative answer marking',
    snap: 'Snap a question',
    'ielts-writing': 'IELTS Writing scores',
};

function lineName(l: Line, services: Record<string, string>) {
    if (l.kind === 'sms') return 'SMS';
    if (l.kind === 'server') return 'Server';
    if (services[l.key]) return `${services[l.key]} (everything)`;
    return features[l.key] ?? `AI: ${l.key}`;
}

const taka = (v: number) => '৳' + (v >= 100 ? v.toFixed(0) : v.toFixed(2));
const day = (d: string) => new Date(d).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', timeZone: 'UTC' });

function TrackPicker({
    tracks,
    value,
    onChange,
}: {
    tracks: TrackOption[];
    value: string[];
    onChange: (v: string[]) => void;
}) {
    return (
        <div className="mt-1 flex max-h-40 flex-wrap gap-x-4 gap-y-1 overflow-y-auto rounded-lg border border-line p-2">
            {tracks.map((t) => (
                <label key={t.slug} className={`flex items-center gap-1 text-xs ${t.young ? 'text-mute' : ''}`}>
                    <input
                        type="checkbox"
                        disabled={t.young}
                        checked={value.includes(t.slug)}
                        onChange={(e) =>
                            onChange(e.target.checked ? [...value, t.slug] : value.filter((x) => x !== t.slug))
                        }
                    />
                    {t.name}
                    {t.young && ' (never)'}
                </label>
            ))}
        </div>
    );
}

/** The logo to upload, with a preview on white, the way most logos are drawn. */
function LogoField({
    file,
    error,
    onPick,
}: {
    file: File | null;
    error?: string;
    onPick: (file: File | null) => void;
}) {
    const [preview, setPreview] = useState('');
    useEffect(() => {
        if (!file) return setPreview('');
        const url = URL.createObjectURL(file);
        setPreview(url);
        return () => URL.revokeObjectURL(url);
    }, [file]);

    return (
        <div>
            <label className="label" htmlFor="sponsor-logo">
                Logo
            </label>
            <div className="flex flex-wrap items-center gap-3">
                <input
                    id="sponsor-logo"
                    type="file"
                    accept="image/png,image/jpeg,image/webp"
                    aria-describedby="sponsor-logo-hint"
                    className="field min-w-0 flex-1 basis-64 cursor-pointer file:mr-3 file:cursor-pointer file:rounded-md file:border-0 file:bg-pri-soft file:px-3 file:py-1.5 file:font-medium file:text-pri"
                    onChange={(e) => onPick(e.target.files?.[0] ?? null)}
                />
                {preview && (
                    <img
                        src={preview}
                        alt="The logo you picked"
                        className="h-12 max-w-40 rounded-lg border border-line bg-white object-contain p-1"
                    />
                )}
            </div>
            <p id="sponsor-logo-hint" className="mt-1 text-xs text-mute">
                PNG, JPEG or WebP, up to 300 KB
            </p>
            {error && <p className="mt-1 text-sm text-bad">{error}</p>}
        </div>
    );
}

function SponsorRow({ sponsor, tracks, canEdit }: { sponsor: Sponsor; tracks: TrackOption[]; canEdit: boolean }) {
    const [open, setOpen] = useState(false);
    const form = useForm({
        name: sponsor.name,
        link: sponsor.link,
        tracks: sponsor.tracks ?? [],
        active: sponsor.active,
    });

    return (
        <li className="p-3">
            <div className="flex flex-wrap items-center gap-3">
                {sponsor.logo && <img src={sponsor.logo} alt="" className="h-8 w-auto" />}
                <span className="min-w-0 flex-1">
                    <b>{sponsor.name}</b>{' '}
                    <span className={`text-xs ${sponsor.active ? 'text-ok' : 'text-mute'}`}>
                        {sponsor.active ? 'Shown' : 'Hidden'}
                    </span>
                    <span className="block text-xs text-mute">
                        {(sponsor.tracks ?? []).length === 1 ? '1 group' : `${(sponsor.tracks ?? []).length} groups`} ·{' '}
                        {sponsor.link}
                    </span>
                </span>
                {canEdit && (
                    <>
                        <button className="btn-soft px-3 py-1.5" onClick={() => setOpen(!open)}>
                            Edit
                        </button>
                        <button
                            className="text-xs text-mute hover:text-bad"
                            onClick={() =>
                                confirm(`Remove ${sponsor.name}?`) &&
                                router.delete(`/admin/sponsors/${sponsor.id}`, { preserveScroll: true })
                            }
                        >
                            Remove
                        </button>
                    </>
                )}
            </div>
            {open && (
                <form
                    className="mt-3 grid gap-2 text-sm"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.put(`/admin/sponsors/${sponsor.id}`, {
                            preserveScroll: true,
                            onSuccess: () => setOpen(false),
                        });
                    }}
                >
                    <input
                        className="field"
                        aria-label="Name"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                    />
                    <input
                        className="field"
                        aria-label="Link"
                        value={form.data.link}
                        onChange={(e) => form.setData('link', e.target.value)}
                    />
                    <TrackPicker tracks={tracks} value={form.data.tracks} onChange={(v) => form.setData('tracks', v)} />
                    <label className="flex items-center gap-2">
                        <input
                            type="checkbox"
                            checked={form.data.active}
                            onChange={(e) => form.setData('active', e.target.checked)}
                        />
                        Show the credit
                    </label>
                    {Object.values(form.errors).length > 0 && (
                        <p className="text-bad">{Object.values(form.errors).join(' ')}</p>
                    )}
                    <button className="btn-pri justify-self-start" disabled={form.processing}>
                        Save sponsor
                    </button>
                </form>
            )}
        </li>
    );
}

export default function CostsPage({
    costs,
    prices,
    sponsors,
    tracks,
    canEdit,
    aiNames,
}: {
    costs: Costs;
    prices: Prices;
    sponsors: Sponsor[];
    tracks: TrackOption[];
    canEdit: boolean;
    /** The AI services' names by key. */
    aiNames: Record<string, string>;
}) {
    const priceForm = useForm(prices);
    const add = useForm<{ name: string; link: string; tracks: string[]; active: boolean; logo: File | null }>({
        name: '',
        link: '',
        tracks: [],
        active: true,
        logo: null,
    });
    // A new key empties the file field, which form.reset cannot do.
    const [added, setAdded] = useState(0);
    const lines = costs.lines ?? [];
    const order = costs.days.map((_, i) => costs.days.length - 1 - i);

    return (
        <AdminLayout title="Costs and sponsors">
            <h1 className="text-2xl font-bold">Costs and sponsors · খরচ ও স্পনসর</h1>
            <p className="mt-1 text-sm text-mute">
                What {siteName} cost each Bangladesh day: AI tokens by feature, SMS parts sent and the monthly server
                bill spread over the month, at the prices below.
            </p>

            <div className="mt-6 grid gap-3 sm:grid-cols-3">
                <div className="card p-4">
                    <p className="text-sm text-mute">Last 7 days · গত ৭ দিন</p>
                    <p className="text-2xl font-bold tabular-nums">{taka(costs.week)}</p>
                </div>
                <div className="card p-4">
                    <p className="text-sm text-mute">Weekly active students · সাপ্তাহিক সক্রিয়</p>
                    <p className="text-2xl font-bold tabular-nums">{costs.weekly_active}</p>
                </div>
                <div className="card p-4">
                    <p className="text-sm text-mute">Cost per weekly active student · শিক্ষার্থীপ্রতি খরচ</p>
                    <p className="text-2xl font-bold tabular-nums">
                        {costs.per_student === null ? '—' : taka(costs.per_student)}
                    </p>
                </div>
            </div>

            <div className="card mt-6 overflow-x-auto">
                <table className="w-full text-sm">
                    <thead>
                        <tr className="border-b border-line text-left">
                            <th className="p-3 font-medium">Day</th>
                            {lines.map((l) => (
                                <th key={l.kind + l.key} className="p-3 text-right font-medium whitespace-nowrap">
                                    {lineName(l, aiNames)}
                                </th>
                            ))}
                            <th className="p-3 text-right font-medium">Total</th>
                        </tr>
                    </thead>
                    <tbody>
                        {order.map((i) => (
                            <tr key={costs.days[i]} className="border-b border-line last:border-0">
                                <td className="p-3 whitespace-nowrap">{day(costs.days[i])}</td>
                                {lines.map((l) => (
                                    <td key={l.kind + l.key} className="p-3 text-right whitespace-nowrap tabular-nums">
                                        {taka(l.taka[i])}
                                        {l.kind !== 'server' && l.count[i] > 0 && (
                                            <span className="block text-xs text-mute">
                                                {l.count[i].toLocaleString()} {l.kind === 'sms' ? 'parts' : 'tokens'}
                                            </span>
                                        )}
                                    </td>
                                ))}
                                <td className="p-3 text-right font-semibold whitespace-nowrap tabular-nums">
                                    {taka(costs.total[i])}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
                {lines.length === 0 && <p className="p-5 text-sm text-mute">No costs in these days yet.</p>}
            </div>

            {canEdit && (
                <form
                    className="card mt-6 grid gap-3 p-4 text-sm sm:grid-cols-4"
                    onSubmit={(e) => {
                        e.preventDefault();
                        priceForm.put('/admin/costs', { preserveScroll: true });
                    }}
                >
                    <label className="block">
                        <span className="font-medium">1 million AI tokens (৳)</span>
                        <input
                            type="number"
                            step="0.01"
                            min={0}
                            className="field mt-1"
                            value={priceForm.data.ai_taka_per_million}
                            onChange={(e) => priceForm.setData('ai_taka_per_million', Number(e.target.value))}
                        />
                    </label>
                    <label className="block">
                        <span className="font-medium">One SMS part (৳)</span>
                        <input
                            type="number"
                            step="0.01"
                            min={0}
                            className="field mt-1"
                            value={priceForm.data.sms_taka}
                            onChange={(e) => priceForm.setData('sms_taka', Number(e.target.value))}
                        />
                    </label>
                    <label className="block">
                        <span className="font-medium">Server bill a month (৳)</span>
                        <input
                            type="number"
                            step="1"
                            min={0}
                            className="field mt-1"
                            value={priceForm.data.server_taka_per_month}
                            onChange={(e) => priceForm.setData('server_taka_per_month', Number(e.target.value))}
                        />
                    </label>
                    <div className="self-end">
                        <button className="btn-pri" disabled={priceForm.processing}>
                            Save prices
                        </button>
                    </div>
                    {Object.values(priceForm.errors).length > 0 && (
                        <p className="text-bad sm:col-span-4">{Object.values(priceForm.errors).join(' ')}</p>
                    )}
                </form>
            )}

            <h2 className="mt-8 text-lg font-semibold">Sponsors · স্পনসর</h2>
            <p className="text-sm text-mute">
                A sponsor is credited with its logo and link at the foot of the public page of each group it supports.
                It never shows inside practice, tests or the app, and never on Class 1–5 pages.
            </p>
            <ul className="card mt-3 divide-y divide-line text-sm">
                {sponsors.map((s) => (
                    <SponsorRow key={s.id} sponsor={s} tracks={tracks} canEdit={canEdit} />
                ))}
                {sponsors.length === 0 && <li className="p-4 text-mute">No sponsors yet.</li>}
            </ul>
            {canEdit && (
                <form
                    className="card mt-3 grid gap-3 p-4 text-sm"
                    onSubmit={(e) => {
                        e.preventDefault();
                        add.post('/admin/sponsors', {
                            preserveScroll: true,
                            forceFormData: true,
                            onSuccess: () => {
                                add.reset();
                                setAdded((n) => n + 1);
                            },
                        });
                    }}
                >
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label className="block">
                            <span className="font-medium">Sponsor name</span>
                            <input
                                className="field mt-1"
                                value={add.data.name}
                                onChange={(e) => add.setData('name', e.target.value)}
                            />
                        </label>
                        <label className="block">
                            <span className="font-medium">Link</span>
                            <input
                                className="field mt-1"
                                placeholder="https://"
                                value={add.data.link}
                                onChange={(e) => add.setData('link', e.target.value)}
                            />
                        </label>
                    </div>
                    <LogoField
                        key={added}
                        file={add.data.logo}
                        error={add.errors.logo}
                        onPick={(f) => add.setData('logo', f)}
                    />
                    <div>
                        <span className="font-medium">Groups it supports</span>
                        <TrackPicker
                            tracks={tracks}
                            value={add.data.tracks}
                            onChange={(v) => add.setData('tracks', v)}
                        />
                    </div>
                    {Object.values(add.errors).length > 0 && (
                        <p className="text-bad">{Object.values(add.errors).join(' ')}</p>
                    )}
                    <button className="btn-pri justify-self-start" disabled={add.processing}>
                        Add sponsor
                    </button>
                </form>
            )}
        </AdminLayout>
    );
}
