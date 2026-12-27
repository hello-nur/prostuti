import { Link, useForm, usePage } from '@inertiajs/react';
import Pager from '@/components/Pager';
import { AIKeyNeeded, OwnKeyLink } from '@/components/AIHelp';
import { useVersion } from '@/components/VersionSwitch';
import AppLayout from '@/layouts/AppLayout';
import { dateLocale, t } from '@/lib/lang';
import type { SharedProps, Paginated } from '@/types';

interface Snap {
    id: number;
    status: string;
    read: string | null;
    created_at: string;
}

export default function SnapIndex({
    recent,
    used,
    limit,
    closed,
}: {
    recent: Paginated<Snap>;
    used: number;
    limit: number;
    closed: string;
}) {
    const { aiState } = usePage<SharedProps>().props;
    const version = useVersion();
    const form = useForm({
        photo: null as File | null,
        language: version as string,
    });

    return (
        <AppLayout title={t('Snap a question')}>
            <h1 className="text-2xl font-bold">{t('Snap a question')}</h1>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'Photograph a question from any book. You get a step-by-step explanation and three similar questions to practise. {0}',
                    limit > 0 && t('{0} of {1} left today.', Math.max(limit - used, 0), limit),
                )}
            </p>

            {aiState === 'needs_key' ? (
                <AIKeyNeeded />
            ) : closed ? (
                <p className="card mt-4 p-4 text-sm">
                    {closed} <OwnKeyLink />
                </p>
            ) : (
                <form
                    className="card mt-4 grid gap-3 p-4 text-sm"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/snap', { forceFormData: true });
                    }}
                >
                    <input
                        type="file"
                        accept="image/jpeg,image/png,image/webp"
                        capture="environment"
                        onChange={(e) => form.setData('photo', e.target.files?.[0] ?? null)}
                    />
                    {form.errors.photo && <span className="text-xs text-bad">{form.errors.photo}</span>}
                    <label className="flex items-center gap-2">
                        {t('Explain in')}
                        <select
                            className="field w-auto"
                            value={form.data.language}
                            onChange={(e) => form.setData('language', e.target.value)}
                        >
                            <option value="bn">বাংলা</option>
                            <option value="en">{t('English')}</option>
                        </select>
                    </label>
                    <div>
                        <button className="btn-pri" disabled={form.processing || !form.data.photo}>
                            {form.processing ? t('Sending…') : t('Explain it')}
                        </button>
                    </div>
                </form>
            )}

            {recent.total > 0 && (
                <section data-list>
                    <h2 className="mt-6 text-lg font-semibold">{t('Earlier')}</h2>
                    <ul className="card mt-2 divide-y divide-line text-sm">
                        {recent.data.map((s) => (
                            <li key={s.id}>
                                <Link href={`/snap/${s.id}`} className="flex gap-3 p-3 hover:bg-pri-soft/40">
                                    <span className="min-w-0 flex-1 truncate">
                                        {s.read || (s.status === 'pending' ? t('Working on it…') : t('Could not read'))}
                                    </span>
                                    <span className="text-xs text-mute">
                                        {new Date(s.created_at).toLocaleDateString(dateLocale)}
                                    </span>
                                </Link>
                            </li>
                        ))}
                    </ul>
                    <Pager page={recent} />
                </section>
            )}
        </AppLayout>
    );
}
