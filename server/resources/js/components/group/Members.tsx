import { router } from '@inertiajs/react';
import { confirmAction } from '@/components/confirm';
import Face from '@/components/group/Face';
import More, { type Choice } from '@/components/group/More';
import type { Group, Member } from '@/components/group/types';
import { t } from '@/lib/lang';

const quiet = { preserveScroll: true, preserveState: true };

export function RoleChip({ group, id }: { group: Group; id: number }) {
    if (id === group.owner_id) return <span className="chip bg-sun text-sun-ink">{t('Leader')}</span>;
    if (group.people.find((m) => m.id === id)?.moderator)
        return <span className="chip bg-pri-soft text-pri">{t('Moderator')}</span>;
    return null;
}

export default function Members({ group, me }: { group: Group; me?: number }) {
    const rank = (m: Member) => (m.id === group.owner_id ? 0 : m.moderator ? 1 : 2);
    const people = [...group.people].sort((a, b) => rank(a) - rank(b));

    return (
        <section className="card p-4">
            <h2 className="text-lg font-semibold">{t('Members ({0})', group.people.length)}</h2>
            <ul className="mt-1 divide-y divide-line">
                {people.map((m) => (
                    <li key={m.id} className="flex items-center gap-3 py-2.5 text-sm">
                        <Face name={m.name} icon={m.avatar_icon} online={m.online} />
                        <span className="min-w-0 flex-1">
                            <b className="block truncate">{m.id === me ? t('You') : m.name}</b>
                            <span className="flex flex-wrap gap-1">
                                <RoleChip group={group} id={m.id} />
                                {m.silenced && (
                                    <span className="chip bg-warn-soft text-warn">{t('Posting is stopped')}</span>
                                )}
                            </span>
                        </span>
                        {m.id !== me && <More label={t('More about {0}', m.name)} choices={choices(group, m)} />}
                    </li>
                ))}
            </ul>
        </section>
    );
}

function choices(group: Group, m: Member): Choice[] {
    const url = `/groups/${group.id}`;
    const list: Choice[] = [];
    if (group.is_owner) {
        list.push(
            m.moderator
                ? {
                      text: t('Take back moderator'),
                      onClick: () => router.delete(`${url}/moderators/${m.id}`, quiet),
                  }
                : { text: t('Make moderator'), onClick: () => router.post(`${url}/moderators/${m.id}`, {}, quiet) },
            {
                text: t('Make leader'),
                onClick: async () => {
                    const sure = await confirmAction({
                        title: t('Make {0} the leader?', m.name),
                        text: t('You stay in the group as a member.'),
                        confirm: t('Make leader'),
                    });
                    if (sure) router.put(`${url}/leader`, { user_id: m.id }, quiet);
                },
            },
        );
    }
    if (group.is_owner || (group.runs && !m.moderator && m.id !== group.owner_id)) {
        list.push(
            {
                text: m.silenced ? t('Let them post again') : t('Stop posts for 7 days'),
                onClick: () => router.put(`${url}/members/${m.id}`, { silent: !m.silenced }, quiet),
            },
            {
                text: t('Remove'),
                bad: true,
                onClick: async () => {
                    const sure = await confirmAction({
                        title: t('Remove {0}?', m.name),
                        text: t('They cannot come back by themselves. You can invite them again.'),
                        confirm: t('Remove'),
                        tone: 'bad',
                    });
                    if (sure) router.delete(`${url}/members/${m.id}`, quiet);
                },
            },
        );
    }
    list.push({
        text: t('Report'),
        onClick: () => {
            const reason = prompt(t('Report {0} to the Prostuti team? Tell us what happened (optional).', m.name));
            if (reason !== null) router.post(`/users/${m.id}/reports`, { reason, place: 'group' }, quiet);
        },
    });
    return list;
}
