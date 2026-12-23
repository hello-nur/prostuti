import LanguageSwitch from '@/components/LanguageSwitch';
import { VersionCard } from '@/components/VersionSwitch';
import { place } from '@/lang/places';
import { Link, router, useForm, usePage } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';
import { Field, shortName } from '@/components/ProfileParts';
import { say, t } from '@/lib/lang';
import Icon from '@/components/Icon';
import SubjectArt from '@/components/SubjectArt';
import AppLayout from '@/layouts/AppLayout';
import type { Level, SharedProps, Track } from '@/types';

interface TrackSubject {
    slug: string;
    icon: string | null;
    name_en: string;
    name_bn: string;
}

interface Details {
    institution: string | null;
    district: string | null;
    class_no: number | null;
    target_exam: string | null;
}

interface StudyChange {
    from_track: string;
    from_class_no: number | null;
    to_track: string;
    to_class_no: number | null;
    reason: string;
    status: 'pending' | 'approved' | 'rejected';
    review_note?: string | null;
}

interface StudyRules {
    free_limit: number;
    window_days: number;
    used: number;
    left: number;
    staff: boolean;
}

const focusRing = 'has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-pri/40';

export default function Class({
    picked,
    levels,
    openTracks,
    subjects,
    profile,
    studyChange,
    studyRules,
}: {
    /** The group the student picked, also when they study its new curriculum version. */
    picked: string;
    levels: Level[];
    openTracks: string[];
    subjects: Record<string, TrackSubject[]>;
    profile: Details;
    studyChange: StudyChange | null;
    studyRules: StudyRules;
}) {
    const user = usePage<SharedProps>().props.auth.user!;
    const levelOf = (slug: string) => levels.find((l) => l.tracks?.some((t) => t.slug === slug));
    const classNumbersForTrack = (slug: string) => {
        const level = levelOf(slug)?.slug;
        if (level === 'ssc') return [9, 10];
        if (level === 'hsc') return [11, 12];
        return [];
    };
    const form = useForm({
        track: picked,
        class_no: profile.class_no ? String(profile.class_no) : '',
        reason: '',
    });
    form.transform((data) => ({ ...data, class_no: data.class_no ? Number(data.class_no) : null }));

    const isOpen = (l: Level) => l.tracks?.some((t) => openTracks.includes(t.slug)) ?? false;
    const [tab, setTab] = useState(() => (levelOf(picked) ?? levels.find(isOpen) ?? levels[0])?.slug);
    const shown = levels.find((l) => l.slug === tab);
    const soon = levels.filter((l) => !isOpen(l) && l.slug !== levelOf(picked)?.slug);
    // A new curriculum version (such as ssc-science-2028) goes by the name of its group.
    const trackOf = (slug: string) =>
        levels.flatMap((l) => l.tracks ?? []).find((t) => t.slug === slug || t.slug === slug.replace(/-\d{4}$/, ''));
    const trackName = (slug: string) => say(trackOf(slug)?.name_en, trackOf(slug)?.name_bn) || slug;
    const chosenLevel = levelOf(form.data.track);
    const classOptions = classNumbersForTrack(form.data.track);
    const showClassField = classOptions.length > 0;
    const first = !picked;
    const pending = studyChange?.status === 'pending';
    const savedClass = profile.class_no ? String(profile.class_no) : '';
    // Filling in a blank class is saved straight away; any other class or group change waits for an admin.
    const studyChanged =
        !first && (form.data.track !== picked || (savedClass !== '' && form.data.class_no !== savedClass));
    // Staff change straight away; a student uses a free change, or sends a request once those are used up.
    const asStudent = studyChanged && !user.is_staff;
    const needsAdmin = asStudent && studyRules.left === 0;
    const [understood, setUnderstood] = useState(false);
    // The card shows the group the student studies now, never one an admin has not approved yet.
    const activeSlug = needsAdmin ? picked : form.data.track;
    const activeLevel = levelOf(activeSlug);
    const active = trackOf(activeSlug);
    const activeClassValue = needsAdmin ? savedClass : form.data.class_no;
    const activeClass = classNumbersForTrack(activeSlug).includes(Number(activeClassValue)) ? activeClassValue : '';
    const requestedClass = classOptions.includes(Number(form.data.class_no)) ? form.data.class_no : '';
    const requested = needsAdmin
        ? `${trackName(form.data.track)}${requestedClass ? ' ' + t('· Class {0}', requestedClass) : ''}`
        : '';

    return (
        <AppLayout title={first ? t('Welcome to Prostuti') : t('Class and group')}>
            <form
                className="mx-auto max-w-5xl"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put('/profile/class', {
                        onSuccess: (page) => {
                            if (page.component !== 'Profile/Class') return;
                            // Back to what the server saved, so a requested group is not left selected as if it were active.
                            const props = page.props as unknown as { picked: string; profile: Details };
                            const saved = {
                                track: props.picked,
                                class_no: props.profile.class_no ? String(props.profile.class_no) : '',
                                reason: '',
                            };
                            form.setData(saved);
                            form.setDefaults(saved);
                            setUnderstood(false);
                        },
                    });
                }}
            >
                {first && (
                    <div className="card mb-6 flex flex-wrap items-center justify-between gap-3 p-4">
                        <p className="font-semibold">{t('Choose your language')}</p>
                        <LanguageSwitch />
                    </div>
                )}
                {!first && (
                    <Link
                        href="/profile"
                        className="mb-1 inline-flex min-h-11 items-center gap-2 font-semibold text-pri"
                    >
                        <Icon name="arrow" className="size-5 rotate-180" />
                        {t('Profile')}
                    </Link>
                )}
                <header className="mb-6">
                    <h1 className="text-3xl font-bold tracking-tight text-balance">
                        {first ? t('Welcome to Prostuti!') : t('Class and group')}
                    </h1>
                    <p className="mt-1.5 text-mute">
                        {first
                            ? t('Pick what you are preparing for, and we will set up your subjects.')
                            : rulesText(studyRules)}
                    </p>
                    {first && !user.is_staff && (
                        <p className="mt-3 text-sm">
                            {t('Are you a parent, not a student?')}{' '}
                            <button
                                type="button"
                                className="font-semibold text-pri hover:underline"
                                onClick={() => router.post('/parent/account')}
                            >
                                {t('Follow my child instead')}
                            </button>
                        </p>
                    )}
                </header>

                {studyChange && (
                    <section
                        className={`card mb-6 border-l-4 p-4 ${
                            pending
                                ? 'border-l-warn'
                                : studyChange.status === 'approved'
                                  ? 'border-l-ok'
                                  : 'border-l-bad'
                        }`}
                        aria-labelledby="study-change-status"
                    >
                        <h2 id="study-change-status" className="font-semibold">
                            {t(
                                'Study change request · {0}',
                                studyChange.status === 'pending'
                                    ? t('Awaiting admin approval')
                                    : studyChange.status === 'approved'
                                      ? t('Approved')
                                      : t('Rejected'),
                            )}
                        </h2>
                        <p className="mt-1 text-sm text-mute">
                            {trackName(studyChange.from_track)}
                            {studyChange.from_class_no ? ' ' + t('· Class {0}', studyChange.from_class_no) : ''} →{' '}
                            {trackName(studyChange.to_track)}
                            {studyChange.to_class_no ? ' ' + t('· Class {0}', studyChange.to_class_no) : ''}
                        </p>
                        <p className="mt-2 text-sm">{studyChange.reason}</p>
                        {studyChange.review_note && (
                            <p className="mt-2 text-sm text-mute">{t('Admin note: {0}', studyChange.review_note)}</p>
                        )}
                        {pending && (
                            <div className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-2">
                                <p className="text-sm text-warn">
                                    {t('Your current class and subjects stay active until the request is approved.')}
                                </p>
                                <button
                                    type="button"
                                    className="btn-soft py-1.5"
                                    onClick={() => router.delete('/profile/study-change', { preserveScroll: true })}
                                >
                                    {t('Cancel request')}
                                </button>
                            </div>
                        )}
                    </section>
                )}

                <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_330px] lg:items-start">
                    <div className="min-w-0 space-y-6">
                        <section className="card overflow-hidden" aria-labelledby="preparing">
                            <div className="border-b border-line p-5 pb-0 sm:p-6 sm:pb-0">
                                <h2 id="preparing" className="text-lg font-semibold">
                                    {t('I am preparing for')}
                                </h2>
                                <p className="mt-0.5 text-sm text-mute">
                                    {t('Your group decides your subjects and mock tests.')}
                                </p>
                                <div
                                    className="mt-4 grid grid-cols-2 gap-2 pb-5 sm:grid-cols-3 sm:pb-6"
                                    role="tablist"
                                    aria-label={t('Level')}
                                >
                                    {levels
                                        .filter((l) => isOpen(l) || l.slug === chosenLevel?.slug)
                                        .map((l) => {
                                            const on = l.slug === tab;
                                            const holds = chosenLevel?.slug === l.slug;
                                            return (
                                                <button
                                                    key={l.slug}
                                                    type="button"
                                                    role="tab"
                                                    aria-selected={on}
                                                    onClick={() => setTab(l.slug)}
                                                    disabled={pending}
                                                    className={`flex min-h-14 flex-col justify-center rounded-xl border px-3 py-2 text-left outline-none transition-colors focus-visible:ring-2 focus-visible:ring-pri/40 ${
                                                        on
                                                            ? 'border-pri bg-pri-soft text-pri'
                                                            : 'border-line hover:border-pri/60'
                                                    }`}
                                                >
                                                    <span className="flex items-center gap-1.5 font-semibold leading-tight">
                                                        {shortName(say(l.name_en, l.name_bn))}
                                                        {holds && (
                                                            <>
                                                                <span
                                                                    className="size-2 rounded-full bg-pri"
                                                                    aria-hidden="true"
                                                                />
                                                                <span className="sr-only">{t('(your group)')}</span>
                                                            </>
                                                        )}
                                                    </span>
                                                </button>
                                            );
                                        })}
                                </div>
                                {soon.length > 0 && (
                                    <p className="pb-5 text-sm text-mute">
                                        {t(
                                            'Coming soon: {0}',
                                            soon.map((l) => shortName(say(l.name_en, l.name_bn))).join(', '),
                                        )}
                                    </p>
                                )}
                            </div>

                            <div className="border-t border-line p-5 sm:p-6" role="tabpanel">
                                {shown && <p className="mb-3 text-sm text-mute">{say(shown.name_en, shown.name_bn)}</p>}
                                <div className="grid gap-3 sm:grid-cols-2">
                                    {shown?.tracks?.map((t) => (
                                        <TrackOption
                                            key={t.slug}
                                            track={t}
                                            subjects={subjects[t.slug] ?? []}
                                            open={openTracks.includes(t.slug)}
                                            checked={form.data.track === t.slug}
                                            disabled={pending}
                                            onPick={() =>
                                                form.setData({
                                                    ...form.data,
                                                    track: t.slug,
                                                    class_no: classNumbersForTrack(t.slug).includes(
                                                        Number(form.data.class_no),
                                                    )
                                                        ? form.data.class_no
                                                        : '',
                                                })
                                            }
                                        />
                                    ))}
                                </div>
                                {form.errors.track && <p className="mt-3 text-sm text-bad">{form.errors.track}</p>}
                            </div>

                            <div className="grid gap-x-4 gap-y-5 border-t border-line p-5 empty:hidden sm:grid-cols-2 sm:p-6">
                                {showClassField && (
                                    <Field id="class_no" label={t('Class')} optional error={form.errors.class_no}>
                                        <select
                                            id="class_no"
                                            className="field"
                                            disabled={pending}
                                            value={form.data.class_no}
                                            onChange={(e) => form.setData('class_no', e.target.value)}
                                        >
                                            <option value="">{t('Choose…')}</option>
                                            {classOptions.map((n) => (
                                                <option key={n} value={n}>
                                                    {t('Class {0}', n)}
                                                </option>
                                            ))}
                                        </select>
                                    </Field>
                                )}
                                {needsAdmin && !pending && (
                                    <Field
                                        id="reason"
                                        label={t('Why do you need this change?')}
                                        error={form.errors.reason}
                                        wide
                                    >
                                        <textarea
                                            id="reason"
                                            className="field min-h-24"
                                            maxLength={1000}
                                            required
                                            value={form.data.reason}
                                            onChange={(e) => form.setData('reason', e.target.value)}
                                            placeholder={t(
                                                'Tell the admin why your class or study group should change.',
                                            )}
                                        />
                                    </Field>
                                )}
                            </div>
                        </section>

                        {(chosenLevel || !first) && <VersionCard level={chosenLevel?.slug} />}

                        {asStudent && !pending && (
                            <ChangeNotice
                                to={
                                    requested ||
                                    `${trackName(form.data.track)}${requestedClass ? ' ' + t('· Class {0}', requestedClass) : ''}`
                                }
                                rules={studyRules}
                                understood={understood}
                                onUnderstood={setUnderstood}
                            />
                        )}
                    </div>

                    <aside className="lg:sticky lg:top-20">
                        <StudyCard
                            name={user.name}
                            level={activeLevel}
                            track={active}
                            subjects={active ? (subjects[active.slug] ?? []) : []}
                            requested={requested}
                            details={[
                                activeClass ? t('Class {0}', activeClass) : '',
                                profile.target_exam ?? '',
                                profile.institution ?? '',
                                profile.district ? place(profile.district) : '',
                            ].filter(Boolean)}
                        >
                            <button
                                className="btn-pri w-full py-3 text-base"
                                disabled={
                                    form.processing ||
                                    !form.data.track ||
                                    (asStudent && !understood) ||
                                    (!first && !form.isDirty)
                                }
                            >
                                {first
                                    ? t('Save and start')
                                    : needsAdmin
                                      ? t('Send request to admin')
                                      : asStudent
                                        ? t('Change my group')
                                        : t('Save class')}
                            </button>
                            <p className="mt-2 text-center text-xs text-mute" aria-live="polite">
                                {form.processing
                                    ? t('Saving…')
                                    : asStudent && !understood
                                      ? t('Read what changes, then tick the box')
                                      : form.recentlySuccessful
                                        ? t('Saved')
                                        : form.isDirty
                                          ? t('You have unsaved changes')
                                          : first
                                            ? t('Pick a group to continue')
                                            : t('Everything is saved')}
                            </p>
                        </StudyCard>
                    </aside>
                </div>
            </form>
        </AppLayout>
    );
}

// How the free-change period reads in a sentence: "a year", "in 180 days", or nothing when changes never reset.
const windowText = (days: number) => (days === 0 ? '' : days === 365 ? t('a year') : t('in {0} days', days));
const sinceText = (days: number) =>
    days === 0 ? '' : days === 365 ? t('this past year') : t('in the last {0} days', days);

function rulesText(rules: StudyRules) {
    if (rules.staff) return t('Staff accounts change their group straight away, with no approval.');
    if (rules.free_limit === 0)
        return t('Each change of class or study group is checked by an admin first. Other details save straight away.');
    return t(
        'You can change your class or study group yourself {0} {1} ({2} left). After that an admin approves each change.',
        rules.free_limit === 1 ? t('once') : t('{0} times', rules.free_limit),
        windowText(rules.window_days),
        rules.left,
    );
}

// ChangeNotice tells a student, before they switch group, what stays with their account and what follows the new group.
function ChangeNotice({
    to,
    rules,
    understood,
    onUnderstood,
}: {
    to: string;
    rules: StudyRules;
    understood: boolean;
    onUnderstood: (on: boolean) => void;
}) {
    const free = rules.left > 0;

    return (
        <section className="card border-l-4 border-l-warn p-5 sm:p-6" aria-labelledby="change-notice">
            <h2 id="change-notice" className="text-lg font-semibold">
                {t('Before you change to {0}', to)}
            </h2>
            <p className="mt-1 text-sm">
                {free
                    ? t(
                          'This uses 1 of your {0} free changes. {1} will be left after this.',
                          rules.free_limit,
                          rules.left - 1,
                      )
                    : t(
                          'You have used all {0} free changes {1}, so an admin must approve this one. Until then nothing changes.',
                          rules.free_limit,
                          sinceText(rules.window_days),
                      )}
            </p>
            <div className="mt-4 grid gap-4 sm:grid-cols-2">
                <div>
                    <h3 className="text-sm font-semibold text-ok">{t('Nothing is deleted')}</h3>
                    <ul className="mt-1.5 list-disc space-y-1 pl-5 text-sm">
                        <li>{t('Your XP, streak and badges')}</li>
                        <li>{t('Every test you took, with your answers')}</li>
                        <li>{t('Your mistakes list and saved questions')}</li>
                        <li>{t('Progress in subjects both groups share, such as Bangla, English and ICT')}</li>
                        <li>{t('Your school, friends and classes')}</li>
                    </ul>
                </div>
                <div>
                    <h3 className="text-sm font-semibold text-warn">{t('What changes')}</h3>
                    <ul className="mt-1.5 list-disc space-y-1 pl-5 text-sm">
                        <li>{t('Your subjects, mock tests and exam routine follow the new group')}</li>
                        <li>{t("Daily Dose uses the new subjects from tomorrow; today's stays as it is")}</li>
                        <li>{t('You are ranked with the new group; your weekly league moves next week')}</li>
                        <li>
                            {t(
                                "Progress in the old group's own subjects is hidden, not lost. It comes back if you switch back",
                            )}
                        </li>
                    </ul>
                </div>
            </div>
            <label className="mt-4 flex items-start gap-2 text-sm font-medium">
                <input
                    type="checkbox"
                    className="mt-0.5 size-4"
                    checked={understood}
                    onChange={(e) => onUnderstood(e.target.checked)}
                />
                {t('I understand what changes')}
            </label>
        </section>
    );
}

/** An answer bubble, as on an OMR sheet: empty until the student fills it in. */
function Bubble({ filled }: { filled: boolean }) {
    return (
        <span
            className={`grid size-6 shrink-0 place-items-center rounded-full border-2 transition-[background-color,border-color,transform] duration-200 ease-out ${
                filled ? 'scale-105 border-pri bg-pri text-pri-ink' : 'border-mute/50'
            }`}
            aria-hidden="true"
        >
            {filled && (
                <svg viewBox="0 0 24 24" className="size-3.5" fill="none" stroke="currentColor" strokeWidth={3.5}>
                    <path d="m5 12.5 4.5 4.5L19 7.5" strokeLinecap="round" strokeLinejoin="round" />
                </svg>
            )}
        </span>
    );
}

function TrackOption({
    track,
    subjects,
    open,
    checked,
    disabled,
    onPick,
}: {
    track: Track;
    subjects: TrackSubject[];
    open: boolean;
    checked: boolean;
    disabled: boolean;
    onPick: () => void;
}) {
    const preview = subjects.slice(0, 3);

    return (
        <label
            className={`group relative flex items-center gap-3 rounded-2xl border p-3.5 transition-colors ${focusRing} ${
                checked
                    ? 'border-pri bg-pri-soft'
                    : open
                      ? 'cursor-pointer border-line bg-card hover:border-pri/60'
                      : 'cursor-not-allowed border-dashed border-line'
            }`}
        >
            <input
                type="radio"
                name="track"
                value={track.slug}
                disabled={!open || disabled}
                checked={checked}
                onChange={onPick}
                className={`absolute inset-0 size-full appearance-none rounded-2xl opacity-0 ${open && !disabled ? 'cursor-pointer' : 'cursor-not-allowed'}`}
            />
            <Bubble filled={checked} />
            <span className={`min-w-0 flex-1 ${open ? '' : 'opacity-60'}`}>
                <span className="block font-semibold leading-snug">{say(track.name_en, track.name_bn)}</span>
                <span className="mt-1 block text-xs text-mute">
                    {open ? t('{0} subjects', subjects.length) : t('Questions coming soon')}
                </span>
            </span>
            {open && preview.length > 0 && (
                <span className="flex shrink-0 -space-x-1.5" aria-hidden="true">
                    {preview.map((s) => (
                        <span key={s.slug} className="size-9 rounded-full">
                            <SubjectArt slug={s.slug} icon={s.icon} className="size-full" />
                        </span>
                    ))}
                </span>
            )}
        </label>
    );
}

/** The live summary beside the form, styled after the admit card on the app's home screen. */
function StudyCard({
    name,
    level,
    track,
    subjects,
    requested,
    details,
    children,
}: {
    name: string;
    level?: Level;
    track?: Track;
    subjects: TrackSubject[];
    requested: string;
    details: string[];
    children: ReactNode;
}) {
    const filled = [1, 6, 8, 13];

    return (
        <div className="card overflow-hidden">
            <div className="relative bg-pri px-5 pt-5 pb-14 text-pri-ink">
                <div className="absolute top-4 right-4 grid grid-cols-8 gap-1" aria-hidden="true">
                    {Array.from({ length: 16 }, (_, i) => (
                        <span
                            key={i}
                            className={`size-2.5 rounded-full border border-current/50 ${filled.includes(i) ? 'bg-current/80' : ''}`}
                        />
                    ))}
                </div>
                <p className="text-sm font-medium opacity-80">{t('Prostuti')}</p>
            </div>
            <div className="relative -mt-10 px-5 pb-5">
                <span className="grid size-16 place-items-center rounded-full border-4 border-card bg-pri-soft text-2xl font-bold text-pri">
                    {(name.trim() || '?').slice(0, 1).toUpperCase()}
                </span>
                <p className="mt-2 truncate text-xl font-bold">{name.trim() || t('Your name')}</p>
                {track && level ? (
                    <p className="mt-0.5 text-sm">
                        <span className="font-medium">
                            {shortName(say(level.name_en, level.name_bn))} · {say(track.name_en, track.name_bn)}
                        </span>
                    </p>
                ) : (
                    <p className="mt-0.5 text-sm text-mute">{t('No group picked yet')}</p>
                )}
                {details.length > 0 && <p className="mt-2 text-sm text-mute">{details.join(' · ')}</p>}
                {requested && (
                    <p className="mt-2 rounded-lg bg-warn-soft px-2.5 py-1.5 text-sm text-warn">
                        {t('Requested: {0}. Your subjects change only after an admin approves it.', requested)}
                    </p>
                )}

                {subjects.length > 0 && (
                    <div className="mt-4 border-t border-line pt-4">
                        <p className="mb-2 text-sm font-medium">{t('Your subjects')}</p>
                        <ul className="grid grid-cols-4 gap-1.5">
                            {subjects.slice(0, 8).map((s) => (
                                <li key={s.slug} title={say(s.name_en, s.name_bn)} className="text-center">
                                    <SubjectArt slug={s.slug} icon={s.icon} className="mx-auto aspect-4/3 w-full" />
                                    <span className="mt-0.5 block truncate text-[11px] leading-tight text-mute">
                                        {shortName(say(s.name_en, s.name_bn))}
                                    </span>
                                </li>
                            ))}
                        </ul>
                        {subjects.length > 8 && (
                            <p className="mt-1.5 text-xs text-mute">{t('and {0} more', subjects.length - 8)}</p>
                        )}
                    </div>
                )}

                <div className="mt-5">{children}</div>
            </div>
        </div>
    );
}
