import { useForm } from '@inertiajs/react';
import { t } from '@/lib/lang';

/** Names a new class and opens it. */
export default function OpenClassForm() {
    const form = useForm({ name: '' });

    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.post('/teacher/classes');
            }}
        >
            <label className="label" htmlFor="class-name">
                {t('Name of the class')}
            </label>
            <div className="flex flex-wrap gap-2">
                <input
                    id="class-name"
                    className="field min-w-52 flex-1"
                    placeholder={t('Such as Class 9, Science B')}
                    maxLength={80}
                    value={form.data.name}
                    onChange={(e) => form.setData('name', e.target.value)}
                />
                <button className="btn-pri" disabled={form.processing || !form.data.name.trim()}>
                    {t('Open class')}
                </button>
            </div>
            {form.errors.name && <p className="mt-1 text-sm text-bad">{form.errors.name}</p>}
        </form>
    );
}
