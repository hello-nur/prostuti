import LanguageSwitch from '@/components/LanguageSwitch';
import { VersionCard } from '@/components/VersionSwitch';
import { place } from '@/lang/places';
import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { AskSupport } from '@/components/AIHelp';
import AIKeySteps, { KeyAgeNote, PriceChip, useKeyServices } from '@/components/AIKeySteps';
import { dateLocale, say, t } from '@/lib/lang';
import Icon, { type IconName } from '@/components/Icon';
import AvatarArt, { avatarName } from '@/components/AvatarArt';
import { Field, shortName } from '@/components/ProfileParts';
import SchoolPicker from '@/components/SchoolPicker';
import { Avatar } from '@/components/SiteNav';
import ColorChoice from '@/components/ColorChoice';
import { ThemeChoice } from '@/components/ThemeSwitch';
import AppLayout from '@/layouts/AppLayout';
import type { AuthUser, EarnedBadge, SharedProps, KeyService } from '@/types';

type SchoolChoice = {
    id: number;
    name_en: string;
    name_bn: string;
    district: string;
    eiin: string | null;
};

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
type AIKeyStatus = Record<KeyService['key'], string | null>;

type Section = 'info' | 'look' | 'parents' | 'password' | 'ai' | 'data';

/** Which part of the profile the address asks for; a phone shows the list of parts first. */
function useSection(): Section | null {
    const [path, query] = usePage().url.split('#')[0].split('?');
    const asked = new URLSearchParams(query ?? '').get('section');
    const known = ['info', 'look', 'parents', 'password', 'ai', 'data'] as const;
    return path === '/profile' ? (known.find((s) => s === asked) ?? null) : null;
}

// Links saved before the profile had parts.
const oldLinks: Record<string, string> = {
    '#ai-keys': '/profile?section=ai',
    '#your-data': '/profile?section=data',
    '#school': '/profile?section=info',
};

export default function Edit({
    districts,
    profile,
    study,
    hasPassword,
    smsOn = false,
    newPhone = '',
    email = { on: false, confirmed: false },
    avatars = [],
    account,
    badges,
    school,
    parents,
    aiKeys,
    aiNames,
}: {
    districts: string[];
    profile: Profile;
    study?: Study;
    hasPassword: boolean;
    /** Whether the site texts codes, so a new number is checked before it is saved. */
    smsOn?: boolean;
    /** The new number that waits for its code. */
    newPhone?: string;
    /** Whether the site sends links by email, and whether the student opened theirs. */
    email?: { on: boolean; confirmed: boolean };
    avatars?: string[];
    account: Account;
    parents?: ParentLinks;
    badges: EarnedBadge[];
    school: SchoolChoice | null;
    aiKeys?: AIKeyStatus;
    aiNames?: Record<string, string>;
}) {
    const user = usePage<SharedProps>().props.auth.user!;
    const form = useForm({
        name: user.name,
        target_exam: profile.target_exam ?? '',
        institution: profile.institution ?? '',
        district: profile.district ?? '',
        guardian_phone: profile.guardian_phone ?? '',
        avatar_icon: user.avatar_icon ?? 'none',
    });
    const asked = useSection();
    const section = asked ?? 'info';

    useEffect(() => {
        const now = oldLinks[window.location.hash];
        if (now) router.visit(now, { replace: true });
    }, []);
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
                <div className="grid gap-6 lg:grid-cols-[270px_minmax(0,1fr)] lg:items-start">
                    <aside className={`space-y-4 ${asked ? 'hidden lg:block' : ''}`}>
                        <Summary user={{ ...user, name: form.data.name }} icon={form.data.avatar_icon} study={study} />
                        <Sections
                            now={section}
                            asked={!!asked}
                            parts={[
                                ['info', 'user', t('My details')],
                                ['look', 'sun', t('Theme and language')],
                                ...(parents?.code ? ([['parents', 'shield', t('Parents')]] as const) : []),
                                ['password', 'lock', t('Password and number')],
                                ...(aiKeys ? ([['ai', 'key', t('AI key')]] as const) : []),
                                ['data', 'upload', t('My data')],
                            ]}
                        />
                    </aside>

                    <div className={`min-w-0 space-y-5 ${asked ? '' : 'hidden lg:block'}`}>
                        <Link
                            href="/profile"
                            className="inline-flex min-h-11 items-center gap-2 font-semibold text-pri lg:hidden"
                        >
                            <Icon name="arrow" className="size-5 rotate-180" />
                            {t('All settings')}
                        </Link>
                        {section === 'info' && (
                            <>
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
                                    <h1 id="about" className="text-2xl font-bold">
                                        {t('My details')}
                                    </h1>
                                    <p className="mt-0.5 text-sm text-mute">
                                        {t(
                                            'Only your name is needed. Your district puts you on the district leaderboards.',
                                        )}
                                    </p>
                                    <fieldset className="mt-5">
                                        <legend className="mb-2 font-semibold">{t('Choose your picture')}</legend>
                                        <div className="flex flex-wrap gap-2">
                                            {['none', ...avatars].map((icon) => {
                                                const name =
                                                    icon === 'none' ? t('My own letter or photo') : avatarName(icon);
                                                return (
                                                    <label key={icon} title={name} className="cursor-pointer">
                                                        <input
                                                            type="radio"
                                                            name="avatar_icon"
                                                            className="peer sr-only"
                                                            checked={form.data.avatar_icon === icon}
                                                            onChange={() => form.setData('avatar_icon', icon)}
                                                            aria-label={name}
                                                        />
                                                        <span className="block rounded-full border-4 border-transparent p-0.5 peer-checked:border-pri peer-focus-visible:ring-2 peer-focus-visible:ring-pri/40">
                                                            {icon === 'none' ? (
                                                                <Avatar
                                                                    user={{
                                                                        ...user,
                                                                        name: form.data.name,
                                                                        avatar_icon: null,
                                                                    }}
                                                                    className="size-13 text-xl"
                                                                />
                                                            ) : (
                                                                <AvatarArt icon={icon} className="size-13" />
                                                            )}
                                                        </span>
                                                    </label>
                                                );
                                            })}
                                        </div>
                                        {form.errors.avatar_icon && (
                                            <p className="mt-1 text-sm text-bad">{form.errors.avatar_icon}</p>
                                        )}
                                    </fieldset>
                                    <div className="mt-6 grid gap-x-4 gap-y-5 sm:grid-cols-2">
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
                                        <Field
                                            id="district"
                                            label={t('District')}
                                            optional
                                            error={form.errors.district}
                                        >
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
                            </>
                        )}
                        {section === 'look' && (
                            <>
                                <section className="card p-5 sm:p-6">
                                    <h1 className="text-2xl font-bold">{t('Theme and language')}</h1>
                                    <h2 className="mt-5 font-semibold">{t('Theme')}</h2>
                                    <p className="mt-0.5 mb-3 text-sm text-mute">
                                        {t('Your choice stays the same on every phone and computer you sign in on.')}
                                    </p>
                                    <ThemeChoice />
                                    <h2 className="mt-6 mb-3 font-semibold">{t('Panel color')}</h2>
                                    <ColorChoice named />
                                    <h2 className="mt-6 font-semibold">{t('Language')}</h2>
                                    <p className="mt-0.5 mb-3 text-sm text-mute">
                                        {t('Every page and message is shown in this language.')}
                                    </p>
                                    <LanguageSwitch />
                                </section>
                                <VersionCard />
                            </>
                        )}
                        {section === 'parents' && parents?.code && <ForParents parents={parents} />}
                        {section === 'password' && (
                            <>
                                <PhoneNumber user={user} hasPassword={hasPassword} smsOn={smsOn} waiting={newPhone} />
                                {email.on && !user.is_staff && hasPassword && (
                                    <EmailAddress user={user} confirmed={email.confirmed} />
                                )}
                                {!user.is_staff && <PasswordForm hasPassword={hasPassword} />}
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
                            </>
                        )}
                        {section === 'ai' && aiKeys && <AIKeys keys={aiKeys} names={aiNames ?? {}} />}
                        {section === 'data' && <YourData account={account} />}
                    </div>
                </div>
            </div>
        </AppLayout>
    );
}

/** Who the student is and what they study. */
function Summary({ user, icon, study }: { user: AuthUser; icon: string; study?: Study }) {
    return (
        <div className="card flex items-center gap-4 rounded-3xl p-5 lg:flex-col lg:gap-2 lg:text-center">
            <Avatar
                user={{ ...user, avatar_icon: icon === 'none' ? null : icon }}
                className="size-18 text-3xl lg:size-24 lg:text-4xl"
            />
            <div className="min-w-0">
                <p className="font-display text-2xl leading-tight font-bold break-words">
                    {user.name.trim() || t('Your name')}
                </p>
                {study?.track ? (
                    <p className="mt-0.5 text-sm text-mute">
                        {study.level ? `${shortName(say(study.level.name_en, study.level.name_bn))} · ` : ''}
                        {say(study.track.name_en, study.track.name_bn)}
                        {study.class_no ? ` ${t('· Class {0}', study.class_no)}` : ''}
                    </p>
                ) : (
                    <p className="mt-0.5 text-sm text-mute">{t('No group picked yet')}</p>
                )}
                {study?.pending && (
                    <p className="mt-2 rounded-lg bg-warn-soft px-2.5 py-1.5 text-sm text-warn">
                        {t('A change of class or group is waiting for an admin.')}
                    </p>
                )}
            </div>
        </div>
    );
}

/** The parts of the profile: a list beside the open part on a computer, and the first screen on a phone. */
function Sections({
    now,
    asked,
    parts,
}: {
    now: Section;
    asked: boolean;
    parts: (readonly [Section, IconName, string])[];
}) {
    const row =
        'flex min-h-13 items-center gap-3 px-4 font-semibold outline-none focus-visible:ring-2 focus-visible:ring-pri/40 lg:min-h-12 lg:rounded-xl';
    const links = parts.map(([key, icon, label]) => ({
        key: key as string,
        icon,
        label,
        href: `/profile?section=${key}`,
        on: key === now,
    }));
    links.splice(1, 0, {
        key: 'class',
        icon: 'book',
        label: t('Class and group'),
        href: '/profile/class',
        on: false,
    });

    return (
        <nav aria-label={t('Profile pages')} className="card divide-y divide-line rounded-3xl lg:divide-y-0 lg:p-2">
            {links.map((l) => (
                <Link
                    key={l.key}
                    href={l.href}
                    aria-current={l.on && asked ? 'page' : undefined}
                    className={`${row} ${l.on ? 'lg:bg-pri-soft lg:text-pri' : 'hover:text-pri'}`}
                >
                    <Icon name={l.icon} className="size-5 text-pri" />
                    {l.label}
                    <Icon name="chevron" className="ml-auto size-4 -rotate-90 text-mute lg:hidden" />
                </Link>
            ))}
        </nav>
    );
}

/** The number a student signs in with. While the site texts codes, a new one is saved after its code is typed in. */
function PhoneNumber({
    user,
    hasPassword,
    smsOn,
    waiting,
}: {
    user: AuthUser;
    hasPassword: boolean;
    smsOn: boolean;
    waiting: string;
}) {
    const [open, setOpen] = useState(false);
    const form = useForm({ phone: '', current_password: '' });
    const code = useForm({ code: '' });
    const local = (phone: string) => phone.replace(/^\+88/, '');

    return (
        <section className="card p-5 sm:p-6" aria-labelledby="number">
            <h1 id="number" className="text-2xl font-bold">
                {t('Mobile number')}
            </h1>
            <p className="mt-0.5 text-sm text-mute">
                {t('Your number is how you sign in and get back a forgotten password.')}
            </p>
            <p className="mt-4 text-lg font-semibold">
                {user.phone ? local(user.phone) : t('You have no number yet.')}
            </p>

            {waiting ? (
                <form
                    className="mt-4 max-w-sm space-y-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        code.put('/profile/phone', {
                            preserveScroll: true,
                            onSuccess: () => {
                                code.reset();
                                form.reset();
                                setOpen(false);
                            },
                        });
                    }}
                >
                    <p className="text-sm">{t('We sent a 6-digit code to {0}.', local(waiting))}</p>
                    <Field id="phone-code" label={t('Code from the SMS')} error={code.errors.code}>
                        <input
                            id="phone-code"
                            className="field tracking-widest"
                            inputMode="numeric"
                            autoComplete="one-time-code"
                            maxLength={6}
                            value={code.data.code}
                            onChange={(e) => code.setData('code', e.target.value)}
                        />
                    </Field>
                    <div className="flex flex-wrap gap-2">
                        <button className="btn-pri" disabled={code.processing || code.data.code.length !== 6}>
                            {t('Confirm number')}
                        </button>
                        <button
                            type="button"
                            className="btn-soft"
                            onClick={() => router.delete('/profile/phone', { preserveScroll: true })}
                        >
                            {t('Use another number')}
                        </button>
                    </div>
                </form>
            ) : open ? (
                <form
                    className="mt-4 max-w-sm space-y-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.post('/profile/phone', {
                            preserveScroll: true,
                            onSuccess: () => {
                                form.reset('current_password');
                                if (!smsOn) setOpen(false);
                            },
                        });
                    }}
                >
                    <Field id="new-phone" label={t('New mobile number')} error={form.errors.phone}>
                        <input
                            id="new-phone"
                            type="tel"
                            inputMode="tel"
                            autoComplete="tel"
                            className="field"
                            placeholder={t('01XXXXXXXXX')}
                            value={form.data.phone}
                            onChange={(e) => form.setData('phone', e.target.value)}
                        />
                    </Field>
                    {hasPassword && (
                        <Field id="phone-password" label={t('Your password')} error={form.errors.current_password}>
                            <input
                                id="phone-password"
                                type="password"
                                autoComplete="current-password"
                                className="field"
                                value={form.data.current_password}
                                onChange={(e) => form.setData('current_password', e.target.value)}
                            />
                        </Field>
                    )}
                    <div className="flex flex-wrap gap-2">
                        <button className="btn-pri" disabled={form.processing || !form.data.phone.trim()}>
                            {smsOn ? t('Send code') : t('Save number')}
                        </button>
                        <button type="button" className="btn-soft" onClick={() => setOpen(false)}>
                            {t('Cancel')}
                        </button>
                    </div>
                </form>
            ) : (
                <button type="button" className="btn-soft mt-3" onClick={() => setOpen(true)}>
                    <Icon name="phone" className="size-4" />
                    {user.phone ? t('Change number') : t('Add a number')}
                </button>
            )}
        </section>
    );
}

function EmailAddress({ user, confirmed }: { user: AuthUser; confirmed: boolean }) {
    const [open, setOpen] = useState(!user.email);
    const form = useForm({ email: user.email ?? '', current_password: '' });

    return (
        <section className="card p-5 sm:p-6" aria-labelledby="email-title">
            <h2 id="email-title" className="text-xl font-bold">
                {t('Email')}
            </h2>
            <p className="mt-0.5 text-sm text-mute">{t('If you forget your password, we send a link here.')}</p>
            {user.email && (
                <p className="mt-4 text-lg font-semibold break-all">
                    {user.email}{' '}
                    <span
                        className={`chip align-middle ${confirmed ? 'bg-ok-soft text-ok' : 'bg-warn-soft text-warn'}`}
                    >
                        {confirmed ? t('Confirmed') : t('Not confirmed yet')}
                    </span>
                </p>
            )}
            {user.email && !confirmed && (
                <p className="mt-1 text-sm text-mute">{t('Open the link in the email we sent you to confirm it.')}</p>
            )}
            {open ? (
                <form
                    className="mt-4 max-w-sm space-y-3"
                    onSubmit={(e) => {
                        e.preventDefault();
                        form.put('/profile/email', {
                            preserveScroll: true,
                            onSuccess: () => {
                                form.reset('current_password');
                                setOpen(false);
                            },
                        });
                    }}
                >
                    <Field id="new-email" label={t('Your email')} error={form.errors.email}>
                        <input
                            id="new-email"
                            type="email"
                            autoComplete="email"
                            className="field"
                            value={form.data.email}
                            onChange={(e) => form.setData('email', e.target.value)}
                        />
                    </Field>
                    <Field id="email-password" label={t('Your password')} error={form.errors.current_password}>
                        <input
                            id="email-password"
                            type="password"
                            autoComplete="current-password"
                            className="field"
                            value={form.data.current_password}
                            onChange={(e) => form.setData('current_password', e.target.value)}
                        />
                    </Field>
                    <button className="btn-pri" disabled={form.processing || !form.data.email.trim()}>
                        {t('Save and send the link')}
                    </button>
                </form>
            ) : (
                <div className="mt-3 flex flex-wrap gap-2">
                    {!confirmed && (
                        <button
                            type="button"
                            className="btn-soft"
                            onClick={() =>
                                router.post('/email/verification-notification', {}, { preserveScroll: true })
                            }
                        >
                            {t('Send a new link')}
                        </button>
                    )}
                    <button type="button" className="btn-soft" onClick={() => setOpen(true)}>
                        {t('Change email')}
                    </button>
                </div>
            )}
        </section>
    );
}

function PasswordForm({ hasPassword }: { hasPassword: boolean }) {
    const form = useForm({
        current_password: '',
        password: '',
        password_confirmation: '',
    });
    const boxes = [
        ...(hasPassword ? ([['current_password', t('Current password'), 'current-password']] as const) : []),
        ['password', t('New password'), 'new-password'],
        ['password_confirmation', t('New password again'), 'new-password'],
    ] as const;

    return (
        <form
            className="card p-5 sm:p-6"
            aria-labelledby="password-title"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/profile/password', {
                    preserveScroll: true,
                    onSuccess: () => form.reset(),
                    onError: () => form.reset('password', 'password_confirmation'),
                });
            }}
        >
            <h2 id="password-title" className="text-lg font-semibold">
                {hasPassword ? t('Change password') : t('Add a password')}
            </h2>
            <p className="mt-0.5 text-sm text-mute">
                {t('Use at least 8 characters. Changing it signs you out on your other devices.')}
            </p>
            <div className="mt-4 max-w-sm space-y-3">
                {boxes.map(([key, label, fill]) => (
                    <Field key={key} id={key} label={label} error={form.errors[key]}>
                        <input
                            id={key}
                            type="password"
                            autoComplete={fill}
                            className="field"
                            value={form.data[key]}
                            onChange={(e) => form.setData(key, e.target.value)}
                        />
                    </Field>
                ))}
                <button className="btn-pri" disabled={form.processing || !form.data.password}>
                    {t('Save password')}
                </button>
            </div>
        </form>
    );
}

function AIKeys({ keys, names }: { keys: AIKeyStatus; names: Record<string, string> }) {
    const services = useKeyServices();
    const on = services.filter((s) => keys[s.key]);
    // Groq and Gemini come last, because the site asks the others first.
    const last = ['groq', 'gemini'];
    const order = ['claude', ...Object.keys(names).filter((k) => k !== 'claude' && !last.includes(k)), ...last]
        .filter((k) => on.some((s) => s.key === k))
        .map((k) => names[k]);
    const unused = Object.keys(names).filter((key) => keys[key] && !services.some((s) => s.key === key));

    return (
        <section id="ai-keys" className="card p-5 sm:p-6" aria-labelledby="ai-keys-title">
            <div className="flex flex-wrap items-start justify-between gap-3">
                <h2 id="ai-keys-title" className="text-lg font-semibold">
                    {t('Your AI key')}
                </h2>
                <span className={`chip ${on.length ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}>
                    {on.length ? t('Your key is on') : t('No key yet')}
                </span>
            </div>
            {services.length === 0 ? (
                <p className="mt-1 text-sm text-mute">{t('AI keys are not in use right now.')}</p>
            ) : (
                <>
                    <p className="mt-1 text-sm text-mute">
                        {t(
                            'Every AI feature on your account runs on your key: the tutor, AI practice and tests, photo questions, answer marking and IELTS. It works for you only, and Prostuti sets no daily limit on it.',
                        )}
                        {services.length > 1 && ` ${t('One key is enough. Choose any of these.')}`}
                    </p>
                    <KeyAgeNote />
                    <div className="mt-4 grid gap-4">
                        {services.map((service) => (
                            <ServiceKey
                                key={service.key}
                                service={service}
                                saved={keys[service.key]}
                                open={services.length === 1}
                            />
                        ))}
                    </div>
                    {on.length > 1 && (
                        <p className="mt-3 text-sm text-mute">
                            {t('With more than one key, AI asks them in this order: {0}.', order.join(', '))}
                        </p>
                    )}
                </>
            )}
            {unused.map((key) => (
                <p key={key} className="mt-3 text-sm text-mute">
                    {t('Your saved {0} key ({1}) is not used now.', names[key], keys[key])}{' '}
                    <button
                        type="button"
                        className="text-bad underline"
                        onClick={() => router.delete(`/profile/ai-keys/${key}`, { preserveScroll: true })}
                    >
                        {t('Remove')}
                    </button>
                </p>
            ))}
            <p className="mt-4 text-xs text-mute">
                {t(
                    'Your key is stored encrypted and is never shown again, even to you. Prostuti sends it only to its own service, only for what you ask AI to do. You can remove it at any time.',
                )}{' '}
                <AskSupport className="inline-flex items-center gap-1 font-medium text-pri underline" />
            </p>
        </section>
    );
}

const keyLooks: Record<string, string> = { groq: 'gsk_…', gemini: 'AI…', claude: 'sk-ant-…' };

/** One AI service: the steps to get its key, and the box to save it in. */
function ServiceKey({ service, saved, open }: { service: KeyService; saved: string | null; open: boolean }) {
    const name = `${service.key}_key` as const;
    const form = useForm({ service: service.key, key: '' });
    const [testing, setTesting] = useState(false);
    const errors = usePage<{ errors: Record<string, string> }>().props.errors;
    const value = form.data.key;

    return (
        <form
            className="rounded-xl border border-line p-4"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/profile/ai-keys', {
                    preserveScroll: true,
                    onSuccess: () => form.reset(),
                });
            }}
        >
            <h3 className="flex flex-wrap items-center gap-2 font-semibold">
                {service.name} <PriceChip free={service.free} />
            </h3>
            {!service.free && (
                <p className="mt-1 text-sm text-warn">
                    {t('Each use costs money from your own {0} account.', service.name)}
                </p>
            )}
            <details className="mt-2" open={open && !saved}>
                <summary className="min-h-11 cursor-pointer py-2 text-sm font-medium text-pri">
                    {t('How to get a {0} key', service.name)}
                </summary>
                <AIKeySteps service={service} last={t('Paste the key in the box here and press Save.')} />
            </details>
            <div className="mt-3">
                <KeyField
                    id={`${service.key}-key`}
                    label={t('{0} API key', service.name)}
                    placeholder={keyLooks[service.key]}
                    saved={saved}
                    value={value}
                    error={(form.errors as Record<string, string>)[name] ?? errors[name]}
                    onChange={(v) => form.setData('key', v)}
                    onRemove={() =>
                        router.delete(`/profile/ai-keys/${service.key}`, {
                            preserveScroll: true,
                        })
                    }
                />
            </div>
            <div className="mt-3 flex flex-wrap items-center gap-2">
                <button className="btn-pri" disabled={form.processing || !value.trim()}>
                    <Icon name="key" className="size-4" />
                    {t('Save key')}
                </button>
                {saved && (
                    <button
                        type="button"
                        className="btn-soft"
                        disabled={testing || !!value}
                        onClick={() =>
                            router.post(
                                '/profile/ai-keys/test',
                                { service: service.key },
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
        <section className="card p-5 sm:p-6" aria-labelledby="parents-title">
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
                                onClick={() =>
                                    router.delete(`/guardians/${g.link_id}`, {
                                        preserveScroll: true,
                                    })
                                }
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
        <section id="your-data" className="card p-5 sm:p-6" aria-labelledby="your-data-title">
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
                                        {
                                            preserveScroll: true,
                                            onFinish: () => setConfirming(false),
                                        },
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
