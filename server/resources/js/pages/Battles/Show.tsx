import { Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import BattleSeats, { type Seat } from '@/components/BattleSeats';
import { confirmAction } from '@/components/confirm';
import AppLayout from '@/layouts/AppLayout';
import { say, t } from '@/lib/lang';

interface Person {
    user_id: number;
    name: string;
}

interface Battle {
    id: number;
    code: string;
    subject: string;
    subject_bn: string;
    questions: number;
    seconds: number;
    max_players: number;
    stage: 'waiting' | 'countdown' | 'playing' | 'done' | 'closed';
    starts_at: string | null;
    ends_at: string | null;
    now: string;
    host: string;
    is_host: boolean;
    status: 'invited' | 'joined' | 'declined';
    finished: boolean;
    attempt_id: number | null;
    players: Seat[];
    together: number;
    friends: Person[];
    others: Person[];
}

const clock = (seconds: number) => `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;

/** useLeft counts the whole seconds to a moment by the server's clock, since a phone's own can be minutes off. */
function useLeft(to: string | null, now: string) {
    const [skew, setSkew] = useState(0);
    const [left, setLeft] = useState<number | null>(null);
    useEffect(() => setSkew(new Date(now).getTime() - Date.now()), [now]);
    useEffect(() => {
        if (!to) return setLeft(null);
        const tick = () => setLeft(Math.max(0, Math.ceil((new Date(to).getTime() - Date.now() - skew) / 1000)));
        tick();
        const id = setInterval(tick, 250);
        return () => clearInterval(id);
    }, [to, skew]);
    return left;
}

export default function BattlePage({ battle }: { battle: Battle }) {
    const [error, setError] = useState('');
    const [copied, setCopied] = useState(false);
    const live = battle.stage !== 'done' && battle.stage !== 'closed';
    const joined = battle.status === 'joined';
    const left = useLeft(battle.stage === 'countdown' ? battle.starts_at : battle.ends_at, battle.now);
    const options = {
        preserveScroll: true,
        preserveState: true,
        onSuccess: () => setError(''),
        onError: (errors: Record<string, string>) => setError(Object.values(errors).join(' ')),
    };

    useEffect(() => {
        if (!live) return;
        const id = setInterval(() => router.reload({ only: ['battle'] }), 2500);
        return () => clearInterval(id);
    }, [live]);

    // When the countdown ends, every player's page opens the questions by itself.
    const opening = useRef(false);
    const begin =
        joined && !battle.finished && (battle.stage === 'playing' || (battle.stage === 'countdown' && left === 0));
    useEffect(() => {
        if (!begin || opening.current) return;
        opening.current = true;
        router.post(`/battles/${battle.id}/attempt`, {}, { onError: () => (opening.current = false) });
    }, [begin, battle.id, battle.now]);

    const share = async () => {
        const url = `${location.origin}/battles?code=${battle.code}`;
        const text = t('Join my quiz battle on Prostuti. Code: {0}', battle.code);
        if (navigator.share) await navigator.share({ text, url }).catch(() => undefined);
        else {
            await navigator.clipboard.writeText(`${text} ${url}`);
            setCopied(true);
        }
    };
    const leave = async () => {
        const sure = await confirmAction({
            title: battle.is_host ? t('Close this battle?') : t('Leave this battle?'),
            text: battle.is_host ? t('It closes for everyone who joined.') : t('You can come back with the code.'),
            confirm: battle.is_host ? t('Close the battle') : t('Leave'),
            cancel: t('Stay'),
        });
        if (sure) router.delete(`/battles/${battle.id}`, options);
    };
    const report = (seat: Seat) => {
        const reason = prompt(t('Report {0} to the Prostuti team? Tell us what happened (optional).', seat.name));
        if (reason !== null)
            router.post(`/users/${seat.user_id}/reports`, { reason, place: 'battle' }, { preserveScroll: true });
    };

    const seated = battle.players.filter((p) => p.status === 'joined');
    const waiting = battle.players.filter((p) => p.status === 'invited');
    const me = battle.players.find((p) => p.me);

    return (
        <AppLayout title={t('Live battle')}>
            <div className="mx-auto max-w-2xl">
                <h1 className="text-2xl font-bold">{say(battle.subject, battle.subject_bn)}</h1>
                <p className="mt-1 text-mute">
                    {battle.is_host ? t('Your battle') : t("{0}'s battle", battle.host)} ·{' '}
                    {t('{0} questions', battle.questions)} · {clock(battle.seconds)}
                </p>
                {error && (
                    <p className="card mt-3 p-3 text-bad" role="alert">
                        {error}
                    </p>
                )}

                {battle.stage === 'closed' && (
                    <section className="card mt-4 p-6 text-center">
                        <p>{t('This battle was closed before it started.')}</p>
                        <Link href="/battles" className="btn-pri mt-3">
                            {t('Open a new battle')}
                        </Link>
                    </section>
                )}

                {battle.stage === 'waiting' && (
                    <>
                        <section className="card mt-4 p-4 text-center">
                            <BattleSeats seats={battle.players} max={battle.max_players} />
                            {battle.status === 'invited' && (
                                <div className="mt-4 flex justify-center gap-2">
                                    <button
                                        className="btn-pri"
                                        onClick={() => router.post('/battle-players', { code: battle.code }, options)}
                                    >
                                        {t('Join')}
                                    </button>
                                    <button
                                        className="btn-soft"
                                        onClick={() => router.delete(`/battles/${battle.id}`, options)}
                                    >
                                        {t('No thanks')}
                                    </button>
                                </div>
                            )}
                            {battle.is_host &&
                                (seated.length < 2 ? (
                                    <p className="mt-4 font-medium" role="status">
                                        {t('Waiting for players. Invite someone below.')}
                                    </p>
                                ) : (
                                    <button
                                        className="btn-pri mt-4 w-full"
                                        onClick={() => router.post(`/battles/${battle.id}/start`, {}, options)}
                                    >
                                        {t('Start now with {0} players', seated.length)}
                                    </button>
                                ))}
                            {joined && !battle.is_host && (
                                <p className="mt-4 font-medium" role="status">
                                    {t('You are in. Wait for {0} to start.', battle.host)}
                                </p>
                            )}
                        </section>
                        {battle.is_host && (
                            <section className="card mt-4 p-4">
                                <h2 className="text-lg font-semibold">{t('Invite players')}</h2>
                                <p className="mt-2 text-sm text-mute">
                                    {t('Send this code to a friend. They type it in Live battle.')}
                                </p>
                                <div className="mt-1 flex flex-wrap items-center gap-3">
                                    <b className="flex-1 text-3xl tracking-widest">{battle.code}</b>
                                    <button className={seated.length < 2 ? 'btn-pri' : 'btn-soft'} onClick={share}>
                                        {copied ? t('Copied') : t('Send the code')}
                                    </button>
                                </div>
                                <People
                                    title={t('Your friends')}
                                    people={battle.friends}
                                    invite={(id) =>
                                        router.post(`/battles/${battle.id}/invites`, { user_id: id }, options)
                                    }
                                />
                                <People
                                    title={t('Students who want to play now')}
                                    people={battle.others}
                                    invite={(id) =>
                                        router.post(`/battles/${battle.id}/invites`, { user_id: id }, options)
                                    }
                                />
                                {waiting.length > 0 && (
                                    <p className="mt-3 text-sm text-mute">
                                        {t('Invited, no answer yet: {0}', waiting.map((p) => p.name).join(', '))}
                                    </p>
                                )}
                            </section>
                        )}
                        {joined && (
                            <button className="btn-soft mt-4" onClick={leave}>
                                {battle.is_host ? t('Close the battle') : t('Leave')}
                            </button>
                        )}
                    </>
                )}

                {(battle.stage === 'countdown' || battle.stage === 'playing') && (
                    <section className="card mt-4 p-6 text-center">
                        {battle.stage === 'countdown' ? (
                            <>
                                <p className="font-medium">{t('Get ready')}</p>
                                <p
                                    className="mx-auto my-4 grid size-32 place-items-center rounded-full border-4 border-pri text-6xl font-bold text-pri tabular-nums"
                                    role="timer"
                                >
                                    {left ?? ''}
                                </p>
                            </>
                        ) : (
                            <p className="mb-4 text-lg font-semibold" role="status">
                                {battle.finished
                                    ? t('Your answers are in. Waiting for the others: {0}', clock(left ?? 0))
                                    : t('Opening the questions…')}
                            </p>
                        )}
                        <BattleSeats seats={battle.players} max={seated.length} />
                    </section>
                )}

                {battle.stage === 'done' && (
                    <>
                        <section className="card mt-4 p-6 text-center">
                            {me?.correct != null ? (
                                <>
                                    <p className="text-mute">{t('Your right answers')}</p>
                                    <p className="font-display text-5xl font-bold text-pri tabular-nums">
                                        {me.correct}/{battle.questions}
                                    </p>
                                    <p className="mt-2 font-medium">
                                        {me.rank === 1 && me.correct > 0
                                            ? t('First place. Well played!')
                                            : t('Good effort. See the ones you missed, then play again.')}
                                    </p>
                                </>
                            ) : (
                                <p>{t('You did not play this time. The next battle is one tap away.')}</p>
                            )}
                            <p className="mt-1 text-sm text-mute">
                                {t('Together you all got {0} right.', battle.together)}
                            </p>
                            <div className="mt-4 flex flex-wrap justify-center gap-2">
                                {battle.attempt_id && (
                                    <Link href={`/tests/${battle.attempt_id}`} className="btn-soft">
                                        {t('See answers')}
                                    </Link>
                                )}
                                <Link href="/battles" className="btn-pri">
                                    {t('Play again')}
                                </Link>
                            </div>
                        </section>
                        <ol className="card mt-4 divide-y divide-line">
                            {seated.map((p) => (
                                <li
                                    key={p.user_id}
                                    className={`flex items-center gap-3 p-3 ${p.me ? 'bg-pri-soft' : ''}`}
                                >
                                    <span
                                        className={`grid size-9 place-items-center rounded-full border-2 font-bold ${
                                            p.rank === 1 ? 'border-sun bg-sun text-sun-ink' : 'border-line'
                                        }`}
                                    >
                                        {p.rank ?? '·'}
                                    </span>
                                    <b className="min-w-0 flex-1 truncate">{p.me ? t('You') : p.name}</b>
                                    {p.correct != null && (
                                        <span className="text-sm tabular-nums">
                                            {p.correct}/{battle.questions} · {clock(p.seconds ?? 0)}
                                        </span>
                                    )}
                                    {!p.me && (
                                        <button
                                            className="px-2 py-2 text-sm text-mute underline hover:text-bad"
                                            aria-label={t('Report {0}', p.name)}
                                            onClick={() => report(p)}
                                        >
                                            {t('Report')}
                                        </button>
                                    )}
                                </li>
                            ))}
                        </ol>
                    </>
                )}
            </div>
        </AppLayout>
    );
}

function People({ title, people, invite }: { title: string; people: Person[]; invite: (id: number) => void }) {
    if (people.length === 0) return null;
    return (
        <>
            <h2 className="mt-4 font-semibold">{title}</h2>
            <ul className="divide-y divide-line">
                {people.map((p) => (
                    <li key={p.user_id} className="flex items-center gap-2 py-2">
                        <span className="min-w-0 flex-1 truncate">{p.name}</span>
                        <button className="btn-soft" onClick={() => invite(p.user_id)}>
                            {t('Invite')}
                        </button>
                    </li>
                ))}
            </ul>
        </>
    );
}
