import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { say, t } from '@/lib/lang';
import AppLayout from '@/layouts/AppLayout';

interface Row {
    id: number;
    subject: string;
    subject_bn: string;
    host: string;
    is_host: boolean;
    questions: number;
    players: number;
    stage: 'waiting' | 'countdown' | 'playing' | 'done';
}

function BattleRow({ row, children }: { row: Row; children?: React.ReactNode }) {
    return (
        <li className="flex flex-wrap items-center gap-2 p-3 text-sm">
            <span className="min-w-0 flex-1">
                <b>{say(row.subject, row.subject_bn)}</b>
                <span className="block text-xs text-mute">
                    {row.is_host ? t('Your battle') : t("{0}'s battle", row.host)} · {t('{0} questions', row.questions)}{' '}
                    · {t('{0} players', row.players)}
                </span>
            </span>
            {children}
        </li>
    );
}

export default function Battles({
    on,
    questions,
    seconds_per_question,
    invites,
    open,
    past,
    subjects,
}: {
    on: boolean;
    questions: number;
    seconds_per_question: number;
    invites: Row[];
    open: Row[];
    past: Row[];
    subjects: { id: number; name_en: string; name_bn: string }[];
}) {
    const [refused, setRefused] = useState<Record<string, string>>({});
    const create = useForm({ subject_id: subjects[0]?.id ?? 0 });
    const problem = (errors: Record<string, string>) =>
        Object.keys(errors).length > 0 && (
            <p className="mt-2 text-sm text-bad" role="alert">
                {Object.values(errors).join(' ')}
            </p>
        );

    return (
        <AppLayout title={t('Live battle')}>
            <h1 className="text-2xl font-bold">{t('Live battle')}</h1>
            <p className="mt-1 text-mute">
                {t(
                    'Answer the same {0} questions at the same time as other students. It takes {1} minutes.',
                    questions,
                    Math.ceil((questions * seconds_per_question) / 60),
                )}
            </p>

            {problem(refused)}
            {invites.length > 0 && (
                <section className="card mt-4 border-pri">
                    <h2 className="px-3 pt-3 font-semibold">{t('You are invited')}</h2>
                    <ul className="divide-y divide-line">
                        {invites.map((row) => (
                            <BattleRow key={row.id} row={row}>
                                <button
                                    className="btn-pri"
                                    onClick={() => router.post(`/battles/${row.id}/seat`, {}, { onError: setRefused })}
                                >
                                    {t('Join')}
                                </button>
                                <button className="btn-soft" onClick={() => router.delete(`/battles/${row.id}`)}>
                                    {t('No thanks')}
                                </button>
                            </BattleRow>
                        ))}
                    </ul>
                </section>
            )}
            {open.length > 0 && (
                <section className="card mt-4">
                    <h2 className="px-3 pt-3 font-semibold">{t('Open now')}</h2>
                    <ul className="divide-y divide-line">
                        {open.map((row) => (
                            <BattleRow key={row.id} row={row}>
                                <Link href={`/battles/${row.id}`} className="btn-pri">
                                    {t('Go back in')}
                                </Link>
                            </BattleRow>
                        ))}
                    </ul>
                </section>
            )}

            {!on ? (
                <p className="card mt-4 p-4">{t('Battles are turned off right now.')}</p>
            ) : (
                <form
                    className="card mt-4 max-w-2xl p-4"
                    onSubmit={(e) => {
                        e.preventDefault();
                        create.post('/battles');
                    }}
                >
                    <h2 className="text-lg font-semibold">{t('Start a new battle')}</h2>
                    <label className="mt-3 block text-sm font-medium">
                        {t('Subject')}
                        <select
                            className="field mt-1"
                            value={create.data.subject_id}
                            onChange={(e) => create.setData('subject_id', Number(e.target.value))}
                        >
                            {subjects.map((s) => (
                                <option key={s.id} value={s.id}>
                                    {say(s.name_en, s.name_bn)}
                                </option>
                            ))}
                        </select>
                    </label>
                    <button className="btn-pri mt-3 w-full" disabled={create.processing}>
                        {t('Next: invite players')}
                    </button>
                    {problem(create.errors)}
                </form>
            )}

            {past.length > 0 && (
                <>
                    <h2 className="mt-6 text-lg font-semibold">{t('Finished battles')}</h2>
                    <ul className="card mt-2 divide-y divide-line">
                        {past.map((row) => (
                            <BattleRow key={row.id} row={row}>
                                <Link href={`/battles/${row.id}`} className="btn-soft">
                                    {t('Result')}
                                </Link>
                            </BattleRow>
                        ))}
                    </ul>
                </>
            )}
        </AppLayout>
    );
}
