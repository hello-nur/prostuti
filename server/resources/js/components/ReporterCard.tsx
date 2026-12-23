import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Avatar } from '@/components/SiteNav';
import type { Reporter } from '@/types';

const day = (at: string | null) =>
    at
        ? new Date(at).toLocaleDateString('en-GB', {
              timeZone: 'Asia/Dhaka',
              day: 'numeric',
              month: 'short',
              year: 'numeric',
          })
        : 'Never';

function Row({ name, children }: { name: string; children: ReactNode }) {
    return (
        <div className="flex justify-between gap-3">
            <dt className="shrink-0 text-mute">{name}</dt>
            <dd className="min-w-0 text-right break-words">{children}</dd>
        </div>
    );
}

/** Who sent a report: how to reach them, what they study and what else they reported. */
export default function ReporterCard({ reporter: p }: { reporter: Reporter }) {
    const s = p.study;
    const others = p.others ?? [];
    const contact = p.email ?? p.phone;

    return (
        <section className="card p-4 text-sm">
            <h2 className="text-xs text-mute">
                Reported by · <span lang="bn">রিপোর্ট করেছে</span>
            </h2>
            <div className="mt-2 flex items-center gap-3">
                <Avatar user={p} className="size-12" />
                <div className="min-w-0">
                    <p className="font-semibold break-words">{p.name}</p>
                    <p className="text-xs text-mute">{p.is_parent ? 'Parent' : p.roles.join(', ')}</p>
                </div>
                {p.blocked && <span className="chip ml-auto bg-bad-soft text-bad">Blocked</span>}
            </div>
            <dl className="mt-3 space-y-1.5">
                {p.phone && (
                    <Row name="Phone">
                        <a href={`tel:${p.phone}`} className="text-pri hover:underline">
                            {p.phone}
                        </a>
                        {!p.phone_verified && <span className="block text-xs text-mute">not verified</span>}
                    </Row>
                )}
                {p.email && (
                    <Row name="Email">
                        <a href={`mailto:${p.email}`} className="break-all text-pri hover:underline">
                            {p.email}
                        </a>
                        {!p.email_verified && <span className="block text-xs text-mute">not verified</span>}
                    </Row>
                )}
                {s && (
                    <>
                        <Row name="Class">
                            {[s.level_en, s.track_en].filter(Boolean).join(' · ') || 'Not picked yet'}
                        </Row>
                        <Row name="Version">{s.version === 'en' ? 'English' : 'Bangla'}</Row>
                        {s.school && <Row name="School">{s.school}</Row>}
                        {s.district && <Row name="District">{s.district}</Row>}
                        {s.target_exam && <Row name="Target">{s.target_exam}</Row>}
                        <Row name="Own AI key">{s.own_ai_key || 'None saved'}</Row>
                        <Row name="Progress">
                            {s.tests.toLocaleString()} {s.tests === 1 ? 'test' : 'tests'} · {s.xp.toLocaleString()} XP ·{' '}
                            {s.streak}-day streak
                        </Row>
                    </>
                )}
                <Row name="Joined">{day(p.joined_at)}</Row>
                <Row name="Last sign-in">{day(p.last_login_at)}</Row>
            </dl>
            {p.can_open && contact && (
                <Link
                    href={`/admin/users?search=${encodeURIComponent(contact)}`}
                    className="btn-soft mt-3 w-full justify-center"
                >
                    Open account
                </Link>
            )}
            {others.length > 0 && (
                <div className="mt-4 border-t border-line pt-3">
                    <h3 className="text-xs text-mute">Other reports ({p.reports - 1})</h3>
                    <ul className="mt-1 space-y-1">
                        {others.map((o) => (
                            <li key={o.id}>
                                <Link href={`/admin/tickets/${o.id}`} className="line-clamp-1 text-pri hover:underline">
                                    #{o.id} {o.message}
                                </Link>
                            </li>
                        ))}
                    </ul>
                </div>
            )}
        </section>
    );
}
