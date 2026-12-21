import { Link, router, useForm, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useState } from 'react';
import AIKeySteps from '@/components/AIKeySteps';
import Icon from '@/components/Icon';
import SchoolPicker from '@/components/SchoolPicker';
import SubjectArt from '@/components/SubjectArt';
import AppLayout from '@/layouts/AppLayout';
import type { EarnedBadge, Level, SharedProps, Track } from '@/types';

type SchoolChoice = { id: number; name_en: string; name_bn: string; district: string; eiin: string | null };

interface TrackSubject {
    slug: string;
    icon: string | null;
    name_en: string;
    name_bn: string;
}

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

interface StudyChange {
    from_track: string;
    from_class_no: number | null;
    to_track: string;
    to_class_no: number | null;
    reason: string;
    status: 'pending' | 'approved' | 'rejected';
    review_note?: string | null;
}

/** Which AI keys are saved: each is the key's last four characters, or null. The keys themselves never reach the page. */
interface AIKeyStatus {
    groq: string | null;
    gemini: string | null;
}

interface StudyRules {
    free_limit: number;
    window_days: number;
    used: number;
    left: number;
    staff: boolean;
}

const focusRing = 'has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-pri/40';

export default function Edit({
    levels,
    openTracks,
    subjects,
    districts,
    profile,
    hasPassword,
    account,
    badges,
    school,
    studyChange,
    studyRules,
    aiKeys,
}: {
    levels: Level[];
    openTracks: string[];
    subjects: Record<string, TrackSubject[]>;
    districts: string[];
    hasPassword: boolean;
    profile: Profile;
    account: Account;
    badges: EarnedBadge[];
    school: SchoolChoice | null;
    studyChange: StudyChange | null;
    studyRules: StudyRules;
    aiKeys?: AIKeyStatus;
}) {
    const user = usePage<SharedProps>().props.auth.user!;
    const form = useForm({
        name: user.name,
        track: user.track,
        class_no: profile.class_no ? String(profile.class_no) : '',
        target_exam: profile.target_exam ?? '',
        institution: profile.institution ?? '',
        district: profile.district ?? '',
        guardian_phone: profile.guardian_phone ?? '',
        reason: '',
    });
    form.transform((data) => ({
        ...data,
        class_no: data.class_no ? Number(data.class_no) : null,
        target_exam: data.target_exam || null,
        institution: data.institution || null,
        district: data.district || null,
        guardian_phone: data.guardian_phone || null,
    }));

    const levelOf = (slug: string) => levels.find((l) => l.tracks?.some((t) => t.slug === slug));
    const isOpen = (l: Level) => l.tracks?.some((t) => openTracks.includes(t.slug)) ?? false;
    const [tab, setTab] = useState(() => (levelOf(user.track) ?? levels.find(isOpen) ?? levels[0])?.slug);
    const shown = levels.find((l) => l.slug === tab);
    const trackOf = (slug: string) => levels.flatMap((l) => l.tracks ?? []).find((t) => t.slug === slug);
    const trackName = (slug: string) => trackOf(slug)?.name_en ?? slug;
    const chosenLevel = levelOf(form.data.track);
    const first = !user.track;
    const pending = studyChange?.status === 'pending';
    const savedClass = profile.class_no ? String(profile.class_no) : '';
    // Filling in a blank class is saved straight away; any other class or group change waits for an admin.
    const studyChanged =
        !first && (form.data.track !== user.track || (savedClass !== '' && form.data.class_no !== savedClass));
    // Staff change straight away; a student uses a free change, or sends a request once those are used up.
    const asStudent = studyChanged && !user.is_staff;
    const needsAdmin = asStudent && studyRules.left === 0;
    const [understood, setUnderstood] = useState(false);
    // The card shows the group the student studies now, never one an admin has not approved yet.
    const activeSlug = needsAdmin ? user.track : form.data.track;
    const activeLevel = levelOf(activeSlug);
    const active = trackOf(activeSlug);
    const activeClass = needsAdmin ? savedClass : form.data.class_no;
    const requested = needsAdmin
        ? `${trackName(form.data.track)}${form.data.class_no ? ` · Class ${form.data.class_no}` : ''}`
        : '';

    return (
        <AppLayout title="Your profile">
            <form
                className="mx-auto max-w-5xl"
                onSubmit={(e) => {
                    e.preventDefault();
                    const submitted = form.data;
                    form.put('/profile', {
                        onSuccess: (page) => {
                            if (page.component !== 'Profile/Edit') return;
                            // Back to what the server saved, so a requested group is not left selected as if it were active.
                            const props = page.props as unknown as SharedProps & { profile: Profile };
                            const saved = {
                                track: props.auth.user?.track ?? '',
                                class_no: props.profile.class_no ? String(props.profile.class_no) : '',
                                reason: '',
                            };
                            form.setData((data) => ({ ...data, ...saved }));
                            form.setDefaults({ ...submitted, ...saved });
                            setUnderstood(false);
                        },
                    });
                }}
            >
                <header className="mb-6">
                    <h1 className="text-3xl font-bold tracking-tight text-balance">
                        {first ? 'Welcome to Prostuti!' : 'Your profile'}
                    </h1>
                    <p className="mt-1.5 text-mute">
                        {first
                            ? 'Pick what you are preparing for, and we will set up your subjects.'
                            : rulesText(studyRules)}
                    </p>
                </header>
                {!first && (
                    <section className="card mb-6 p-4" aria-labelledby="school">
                        <h2 id="school" className="font-semibold">
                            My school · আমার স্কুল
                        </h2>
                        <SchoolPicker current={school} />
                    </section>
                )}
                {badges.length > 0 && (
                    <section className="card mb-6 p-4" aria-labelledby="badges">
                        <h2 id="badges" className="font-semibold">
                            Badges · ব্যাজ
                        </h2>
                        <ul className="mt-2 flex flex-wrap gap-2">
                            {badges.map((b) => (
                                <li
                                    key={b.badge_id}
                                    className="rounded-full bg-pri-soft px-3 py-1 text-sm"
                                    title={b.badge?.description_en ?? ''}
                                >
                                    {b.badge?.icon} {b.badge?.name_en} · {b.badge?.name_bn}
                                </li>
                            ))}
                        </ul>
                    </section>
                )}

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
                            Study change request ·{' '}
                            {studyChange.status === 'pending'
                                ? 'Awaiting admin approval'
                                : studyChange.status === 'approved'
                                  ? 'Approved'
                                  : 'Rejected'}
                        </h2>
                        <p className="mt-1 text-sm text-mute">
                            {trackName(studyChange.from_track)}
                            {studyChange.from_class_no ? ` · Class ${studyChange.from_class_no}` : ''} →{' '}
                            {trackName(studyChange.to_track)}
                            {studyChange.to_class_no ? ` · Class ${studyChange.to_class_no}` : ''}
                        </p>
                        <p className="mt-2 text-sm">{studyChange.reason}</p>
                        {studyChange.review_note && (
                            <p className="mt-2 text-sm text-mute">Admin note: {studyChange.review_note}</p>
                        )}
                        {pending && (
                            <div className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-2">
                                <p className="text-sm text-warn">
                                    Your current class and subjects stay active until the request is approved. · অনুমোদন
                                    না হওয়া পর্যন্ত বর্তমান বিষয়গুলোই চালু থাকবে।
                                </p>
                                <button
                                    type="button"
                                    className="btn-soft py-1.5"
                                    onClick={() => router.delete('/profile/study-change', { preserveScroll: true })}
                                >
                                    Cancel request · অনুরোধ বাতিল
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
                                    I am preparing for
                                </h2>
                                <p className="mt-0.5 text-sm text-mute">
                                    Your group decides your subjects and mock tests.
                                </p>
                                <div
                                    className="-mx-5 mt-4 flex gap-1 overflow-x-auto px-5 sm:-mx-6 sm:px-6"
                                    role="tablist"
                                >
                                    {levels.map((l) => {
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
                                                className={`relative flex shrink-0 items-center gap-2 rounded-t-xl px-3.5 pt-2 pb-2.5 text-sm font-medium outline-none transition-colors focus-visible:ring-2 focus-visible:ring-pri/40 ${
                                                    on ? 'text-pri' : 'text-mute hover:text-ink'
                                                }`}
                                            >
                                                {holds && (
                                                    <>
                                                        <span
                                                            className="size-2 rounded-full bg-pri"
                                                            aria-hidden="true"
                                                        />
                                                        <span className="sr-only">Your group:</span>
                                                    </>
                                                )}
                                                <span className="leading-tight">
                                                    {shortName(l.name_en)}
                                                    {!isOpen(l) && (
                                                        <span className="ml-1.5 text-xs font-normal text-warn">
                                                            soon
                                                        </span>
                                                    )}
                                                </span>
                                                {on && (
                                                    <span className="absolute inset-x-2 bottom-0 h-0.5 rounded-full bg-pri" />
                                                )}
                                            </button>
                                        );
                                    })}
                                </div>
                            </div>

                            <div className="p-5 sm:p-6" role="tabpanel">
                                {shown && (
                                    <p className="mb-3 text-sm text-mute">
                                        {shown.name_en} · {shown.name_bn}
                                    </p>
                                )}
                                <div className="grid gap-3 sm:grid-cols-2">
                                    {shown?.tracks?.map((t) => (
                                        <TrackOption
                                            key={t.slug}
                                            track={t}
                                            subjects={subjects[t.slug] ?? []}
                                            open={openTracks.includes(t.slug)}
                                            checked={form.data.track === t.slug}
                                            disabled={pending}
                                            onPick={() => form.setData('track', t.slug)}
                                        />
                                    ))}
                                </div>
                                {form.errors.track && <p className="mt-3 text-sm text-bad">{form.errors.track}</p>}
                            </div>
                        </section>

                        {asStudent && !pending && (
                            <ChangeNotice
                                to={
                                    requested ||
                                    `${trackName(form.data.track)}${form.data.class_no ? ` · Class ${form.data.class_no}` : ''}`
                                }
                                rules={studyRules}
                                understood={understood}
                                onUnderstood={setUnderstood}
                            />
                        )}

                        <section className="card p-5 sm:p-6" aria-labelledby="about">
                            <h2 id="about" className="text-lg font-semibold">
                                About you
                            </h2>
                            <p className="mt-0.5 text-sm text-mute">
                                Only your name is needed. Your district puts you on the district leaderboards.
                            </p>
                            <div className="mt-5 grid gap-x-4 gap-y-5 sm:grid-cols-2">
                                <Field id="name" label="Your name" error={form.errors.name} wide>
                                    <input
                                        id="name"
                                        className="field"
                                        autoComplete="name"
                                        value={form.data.name}
                                        onChange={(e) => form.setData('name', e.target.value)}
                                    />
                                </Field>
                                <Field id="class_no" label="Class" optional error={form.errors.class_no}>
                                    <select
                                        id="class_no"
                                        className="field"
                                        disabled={pending}
                                        value={form.data.class_no}
                                        onChange={(e) => form.setData('class_no', e.target.value)}
                                    >
                                        <option value="">Choose…</option>
                                        {Array.from({ length: 12 }, (_, i) => i + 1).map((n) => (
                                            <option key={n} value={n}>
                                                Class {n}
                                            </option>
                                        ))}
                                    </select>
                                </Field>
                                {needsAdmin && !pending && (
                                    <Field
                                        id="reason"
                                        label="Why do you need this change?"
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
                                            placeholder="Tell the admin why your class or study group should change."
                                        />
                                    </Field>
                                )}
                                <Field id="target_exam" label="Target exam" optional error={form.errors.target_exam}>
                                    <input
                                        id="target_exam"
                                        className="field"
                                        placeholder="SSC 2027, DU admission, 46th BCS…"
                                        value={form.data.target_exam}
                                        onChange={(e) => form.setData('target_exam', e.target.value)}
                                    />
                                </Field>
                                <Field
                                    id="institution"
                                    label="School or college"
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
                                <Field id="district" label="District" optional error={form.errors.district}>
                                    <select
                                        id="district"
                                        className="field"
                                        value={form.data.district}
                                        onChange={(e) => form.setData('district', e.target.value)}
                                    >
                                        <option value="">Choose…</option>
                                        {districts.map((d) => (
                                            <option key={d}>{d}</option>
                                        ))}
                                    </select>
                                </Field>
                                <Field
                                    id="guardian_phone"
                                    label="Guardian's mobile"
                                    optional
                                    error={form.errors.guardian_phone}
                                >
                                    <input
                                        id="guardian_phone"
                                        type="tel"
                                        inputMode="tel"
                                        autoComplete="off"
                                        className="field"
                                        placeholder="01XXXXXXXXX"
                                        value={form.data.guardian_phone}
                                        onChange={(e) => form.setData('guardian_phone', e.target.value)}
                                    />
                                </Field>
                            </div>
                        </section>
                    </div>

                    <aside className="space-y-4 lg:sticky lg:top-20">
                        <StudyCard
                            name={form.data.name}
                            level={activeLevel}
                            track={active}
                            subjects={active ? (subjects[active.slug] ?? []) : []}
                            requested={requested}
                            details={[
                                activeClass ? `Class ${activeClass}` : '',
                                form.data.target_exam,
                                form.data.institution,
                                form.data.district,
                            ].filter(Boolean)}
                        >
                            <button
                                className="btn-pri w-full py-3 text-base"
                                disabled={form.processing || !form.data.track || (asStudent && !understood)}
                            >
                                {first
                                    ? 'Save and start'
                                    : needsAdmin
                                      ? 'Send request to admin'
                                      : asStudent
                                        ? 'Change my group'
                                        : 'Save changes'}
                            </button>
                            <p className="mt-2 text-center text-xs text-mute" aria-live="polite">
                                {form.processing
                                    ? 'Saving…'
                                    : asStudent && !understood
                                      ? 'Read what changes, then tick the box'
                                      : form.recentlySuccessful
                                        ? 'Saved'
                                        : form.isDirty
                                          ? 'You have unsaved changes'
                                          : first
                                            ? 'Pick a group to continue'
                                            : 'Everything is saved'}
                            </p>
                        </StudyCard>

                        {user.is_staff && (
                            <div className="card p-4 text-sm">
                                <p className="font-medium">Staff account</p>
                                <p className="mt-1 text-mute">
                                    You only need a group here to try the student pages. Two-factor sign-in is{' '}
                                    {user.has_two_factor ? 'on' : 'off'}.
                                </p>
                                <div className="mt-3 flex flex-wrap gap-2">
                                    <Link href="/two-factor" className="btn-soft py-1.5">
                                        <Icon name="shield" className="size-4" />
                                        {user.has_two_factor ? 'Two-factor' : 'Set up two-factor'}
                                    </Link>
                                    <Link href="/password" className="btn-soft py-1.5">
                                        <Icon name="key" className="size-4" />
                                        {hasPassword ? 'Password' : 'Add a password'}
                                    </Link>
                                </div>
                            </div>
                        )}
                    </aside>
                </div>
            </form>
            {!first && aiKeys && <AIKeys keys={aiKeys} />}
            {!first && <YourData account={account} />}
        </AppLayout>
    );
}

// How the free-change period reads in a sentence: "a year", "in 180 days", or nothing when changes never reset.
const windowText = (days: number) => (days === 0 ? '' : days === 365 ? ' a year' : ` in ${days} days`);
const sinceText = (days: number) => (days === 0 ? '' : days === 365 ? ' this past year' : ` in the last ${days} days`);

function rulesText(rules: StudyRules) {
    if (rules.staff) return 'Staff accounts change their group straight away, with no approval.';
    if (rules.free_limit === 0)
        return 'Each change of class or study group is checked by an admin first. Other details save straight away.';
    return `You can change your class or study group yourself ${rules.free_limit === 1 ? 'once' : `${rules.free_limit} times`}${windowText(rules.window_days)} (${rules.left} left). After that an admin approves each change.`;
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
                Before you change to {to} · পরিবর্তনের আগে জেনে নাও
            </h2>
            <p className="mt-1 text-sm">
                {free
                    ? `This uses 1 of your ${rules.free_limit} free changes. ${rules.left - 1} will be left after this. · এটি তোমার একটি ফ্রি পরিবর্তন খরচ করবে।`
                    : `You have used all ${rules.free_limit} free changes${sinceText(rules.window_days)}, so an admin must approve this one. Until then nothing changes. · তোমার ফ্রি পরিবর্তন শেষ, তাই অ্যাডমিনের অনুমোদন লাগবে।`}
            </p>
            <div className="mt-4 grid gap-4 sm:grid-cols-2">
                <div>
                    <h3 className="text-sm font-semibold text-ok">Nothing is deleted · কিছুই মুছে যাবে না</h3>
                    <ul className="mt-1.5 list-disc space-y-1 pl-5 text-sm">
                        <li>Your XP, streak and badges</li>
                        <li>Every test you took, with your answers</li>
                        <li>Your mistakes list and saved questions</li>
                        <li>Progress in subjects both groups share, such as Bangla, English and ICT</li>
                        <li>Your school, friends and classes</li>
                    </ul>
                </div>
                <div>
                    <h3 className="text-sm font-semibold text-warn">What changes · যা বদলাবে</h3>
                    <ul className="mt-1.5 list-disc space-y-1 pl-5 text-sm">
                        <li>Your subjects, mock tests and exam routine follow the new group</li>
                        <li>Daily Dose uses the new subjects from tomorrow; today's stays as it is</li>
                        <li>You are ranked with the new group; your weekly league moves next week</li>
                        <li>
                            Progress in the old group's own subjects is hidden, not lost. It comes back if you switch
                            back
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
                I understand what changes · আমি বুঝেছি
            </label>
        </section>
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
                        Your AI key (free) · তোমার AI কী
                    </h2>
                    <p className="mt-1 text-sm text-mute">
                        Add your own free Groq or Google Gemini key and the{' '}
                        <Link href="/tutor" className="text-pri underline">
                            AI tutor
                        </Link>{' '}
                        uses it, with no daily limit. Without one you use Prostuti’s shared tutor, which has a daily
                        limit.
                    </p>
                </div>
                <span className={`chip ${saved ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}>
                    {saved ? 'Your key is on' : 'No key yet'}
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
                    label="Groq API key"
                    placeholder="gsk_…"
                    saved={keys.groq}
                    value={form.data.groq_key}
                    error={form.errors.groq_key ?? errors.groq_key}
                    onChange={(v) => form.setData('groq_key', v)}
                    onRemove={() => router.delete('/profile/ai-keys/groq', { preserveScroll: true })}
                />
                <KeyField
                    id="gemini-key"
                    label="Google Gemini API key (optional backup)"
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
                        Save key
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
                            {testing ? 'Testing…' : 'Test my key'}
                        </button>
                    )}
                </div>
            </form>
            <p className="mt-3 text-xs text-mute">
                Your key is stored encrypted and is never shown again, even to you. Prostuti sends it only to Groq or
                Google, only for your tutor chats. You can remove it at any time.
            </p>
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
                placeholder={saved ? `Saved (${saved}) — paste a new key to replace it` : placeholder}
                value={value}
                onChange={(e) => onChange(e.target.value)}
            />
            {saved && (
                <p className="mt-1 flex flex-wrap items-center gap-2 text-xs text-ok">
                    <Icon name="check" className="size-3.5" />
                    Saved, ending {saved}
                    <button type="button" className="text-bad underline" onClick={onRemove}>
                        Remove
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
        ? new Date(account.deletes_on).toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric' })
        : null;

    return (
        <section id="your-data" className="card mx-auto mt-6 max-w-5xl p-5 sm:p-6" aria-labelledby="your-data-title">
            <h2 id="your-data-title" className="text-lg font-semibold">
                Your data · আপনার তথ্য
            </h2>
            <p className="mt-1 text-sm text-mute">
                Download your profile, every test with your answers, and your XP as a file. Read how we use your data in
                the{' '}
                <Link href="/privacy" className="text-pri underline">
                    privacy policy
                </Link>
                .
            </p>
            <a href="/account/export" className="btn-soft mt-3 inline-flex py-1.5" download>
                <Icon name="upload" className="size-4 rotate-180" />
                Download my data · আমার তথ্য ডাউনলোড
            </a>

            <h3 className="mt-6 font-semibold">Delete account · অ্যাকাউন্ট মুছুন</h3>
            {!account.can_delete ? (
                <p className="mt-1 text-sm text-mute">
                    Staff accounts cannot delete themselves. Ask the site owner to remove your account.
                </p>
            ) : on ? (
                <div className="mt-2 rounded-lg border border-bad/40 bg-bad-soft p-3 text-sm">
                    <p>
                        Your account and all its data will be deleted on <strong>{on}</strong>. আপনার অ্যাকাউন্ট {on} তারিখে
                        মুছে যাবে।
                    </p>
                    <button
                        type="button"
                        className="btn-pri mt-2 py-1.5"
                        onClick={() => router.delete('/account/deletion', { preserveScroll: true })}
                    >
                        Keep my account · অ্যাকাউন্ট রাখুন
                    </button>
                </div>
            ) : (
                <>
                    <p className="mt-1 text-sm text-mute">
                        Your tests, answers, XP, streak and bookmarks are removed {account.undo_days} days after you
                        ask. Until then you can sign in and undo it. {account.undo_days} দিনের মধ্যে ফেরাতে পারবেন।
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
                                Yes, delete my account · হ্যাঁ, মুছে ফেলুন
                            </button>
                            <button type="button" className="btn-soft py-1.5" onClick={() => setConfirming(false)}>
                                Cancel
                            </button>
                        </div>
                    ) : (
                        <button type="button" className="btn-soft mt-2 py-1.5" onClick={() => setConfirming(true)}>
                            Delete my account · অ্যাকাউন্ট মুছুন
                        </button>
                    )}
                </>
            )}
        </section>
    );
}

// "Primary (Class 1–5)" reads well in the panel and "Bangla (Class 3)" in a subject list, but a tab or a small label
// only needs the first part.
function shortName(name: string) {
    return name.replace(/\s*\(.*\)\s*$/, '');
}

function Field({
    id,
    label,
    optional,
    error,
    wide,
    children,
}: {
    id: string;
    label: string;
    optional?: boolean;
    error?: string;
    wide?: boolean;
    children: ReactNode;
}) {
    return (
        <div className={wide ? 'sm:col-span-2' : ''}>
            <label className="label" htmlFor={id}>
                {label} {optional && <span className="font-normal text-mute">(optional)</span>}
            </label>
            {children}
            {error && <p className="mt-1 text-sm text-bad">{error}</p>}
        </div>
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
                <span className="block font-semibold leading-snug">{track.name_en}</span>
                <span className="block text-sm leading-snug text-mute">{track.name_bn}</span>
                <span className="mt-1 block text-xs text-mute">
                    {open ? `${subjects.length} subjects` : 'Questions coming soon'}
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
                <p className="text-sm font-medium opacity-80">Prostuti · প্রস্তুতি</p>
            </div>
            <div className="relative -mt-10 px-5 pb-5">
                <span className="grid size-16 place-items-center rounded-full border-4 border-card bg-pri-soft text-2xl font-bold text-pri">
                    {(name.trim() || '?').slice(0, 1).toUpperCase()}
                </span>
                <p className="mt-2 truncate text-xl font-bold">{name.trim() || 'Your name'}</p>
                {track && level ? (
                    <p className="mt-0.5 text-sm">
                        <span className="font-medium">
                            {shortName(level.name_en)} · {track.name_en}
                        </span>
                        <span className="block text-mute">{track.name_bn}</span>
                    </p>
                ) : (
                    <p className="mt-0.5 text-sm text-mute">No group picked yet</p>
                )}
                {details.length > 0 && <p className="mt-2 text-sm text-mute">{details.join(' · ')}</p>}
                {requested && (
                    <p className="mt-2 rounded-lg bg-warn-soft px-2.5 py-1.5 text-sm text-warn">
                        Requested: {requested}. Your subjects change only after an admin approves it.
                    </p>
                )}

                {subjects.length > 0 && (
                    <div className="mt-4 border-t border-line pt-4">
                        <p className="mb-2 text-sm font-medium">Your subjects</p>
                        <ul className="grid grid-cols-4 gap-1.5">
                            {subjects.slice(0, 8).map((s) => (
                                <li key={s.slug} title={s.name_en} className="text-center">
                                    <SubjectArt slug={s.slug} icon={s.icon} className="mx-auto aspect-4/3 w-full" />
                                    <span className="mt-0.5 block truncate text-[11px] leading-tight text-mute">
                                        {shortName(s.name_en)}
                                    </span>
                                </li>
                            ))}
                        </ul>
                        {subjects.length > 8 && (
                            <p className="mt-1.5 text-xs text-mute">and {subjects.length - 8} more</p>
                        )}
                    </div>
                )}

                <div className="mt-5">{children}</div>
            </div>
        </div>
    );
}
