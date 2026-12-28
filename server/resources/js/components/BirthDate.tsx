import { useForm } from '@inertiajs/react';
import Icon from '@/components/Icon';
import { t } from '@/lib/lang';

/** Asks for the birth date, for an AI service that is only for people who are 18 or older. */
export default function BirthDate({ className = 'mt-6' }: { className?: string }) {
    const form = useForm({ born_on: '' });
    return (
        <form
            className={`card p-5 sm:p-6 ${className}`}
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/profile/birth-date', { preserveScroll: true });
            }}
        >
            <h2 className="flex items-center gap-2 text-lg font-semibold">
                <Icon name="calendar" className="size-5 shrink-0 text-warn" />
                {t('When were you born?')}
            </h2>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'The free AI here is only for people who are 18 or older. Only Prostuti sees this date, and you give it once.',
                )}
            </p>
            <label className="mt-4 block">
                <span className="label">{t('Birth date')}</span>
                <input
                    type="date"
                    className="field max-w-60"
                    required
                    value={form.data.born_on}
                    onChange={(e) => form.setData('born_on', e.target.value)}
                />
            </label>
            {form.errors.born_on && <p className="mt-1 text-sm text-bad">{form.errors.born_on}</p>}
            <button className="btn-pri mt-4" disabled={form.processing}>
                {t('Save')}
            </button>
        </form>
    );
}
