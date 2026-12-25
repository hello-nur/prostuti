import { place } from '@/lang/places';
import { Link, useForm } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import Icon from '@/components/Icon';
import AppLayout from '@/layouts/AppLayout';
import { say, t } from '@/lib/lang';

interface Application {
    status: string;
    school?: { name_en: string; name_bn: string };
}

export default function Teach({
    application,
    subjects,
}: {
    application: Application | null;
    subjects: { id: number; name_en: string; name_bn: string }[];
}) {
    const form = useForm<{ school_id: number | null; subject_id: number | null; note: string }>({
        school_id: null,
        subject_id: null,
        note: '',
    });
    const [q, setQ] = useState('');
    const [found, setFound] = useState<{ id: number; name_en: string; name_bn: string; district: string }[]>([]);
    const [schoolName, setSchoolName] = useState('');

    useEffect(() => {
        if (q.trim().length < 2) return;
        const t = setTimeout(() => {
            fetch(`/school-search?q=${encodeURIComponent(q)}`, { headers: { Accept: 'application/json' } })
                .then((r) => r.json())
                .then((d) => setFound(d.schools ?? []))
                .catch(() => setFound([]));
        }, 250);
        return () => clearTimeout(t);
    }, [q]);

    if (application?.status === 'approved' || application?.status === 'pending') {
        const approved = application.status === 'approved';
        return (
            <AppLayout title={t('Teach on Prostuti')}>
                <div className="card mx-auto mt-4 max-w-xl p-6 text-center">
                    <span
                        className={`mx-auto grid size-14 place-items-center rounded-2xl ${approved ? 'bg-ok-soft text-ok' : 'bg-warn-soft text-warn'}`}
                    >
                        <Icon name={approved ? 'check' : 'timer'} className="size-7" />
                    </span>
                    <h1 className="mt-4 text-xl font-bold">
                        {approved ? t('You are approved') : t('We got your request')}
                    </h1>
                    <p className="mt-2 text-mute">
                        {approved
                            ? t('Your teacher panel is open.')
                            : t('We are checking your details. A message comes to your bell when your panel opens.')}
                    </p>
                    <p className="mt-1 text-sm text-mute">
                        {say(application.school?.name_en, application.school?.name_bn)}
                    </p>
                    {approved && (
                        <Link href="/teacher" className="btn-pri mt-5 px-6 py-3">
                            {t('Open my teacher panel')}
                        </Link>
                    )}
                </div>
            </AppLayout>
        );
    }

    return (
        <AppLayout title={t('Teach on Prostuti')}>
            <div className="mx-auto max-w-xl">
                <h1 className="text-2xl font-bold">{t('Teach on Prostuti')}</h1>
                <p className="mt-1 text-mute">
                    {t('Tell us your school. We check it, then your teacher panel opens.')}
                </p>
                {application && (
                    <p className="mt-4 rounded-xl bg-warn-soft p-4 text-sm text-warn">
                        {t('We could not approve this application. You can apply again with your school details.')}
                    </p>
                )}
                <form
                    className="card mt-4 grid gap-3 p-4 text-sm"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/teach');
                    }}
                >
                    <label className="block">
                        <span className="font-medium">{t('Your school')}</span>
                        <input
                            className="field mt-1"
                            placeholder={t('Search by name or EIIN')}
                            value={schoolName || q}
                            onChange={(e) => {
                                setSchoolName('');
                                form.setData('school_id', null);
                                setQ(e.target.value);
                            }}
                        />
                    </label>
                    {!form.data.school_id && found.length > 0 && (
                        <ul className="divide-y divide-line rounded border border-line">
                            {found.map((s) => (
                                <li key={s.id}>
                                    <button
                                        type="button"
                                        className="w-full p-2 text-left hover:bg-pri-soft"
                                        onClick={() => {
                                            form.setData('school_id', s.id);
                                            setSchoolName(say(s.name_en, s.name_bn));
                                        }}
                                    >
                                        {say(s.name_en, s.name_bn)}{' '}
                                        <span className="text-xs text-mute">{place(s.district)}</span>
                                    </button>
                                </li>
                            ))}
                        </ul>
                    )}
                    <label className="block">
                        <span className="font-medium">{t('Subject you teach')}</span>
                        <select
                            className="field mt-1"
                            value={form.data.subject_id ?? ''}
                            onChange={(e) => form.setData('subject_id', e.target.value ? Number(e.target.value) : null)}
                        >
                            <option value="">—</option>
                            {subjects.map((s) => (
                                <option key={s.id} value={s.id}>
                                    {say(s.name_en, s.name_bn)}
                                </option>
                            ))}
                        </select>
                    </label>
                    <label className="block">
                        <span className="font-medium">{t('Anything we should know (optional)')}</span>
                        <textarea
                            className="field mt-1"
                            rows={3}
                            value={form.data.note}
                            onChange={(e) => form.setData('note', e.target.value)}
                        />
                    </label>
                    {Object.values(form.errors).length > 0 && (
                        <p className="text-bad">{Object.values(form.errors).join(' ')}</p>
                    )}
                    <button className="btn-pri" disabled={form.processing || !form.data.school_id}>
                        {t('Apply')}
                    </button>
                </form>
                <p className="mt-4 text-sm text-mute">
                    {t('Are you a student?')}{' '}
                    <Link href="/profile/class" className="font-semibold text-pri hover:underline">
                        {t('Go to the student pages')}
                    </Link>
                </p>
            </div>
        </AppLayout>
    );
}
