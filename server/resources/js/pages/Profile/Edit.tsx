import LanguageSwitch from '@/components/LanguageSwitch';
import { VersionCard } from '@/components/VersionSwitch';
import { place } from '@/lang/places';
import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import AIKeySteps from '@/components/AIKeySteps';
import { dateLocale, say, t } from '@/lib/lang';
import Icon from '@/components/Icon';
import { Field, ProfileTabs, shortName } from '@/components/ProfileParts';
import SchoolPicker from '@/components/SchoolPicker';
import AppLayout from '@/layouts/AppLayout';
import type { EarnedBadge, SharedProps } from '@/types';

type SchoolChoice = { id: number; name_en: string; name_bn: string; district: string; eiin: string | null };

interface Account {
    can_delete: boolean;
    deletes_on: string | null;
    undo_days: number;
}

interface Profile {
    institution: string | null;
    district: string | null;
    class_no: number | null;
    target_exam: string | null;
    guardian_phone: string | null;
}

type Name = { name_en: string; name_bn: string };

/** The student's class and group, shown here and changed on its own page. */
interface Study {
    level: Name | null;
    track: Name | null;
    class_no: number | null;
    pending: boolean;
}

/** Which AI keys are saved: each is the key's last four characters, or null. The keys themselves never reach the page. */
interface AIKeyStatus {
    groq: string | null;
    gemini: string | null;
}

export default function Edit({
    districts,
    profile,
    study,
    hasPassword,
    account,
    badges,
    school,
    parents,
    aiKeys,
}: {
    districts: string[];
    profile: Profile;
    study?: Study;
    hasPassword: boolean;
    account: Account;
    parents?: ParentLinks;
    badges: EarnedBadge[];
    school: SchoolChoice | null;
    aiKeys?: AIKeyStatus;
}) {
    const user = usePage<SharedProps>().props.auth.user!;
    const form = useForm({
        name: user.name,
        target_exam: profile.target_exam ?? '',
        institution: profile.institution ?? '',
        district: profile.district ?? '',
        guardian_phone: profile.guardian_phone ?? '',
    });
    form.transform((data) => ({
        ...data,
        target_exam: data.target_exam || null,
        institution: data.institution || null,
        district: data.district || null,
        guardian_phone: data.guardian_phone || null,
    }));

    return (
        <AppLayout title={t('Your profile')}>
            <div className="mx-auto max-w-5xl">
                <header className="mb-6">
                    <h1 className="text-3xl font-bold tracking-tight text-balance">{t('Your profile')}</h1>
                    <p className="mt-1.5 text-mute">
                        {t('Your name and details. They save straight away, with no approval.')}
                    </p>
                </header>
                <ProfileTabs />

                <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_330px] lg:items-start">
                    <div className="min-w-0 space-y-6">
                        <section className="card flex flex-wrap items-center justify-between gap-3 p-5 sm:px-6">
                            <div>
                                <h2 className="text-lg font-semibold">{t('Language')}</h2>
                                <p className="mt-0.5 text-sm text-mute">
                                    {t('Every page and message is shown in this language.')}
                                </p>
                            </div>
                            <LanguageSwitch />
                        </section>
                        <VersionCard />
                        <form
                            className="card p-5 sm:p-6"
                            aria-labelledby="about"
                            onSubmit={(e) => {
                                e.preventDefault();
                                form.put('/profile', {
                                    preserveScroll: true,
                                    onSuccess: () => form.setDefaults(),
                                });
                            }}
                        >
                            <h2 id="about" className="text-lg font-semibold">
                                {t('About you')}
                            </h2>
                            <p className="mt-0.5 text-sm text-mute">
                                {t('Only your name is needed. Your district puts you on the district leaderboards.')}
                            </p>
                            <div className="mt-5 grid gap-x-4 gap-y-5 sm:grid-cols-2">
                                <Field id="name" label={t('Your name')} error={form.errors.name} wide>
                                    <input
                                        id="name"
                                        className="field"
                                        autoComplete="name"
                                        value={form.data.name}
                                        onChange={(e) => form.setData('name', e.target.value)}
                                    />
                                </Field>
                                <Field
                                    id="target_exam"
                                    label={t('Target exam')}
                                    optional
                                    error={form.errors.target_exam}
                                >
                                    <input
                                        id="target_exam"
                                        className="field"
                                        placeholder={t('SSC 2027, DU admission, 46th BCS…')}
                                        value={form.data.target_exam}
                                        onChange={(e) => form.setData('target_exam', e.target.value)}
                                    />
                                </Field>
                                <Field
                                    id="institution"
                                    label={t('School or college')}
                                    optional
                                    error={form.errors.institution}
                                >
                                    <input
                                        id="institution"
                                        className="field"
                                        autoComplete="organization"
                                        value={form.data.institution}
                                        onChange={(e) => form.setData('institution', e.target.value)}
                                    />
                                </Field>
                                <Field id="district" label={t('District')} optional error={form.errors.district}>
                                    <select
                                        id="district"
                                        className="field"
                                        value={form.data.district}
                                        onChange={(e) => form.setData('district', e.target.value)}
                                    >
                                        <option value="">{t('Choose…')}</option>
                                        {districts.map((d) => (
                                            <option key={d} value={d}>
                                                {place(d)}
                                            </option>
                                        ))}
                                    </select>
                                </Field>
                                <Field
                                    id="guardian_phone"
                                    label={t("Guardian's mobile")}
                                    optional
                                    error={form.errors.guardian_phone}
                                >
                                    <input
                                        id="guardian_phone"
                                        type="tel"
                                        inputMode="tel"
                                        autoComplete="off"
                                        className="field"
                                        placeholder={t('01XXXXXXXXX')}
                                        value={form.data.guardian_phone}
                                        onChange={(e) => form.setData('guardian_phone', e.target.value)}
                                    />
                                </Field>
                            </div>
                            <div className="mt-6 flex flex-wrap items-center gap-3 border-t border-line pt-5">
                                <button className="btn-pri" disabled={form.processing || !form.isDirty}>
                                    {t('Save details')}
                                </button>
                                <span className="text-sm text-mute" aria-live="polite">
                                    {form.processing
                                        ? t('Saving…')
                                        : form.recentlySuccessful
                                          ? t('Saved')
                                          : form.isDirty
                                            ? t('You have unsaved changes')
                                            : t('Everything is saved')}
                                </span>
                            </div>
                        </form>

                        <section className="card p-5 sm:p-6" aria-labelledby="school">
                            <h2 id="school" className="text-lg font-semibold">
                                {t('My school')}
                            </h2>
                            <SchoolPicker current={school} />
                        </section>

                        {badges.length > 0 && (
                            <section className="card p-5 sm:p-6" aria-labelledby="badges">
                                <h2 id="badges" className="text-lg font-semibold">
                                    {t('Badges')}
                                </h2>
                                <ul className="mt-3 flex flex-wrap gap-2">
                                    {badges.map((b) => (
                                        <li
                                            key={b.badge_id}
                                            className="rounded-full bg-pri-soft px-3 py-1 text-sm"
                                            title={say(b.badge?.description_en, b.badge?.description_bn)}
                                        >
                                            {b.badge?.icon} {say(b.badge?.name_en, b.badge?.name_bn)}
                                        </li>
                                    ))}
                                </ul>
                            </section>
                        )}
                    </div>

                    <aside className="space-y-4 lg:sticky lg:top-20">
                        <StudySummary name={form.data.name} study={study} />

                        {user.is_staff && (
                            <div className="card p-4 text-sm">
                                <p className="font-medium">{t('Staff account')}</p>
                                <p className="mt-1 text-mute">
                                    {t(
                                        'You only need a group to try the student pages. Two-factor sign-in is {0}.',
                                        user.has_two_factor ? t('on') : t('off'),
                                    )}
                                </p>
                                <div className="mt-3 flex flex-wrap gap-2">
                                    <Link href="/two-factor" className="btn-soft py-1.5">
                                        <Icon name="shield" className="size-4" />
                                        {user.has_two_factor ? t('Two-factor') : t('Set up two-factor')}
                                    </Link>
                                    <Link href="/password" className="btn-soft py-1.5">
                                        <Icon name="key" className="size-4" />
                                        {hasPassword ? t('Password') : t('Add a password')}
                                    </Link>
                                </div>
                            </div>
                        )}
                    </aside>
                </div>
            </div>
            {parents?.code && <ForParents parents={parents} />}
            {aiKeys && <AIKeys keys={aiKeys} />}
            <YourData account={account} />
        </AppLayout>
    );
}

/** Who the student is and what they study, with the way to change their class or group. */
function StudySummary({ name, study }: { name: string; study?: Study }) {
    return (
        <div className="card p-5">
            <div className="flex items-center gap-3">
                <span className="grid size-14 shrink-0 place-items-center rounded-full bg-pri-soft text-2xl font-bold text-pri">
                    {(name.trim() || '?').slice(0, 1).toUpperCase()}
                </span>
                <div className="min-w-0">
                    <p className="truncate text-lg font-bold">{name.trim() || t('Your name')}</p>
                    {study?.track ? (
                        <p className="text-sm text-mute">
                            {study.level ? `${shortName(say(study.level.name_en, study.level.name_bn))} · ` : ''}
                            {say(study.track.name_en, study.track.name_bn)}
                            {study.class_no ? ` ${t('· Class {0}', study.class_no)}` : ''}
                        </p>
                    ) : (
                        <p className="text-sm text-mute">{t('No group picked yet')}</p>
                    )}
                </div>
            </div>
            {study?.pending && (
                <p className="mt-3 rounded-lg bg-warn-soft px-2.5 py-1.5 text-sm text-warn">
                    {t('A change of class or group is waiting for an admin.')}
                </p>
            )}
            <Link href="/profile/class" className="btn-soft mt-4 w-full justify-center">
                <Icon name="book" className="size-4" />
                {study?.track ? t('Change class or group') : t('Pick your class and group')}
            </Link>
        </div>
    );
}

function AIKeys({ keys }: { keys: AIKeyStatus }) {
    const form = useForm({ groq_key: '', gemini_key: '' });
    const [testing, setTesting] = useState(false);
    const errors = usePage<{ errors: Record<string, string> }>().props.errors;
    const saved = keys.groq || keys.gemini;

    useEffect(() => {
        if (window.location.hash === '#ai-keys') document.getElementById('ai-keys')?.scrollIntoView();
    }, []);

    return (
        <section
            id="ai-keys"
            className="card mx-auto mt-6 max-w-5xl scroll-mt-20 p-5 sm:p-6"
            aria-labelledby="ai-keys-title"
        >
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                    <h2 id="ai-keys-title" className="text-lg font-semibold">
                        {t('Your AI key (free)')}
                    </h2>
                    <p className="mt-1 text-sm text-mute">
                        {t('Add your own free Groq or Google Gemini key and the')}{' '}
                        <Link href="/tutor" className="text-pri underline">
                            {t('AI tutor')}
                        </Link>{' '}
                        {t(
                            'uses it, with no daily limit. Without one you use Prostuti’s shared tutor, which has a daily limit.',
                        )}
                    </p>
                </div>
                <span className={`chip ${saved ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}>
                    {saved ? t('Your key is on') : t('No key yet')}
                </span>
            </div>

            <AIKeySteps />

            <form
                className="mt-5 grid gap-4 sm:grid-cols-2"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/profile/ai-keys', { preserveScroll: true, onSuccess: () => form.reset() });
                }}
            >
                <KeyField
                    id="groq-key"
                    label={t('Groq API key')}
                    placeholder="gsk_…"
                    saved={keys.groq}
                    value={form.data.groq_key}
                    error={form.errors.groq_key ?? errors.groq_key}
                    onChange={(v) => form.setData('groq_key', v)}
                    onRemove={() => router.delete('/profile/ai-keys/groq', { preserveScroll: true })}
                />
                <KeyField
                    id="gemini-key"
                    label={t('Google Gemini API key (optional backup)')}
                    placeholder="AIza…"
                    saved={keys.gemini}
                    value={form.data.gemini_key}
                    error={form.errors.gemini_key}
                    onChange={(v) => form.setData('gemini_key', v)}
                    onRemove={() => router.delete('/profile/ai-keys/gemini', { preserveScroll: true })}
                />
                <div className="flex flex-wrap items-center gap-2 sm:col-span-2">
                    <button
                        className="btn-pri"
                        disabled={form.processing || (!form.data.groq_key.trim() && !form.data.gemini_key.trim())}
                    >
                        <Icon name="key" className="size-4" />
                        {t('Save key')}
                    </button>
                    {saved && (
                        <button
                            type="button"
                            className="btn-soft"
                            disabled={testing}
                            onClick={() =>
                                router.post(
                                    '/profile/ai-keys/test',
                                    {},
                                    {
                                        preserveScroll: true,
                                        onStart: () => setTesting(true),
                                        onFinish: () => setTesting(false),
                                    },
                                )
                            }
                        >
                            {testing ? t('Testing…') : t('Test my key')}
                        </button>
                    )}
                </div>
            </form>
            <p className="mt-3 text-xs text-mute">
                {t(
                    'Your key is stored encrypted and is never shown again, even to you. Prostuti sends it only to Groq or Google, only for your tutor chats. You can remove it at any time.',
                )}
            </p>
        </section>
    );
}

interface ParentLinks {
    code: string;
    guardians: { link_id: number; name: string; since: string }[];
}

/** SendToParent shares the link that opens the parents' guide with the student's code filled in. */
function SendToParent({ code }: { code: string }) {
    const [copied, setCopied] = useState(false);
    const [showLink, setShowLink] = useState(false);
    const link = `${typeof window === 'undefined' ? '' : window.location.origin}/for-parents?code=${code}`;
    const text = t('Open this link to see a weekly summary of my study on Prostuti: {0}', link);

    return (
        <div className="mt-3 flex flex-wrap items-center gap-2">
            <a
                href={`https://wa.me/?text=${encodeURIComponent(text)}`}
                target="_blank"
                rel="noreferrer"
                className="btn-pri py-2"
            >
                {t('Send on WhatsApp')}
            </a>
            <button
                type="button"
                className="btn-soft py-2"
                onClick={async () => {
                    try {
                        await navigator.clipboard.writeText(link);
                        setCopied(true);
                    } catch {
                        setShowLink(true);
                    }
                }}
            >
                {copied ? t('Copied') : t('Copy link')}
            </button>
            {showLink && <p className="w-full text-sm break-all select-all">{link}</p>}
        </div>
    );
}

/** ForParents shows the code a parent types to follow the student, and the parents who already do. */
function ForParents({ parents }: { parents: ParentLinks }) {
    return (
        <section className="card mx-auto mt-6 max-w-5xl p-5 sm:p-6" aria-labelledby="parents-title">
            <h2 id="parents-title" className="text-lg font-semibold">
                {t('For your parents')}
            </h2>
            <p className="mt-1 text-sm text-mute">
                {t(
                    'Send this link to a parent or guardian. It shows them how to open their own free account and add you. They see a weekly summary: your streak, chapters mastered and mock tests, never your answers or messages.',
                )}
            </p>
            <SendToParent code={parents.code} />
            <p className="mt-4 text-sm text-mute">{t('Or tell them this code')}</p>
            <p className="mt-1 font-mono text-2xl font-bold tracking-widest">{parents.code}</p>
            <button
                type="button"
                className="mt-2 text-sm text-pri hover:underline"
                onClick={() => router.put('/parent-code', {}, { preserveScroll: true })}
            >
                {t('Make a new code')}
            </button>
            {parents.guardians.length > 0 && (
                <ul className="mt-4 divide-y divide-line text-sm">
                    {parents.guardians.map((g) => (
                        <li key={g.link_id} className="flex items-center justify-between py-2">
                            <span>
                                {g.name}{' '}
                                <span className="text-mute">
                                    {t(
                                        'since {0}',
                                        new Date(g.since).toLocaleDateString(dateLocale, {
                                            day: 'numeric',
                                            month: 'short',
                                        }),
                                    )}
                                </span>
                            </span>
                            <button
                                type="button"
                                className="text-bad hover:underline"
                                onClick={() => router.delete(`/guardians/${g.link_id}`, { preserveScroll: true })}
                            >
                                {t('Remove')}
                            </button>
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}

function KeyField({
    id,
    label,
    placeholder,
    saved,
    value,
    error,
    onChange,
    onRemove,
}: {
    id: string;
    label: string;
    placeholder: string;
    saved: string | null;
    value: string;
    error?: string;
    onChange: (value: string) => void;
    onRemove: () => void;
}) {
    return (
        <div>
            <label className="label" htmlFor={id}>
                {label}
            </label>
            <input
                id={id}
                className="field font-mono"
                type="password"
                autoComplete="off"
                spellCheck={false}
                placeholder={saved ? t('Saved ({0}) — paste a new key to replace it', saved) : placeholder}
                value={value}
                onChange={(e) => onChange(e.target.value)}
            />
            {saved && (
                <p className="mt-1 flex flex-wrap items-center gap-2 text-xs text-ok">
                    <Icon name="check" className="size-3.5" />
                    {t('Saved, ending {0}', saved)}
                    <button type="button" className="text-bad underline" onClick={onRemove}>
                        {t('Remove')}
                    </button>
                </p>
            )}
            {error && <p className="mt-1 text-sm text-bad">{error}</p>}
        </div>
    );
}

function YourData({ account }: { account: Account }) {
    const [confirming, setConfirming] = useState(false);
    const on = account.deletes_on
        ? new Date(account.deletes_on).toLocaleDateString(dateLocale, {
              day: 'numeric',
              month: 'long',
              year: 'numeric',
          })
        : null;

    return (
        <section id="your-data" className="card mx-auto mt-6 max-w-5xl p-5 sm:p-6" aria-labelledby="your-data-title">
            <h2 id="your-data-title" className="text-lg font-semibold">
                {t('Your data')}
            </h2>
            <p className="mt-1 text-sm text-mute">
                {t('Download your profile, every test with your answers, and your XP as a file.')}{' '}
                <Link href="/privacy" className="text-pri underline">
                    {t('How we use your data')}
                </Link>
            </p>
            <a href="/account/export" className="btn-soft mt-3 inline-flex py-1.5" download>
                <Icon name="upload" className="size-4 rotate-180" />
                {t('Download my data')}
            </a>

            <h3 className="mt-6 font-semibold">{t('Delete account')}</h3>
            {!account.can_delete ? (
                <p className="mt-1 text-sm text-mute">
                    {t('Staff accounts cannot delete themselves. Ask the site owner to remove your account.')}
                </p>
            ) : on ? (
                <div className="mt-2 rounded-lg border border-bad/40 bg-bad-soft p-3 text-sm">
                    <p>{t('Your account and all its data will be deleted on {0}.', on)}</p>
                    <button
                        type="button"
                        className="btn-pri mt-2 py-1.5"
                        onClick={() => router.delete('/account/deletion', { preserveScroll: true })}
                    >
                        {t('Keep my account')}
                    </button>
                </div>
            ) : (
                <>
                    <p className="mt-1 text-sm text-mute">
                        {t(
                            'Your tests, answers, XP, streak and bookmarks are removed {0} days after you ask. Until then you can sign in and undo it.',
                            account.undo_days,
                        )}
                    </p>
                    {confirming ? (
                        <div className="mt-2 flex flex-wrap gap-2">
                            <button
                                type="button"
                                className="btn-bad py-1.5"
                                onClick={() =>
                                    router.post(
                                        '/account/deletion',
                                        {},
                                        { preserveScroll: true, onFinish: () => setConfirming(false) },
                                    )
                                }
                            >
                                {t('Yes, delete my account')}
                            </button>
                            <button type="button" className="btn-soft py-1.5" onClick={() => setConfirming(false)}>
                                {t('Cancel')}
                            </button>
                        </div>
                    ) : (
                        <button type="button" className="btn-soft mt-2 py-1.5" onClick={() => setConfirming(true)}>
                            {t('Delete my account')}
                        </button>
                    )}
                </>
            )}
        </section>
    );
}
