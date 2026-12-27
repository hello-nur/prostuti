import { router, useForm, usePage } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';
import Icon from '@/components/Icon';
import { focus } from '@/components/SiteNav';
import AdminLayout from '@/layouts/AdminLayout';

interface Settings {
    google_login: boolean;
    android_client_ids: string[] | null;
    registration: boolean;
    sms_verify: boolean;
    email_verify: boolean;
    phone_login: boolean;
    sms_gateway: 'log' | 'http';
    sms_url: string;
    sms_method: 'GET' | 'POST';
    sms_body: string;
    sms_sender_id: string;
    otp_message: string;
    otp_minutes: number;
    otp_per_day: number;
    student_ai: boolean;
    share_site_ai: boolean;
    groq_models: string[] | null;
    gemini_models: string[] | null;
    ai_practice_per_day: number;
    tutor_per_day: number;
    ai_monthly_tokens: number;
    staff_two_factor: boolean;
    staff_session_minutes: number;
    support_email: string;
    support_phone: string;
    show_support_email: boolean;
    show_support_phone: boolean;
    support_form: boolean;
    contact_form: boolean;
    result_sms_number: string;
    notice: string;
    alert_threshold: number;
    alert_contact: string;
    curricula: string[] | null;
    coverage_target: number;
    quality_sample_percent: number;
    delete_after_days: number;
    study_change_free_limit: number;
    study_change_window_days: number;
    media_url: string;
    font: string;
}

type ModelList = 'groq_models' | 'gemini_models';

type Secret = 'sms_api_key' | 'groq_key' | 'gemini_key';

interface Env {
    google_ready: boolean;
    groq_key: boolean;
    gemini_key: boolean;
    groq_models: string[] | null;
    gemini: string[] | null;
}

const lines = (list: string[] | null) => (list ?? []).join('\n');
const list = (text: string) =>
    text
        .split('\n')
        .map((l) => l.trim())
        .filter(Boolean);

const sections = [
    {
        key: 'site',
        label: 'Notice and contacts',
        labelBn: 'নোটিশ ও যোগাযোগ',
        hint: 'The message on every page, the support form, email and phone',
        icon: 'megaphone',
        fields: [
            'support_form',
            'contact_form',
            'support_email',
            'show_support_email',
            'support_phone',
            'show_support_phone',
            'media_url',
            'result_sms_number',
            'notice',
        ],
    },
    {
        key: 'look',
        label: 'Font',
        labelBn: 'ফন্ট',
        hint: 'The letters of the whole website, for everyone',
        icon: 'pen',
        fields: ['font'],
    },
    {
        key: 'signin',
        label: 'Sign-in',
        labelBn: 'সাইন-ইন',
        hint: 'How students create an account and sign in',
        icon: 'user',
        fields: ['registration', 'sms_verify', 'email_verify', 'google_login', 'android_client_ids', 'phone_login'],
    },
    {
        key: 'sms',
        label: 'SMS codes',
        labelBn: 'এসএমএস কোড',
        hint: 'The SMS company and the code message',
        icon: 'phone',
        fields: [
            'sms_gateway',
            'sms_url',
            'sms_method',
            'sms_body',
            'sms_sender_id',
            'sms_api_key',
            'otp_message',
            'otp_minutes',
            'otp_per_day',
        ],
    },
    {
        key: 'ai',
        label: 'AI for students',
        labelBn: 'শিক্ষার্থীর এআই',
        hint: 'AI keys, models and daily limits',
        icon: 'sparkles',
        fields: [
            'student_ai',
            'share_site_ai',
            'groq_key',
            'gemini_key',
            'groq_models',
            'gemini_models',
            'ai_practice_per_day',
            'tutor_per_day',
            'ai_monthly_tokens',
        ],
    },
    {
        key: 'changes',
        label: 'Class changes',
        labelBn: 'ক্লাস বদল',
        hint: 'How often a student may change class',
        icon: 'refresh',
        fields: ['study_change_free_limit', 'study_change_window_days'],
    },
    {
        key: 'content',
        label: 'Question targets',
        labelBn: 'প্রশ্নের লক্ষ্য',
        hint: 'Targets and curriculum years',
        icon: 'book',
        fields: ['curricula', 'coverage_target', 'quality_sample_percent'],
    },
    {
        key: 'security',
        label: 'Staff safety',
        labelBn: 'স্টাফের নিরাপত্তা',
        hint: 'Two-factor, sign-out time, deleted accounts',
        icon: 'shield',
        fields: ['staff_two_factor', 'staff_session_minutes', 'delete_after_days'],
    },
    {
        key: 'alerts',
        label: 'Error alerts',
        labelBn: 'সমস্যার সতর্কতা',
        hint: 'Who hears about it when the site breaks',
        icon: 'bell',
        fields: ['alert_threshold', 'alert_contact'],
    },
] as const;

/** The fonts the whole site can use; app.css sets each one's letters by its key. */
const fonts = [
    { key: 'standard', name: 'Prostuti', about: 'Clear and simple, with bold headings' },
    { key: 'noto-sans', name: 'Noto Sans Bengali', about: 'Plain and even' },
    { key: 'baloo', name: 'Baloo Da 2', about: 'Round and friendly' },
    { key: 'noto-serif', name: 'Noto Serif Bengali', about: 'Like a printed book' },
];

type SectionKey = (typeof sections)[number]['key'];

/** The section a field error is in, as "groq_models.0" for a line of a list. */
const sectionOf = (error: string) =>
    sections.find((s) => (s.fields as readonly string[]).includes(error.split('.')[0]))?.key;

export default function SettingsPage({
    canManageTwoFactorPolicy,
    aiEditable,
    settings,
    secrets,
    env,
    modelProblems,
}: {
    canManageTwoFactorPolicy: boolean;
    aiEditable: boolean;
    settings: Settings;
    secrets: Record<Secret, string>;
    env: Env;
    /** What is wrong with the model names saved now, empty when nothing is. */
    modelProblems: Record<ModelList, string>;
}) {
    const form = useForm({
        ...settings,
        android_client_ids: lines(settings.android_client_ids),
        groq_models: lines(settings.groq_models),
        gemini_models: lines(settings.gemini_models),
        curricula: lines(settings.curricula),
        sms_api_key: '',
        groq_key: '',
        gemini_key: '',
        clear: [] as Secret[],
    });
    const { data, setData, errors } = form;

    const { url } = usePage();
    const asked = new URLSearchParams(url.split('?')[1] ?? '').get('section');
    const section: SectionKey = sections.find((s) => s.key === asked)?.key ?? 'site';
    const show = (key: SectionKey) =>
        router.push({
            url: `/admin/settings?section=${key}`,
            preserveState: true,
            preserveScroll: true,
        });
    /** The error for a list of models: from this save, or for a wrong name that was saved before and is still there. */
    const modelError = (name: ModelList) =>
        errors[name] || (data[name] === lines(settings[name]) ? modelProblems[name] : '');
    const wrong = new Set(Object.keys(errors).map(sectionOf));
    if (modelError('groq_models') || modelError('gemini_models')) wrong.add('ai');

    const [savedAt, setSavedAt] = useState('');

    const limitsUsed = data.student_ai && data.share_site_ai;
    const willHaveKey = (name: 'groq_key' | 'gemini_key') =>
        env[name] || !!data[name] || (!!secrets[name] && !data.clear.includes(name));
    const sharedWithoutKey = limitsUsed && !willHaveKey('groq_key') && !willHaveKey('gemini_key');

    const save = () => {
        form.transform((d) => ({
            ...d,
            android_client_ids: list(d.android_client_ids),
            groq_models: list(d.groq_models),
            gemini_models: list(d.gemini_models),
            curricula: list(d.curricula),
        }));
        form.put('/admin/settings', {
            preserveScroll: true,
            preserveState: true,
            onError: (found) => {
                const at = Object.keys(found).map(sectionOf);
                if (at[0] && !at.includes(section)) show(at[0]);
            },
            onSuccess: () => {
                form.setData({ ...form.data, sms_api_key: '', groq_key: '', gemini_key: '', clear: [] });
                setSavedAt(new Date().toLocaleTimeString('en-US', { hour: 'numeric', minute: '2-digit' }));
            },
        });
    };

    const secretField = (name: Secret, label: string, help?: string) => (
        <Field label={label} error={errors[name]} help={help}>
            <input
                type="password"
                autoComplete="off"
                className="field"
                placeholder={secrets[name] ? `Saved (${secrets[name]}). Leave empty to keep it.` : 'Not set'}
                value={data[name]}
                disabled={data.clear.includes(name)}
                onChange={(e) => setData(name, e.target.value)}
            />
            {secrets[name] && (
                <label className="mt-1 flex items-center gap-2 text-xs text-mute">
                    <input
                        type="checkbox"
                        checked={data.clear.includes(name)}
                        onChange={(e) =>
                            setData(
                                'clear',
                                e.target.checked ? [...data.clear, name] : data.clear.filter((c) => c !== name),
                            )
                        }
                    />
                    Remove the saved key
                </label>
            )}
        </Field>
    );

    const modelsField = (name: ModelList, label: string, help: string) => (
        <Field label={label} error={modelError(name)} help={help}>
            <textarea
                className="field font-mono text-xs"
                rows={2}
                value={data[name]}
                onChange={(e) => setData(name, e.target.value)}
            />
        </Field>
    );

    return (
        <AdminLayout title="Settings">
            <h1 className="text-2xl font-bold">Settings · সেটিংস</h1>
            <p className="mt-1 text-sm text-mute">
                Pick a part, change it, then press Save. Changes work within a minute.
            </p>
            <form
                className="mt-5 grid gap-5 lg:grid-cols-[19rem_minmax(0,1fr)] lg:items-start"
                onSubmit={(e) => {
                    e.preventDefault();
                    save();
                }}
            >
                <nav aria-label="Settings" className="card grid grid-cols-2 gap-1 p-2 lg:grid-cols-1">
                    {sections.map((s) => (
                        <button
                            key={s.key}
                            type="button"
                            aria-current={s.key === section ? 'true' : undefined}
                            onClick={() => show(s.key)}
                            className={`flex min-h-12 items-center gap-3 rounded-xl px-3 py-2 text-left ${focus} ${
                                s.key === section ? 'bg-pri-soft text-pri' : 'hover:bg-pri-soft/50'
                            }`}
                        >
                            <Icon name={s.icon} />
                            <span className="min-w-0">
                                <span className="block text-sm font-semibold leading-tight">
                                    {s.label}
                                    {wrong.has(s.key) && <span className="ml-1.5 text-bad">needs fixing</span>}
                                </span>
                                <span className="hidden text-xs text-mute lg:block">{s.hint}</span>
                            </span>
                        </button>
                    ))}
                </nav>
                <div className="min-w-0 space-y-4">
                    <Section name="look" open={section}>
                        <p className="text-sm text-mute">
                            Students, teachers, parents and staff all see the font you save here. Only staff who can
                            change settings can change it.
                        </p>
                        <fieldset className="grid gap-3 sm:grid-cols-2">
                            <legend className="sr-only">Font of the website</legend>
                            {fonts.map((f) => (
                                <label
                                    key={f.key}
                                    className={`flex items-start gap-3 rounded-2xl border p-4 ${
                                        data.font === f.key
                                            ? 'border-pri bg-pri-soft'
                                            : 'border-line hover:bg-pri-soft/50'
                                    }`}
                                >
                                    <input
                                        type="radio"
                                        name="font"
                                        className="mt-1 size-4 accent-pri"
                                        checked={data.font === f.key}
                                        onChange={() => setData('font', f.key)}
                                    />
                                    <span className="min-w-0">
                                        <span className="block text-sm font-semibold">{f.name}</span>
                                        <span className="block text-xs text-mute">{f.about}</span>
                                        <span data-font={f.key} className="mt-3 block font-sans">
                                            <span lang="bn" className="block font-display text-xl font-bold">
                                                আজকের পড়া শুরু করো
                                            </span>
                                            <span lang="bn" className="block">
                                                সঠিক উত্তরটি বেছে নাও: ১২৩৪৫
                                            </span>
                                            <span className="block">Choose the right answer: 12345</span>
                                        </span>
                                    </span>
                                </label>
                            ))}
                        </fieldset>
                        {errors.font && <p className="text-sm text-bad">{errors.font}</p>}
                    </Section>

                    <Section name="signin" open={section}>
                        <p className="text-sm text-mute">
                            Students always sign in with their mobile number (or email) and password. The switches below
                            add extra steps or methods.
                        </p>
                        <Toggle
                            label="New students can create an account"
                            help="When off, the Create account page says registration is closed. Existing students still sign in."
                            checked={data.registration}
                            onChange={(v) => setData('registration', v)}
                            error={errors.registration}
                        />
                        <Toggle
                            label="Verify new numbers with an SMS code"
                            help="New students type a 6-digit code texted to them before they can study. Forgotten passwords can then be reset by SMS. Uses the company set under SMS codes."
                            checked={data.sms_verify}
                            onChange={(v) => setData('sms_verify', v)}
                            error={errors.sms_verify}
                        />
                        <Toggle
                            label="Ask for an email and verify it"
                            help="Email becomes required at registration, and students open a link sent to it. Forgotten passwords can then be reset by email. Needs mail set up in the server's .env (MAIL_MAILER) and a running queue worker."
                            checked={data.email_verify}
                            onChange={(v) => setData('email_verify', v)}
                            error={errors.email_verify}
                        />
                        <Toggle
                            label="Google sign-in"
                            checked={data.google_login}
                            onChange={(v) => setData('google_login', v)}
                            error={errors.google_login}
                        />
                        {!env.google_ready && (
                            <p className="rounded-lg bg-warn-soft p-3 text-sm text-warn">
                                Google is not set up on the server, so the Google button stays hidden. Add
                                GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET to the server's .env file and restart it;
                                Google reads them only at start-up.
                            </p>
                        )}
                        <Field
                            label="Android app client IDs"
                            error={errors.android_client_ids}
                            help="One per line. The app's Google sign-in tokens must be issued to one of these, or to the web client ID."
                        >
                            <textarea
                                className="field font-mono text-xs"
                                rows={2}
                                value={data.android_client_ids}
                                onChange={(e) => setData('android_client_ids', e.target.value)}
                            />
                        </Field>
                        <Toggle
                            label="Also allow sign-in with an SMS code (no password)"
                            checked={data.phone_login}
                            onChange={(v) => setData('phone_login', v)}
                            error={errors.phone_login}
                        />
                    </Section>

                    <Section name="sms" open={section}>
                        <Field label="SMS company" error={errors.sms_gateway}>
                            <select
                                className="field"
                                value={data.sms_gateway}
                                onChange={(e) => setData('sms_gateway', e.target.value as Settings['sms_gateway'])}
                            >
                                <option value="log">None (for testing; no SMS is sent)</option>
                                <option value="http">An SMS company with a web address (HTTP API)</option>
                            </select>
                        </Field>
                        {data.sms_gateway === 'http' && (
                            <>
                                <p className="rounded-lg bg-bg p-3 text-xs text-mute">
                                    Works with BD providers such as BulkSMSBD, SSL Wireless, Alpha SMS or MiM SMS. Copy
                                    the send address from your provider's API page and put these placeholders where the
                                    values go: <code>{'{phone}'}</code> (8801…), <code>{'{phone_local}'}</code> (01…),{' '}
                                    <code>{'{message}'}</code>, <code>{'{api_key}'}</code>, <code>{'{sender_id}'}</code>
                                    .
                                </p>
                                <Field label="Send address" error={errors.sms_url}>
                                    <input
                                        className="field font-mono text-xs"
                                        placeholder="https://provider.example/api?api_key={api_key}&senderid={sender_id}&number={phone}&message={message}"
                                        value={data.sms_url}
                                        onChange={(e) => setData('sms_url', e.target.value)}
                                    />
                                </Field>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field label="Method" error={errors.sms_method}>
                                        <select
                                            className="field"
                                            value={data.sms_method}
                                            onChange={(e) =>
                                                setData('sms_method', e.target.value as Settings['sms_method'])
                                            }
                                        >
                                            <option>GET</option>
                                            <option>POST</option>
                                        </select>
                                    </Field>
                                    <Field label="Sender ID" error={errors.sms_sender_id}>
                                        <input
                                            className="field"
                                            value={data.sms_sender_id}
                                            onChange={(e) => setData('sms_sender_id', e.target.value)}
                                        />
                                    </Field>
                                </div>
                                {data.sms_method === 'POST' && (
                                    <Field
                                        label="POST body"
                                        error={errors.sms_body}
                                        help="Starts with { to send JSON; otherwise it is sent as a form, like a=1&b=2. Same placeholders."
                                    >
                                        <textarea
                                            className="field font-mono text-xs"
                                            rows={3}
                                            value={data.sms_body}
                                            onChange={(e) => setData('sms_body', e.target.value)}
                                        />
                                    </Field>
                                )}
                                {secretField('sms_api_key', 'API key')}
                            </>
                        )}
                        <Field
                            label="Code message"
                            error={errors.otp_message}
                            help="{code} and {minutes} are filled in."
                        >
                            <input
                                className="field"
                                maxLength={160}
                                value={data.otp_message}
                                onChange={(e) => setData('otp_message', e.target.value)}
                            />
                        </Field>
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="Code works for (minutes)" error={errors.otp_minutes}>
                                <NumberInput
                                    value={data.otp_minutes}
                                    min={1}
                                    max={30}
                                    onChange={(v) => setData('otp_minutes', v)}
                                />
                            </Field>
                            <Field label="Codes per number per day" error={errors.otp_per_day}>
                                <NumberInput
                                    value={data.otp_per_day}
                                    min={1}
                                    max={50}
                                    onChange={(v) => setData('otp_per_day', v)}
                                />
                            </Field>
                        </div>
                        <SmsTest />
                    </Section>

                    <Section name="ai" open={section}>
                        <fieldset disabled={!aiEditable} className="space-y-4 disabled:opacity-60">
                            {!aiEditable && (
                                <p className="text-xs text-warn">
                                    Only roles with "Change AI keys and limits" can change these.
                                </p>
                            )}
                            <Toggle
                                label="AI practice and the AI tutor for students"
                                checked={data.student_ai}
                                onChange={(v) => setData('student_ai', v)}
                            />
                            <div className="space-y-4 rounded-xl border border-line p-4">
                                <Toggle
                                    label="Let students without their own key use the site's key"
                                    checked={data.share_site_ai}
                                    onChange={(v) => setData('share_site_ai', v)}
                                />
                                <p className={`text-sm ${sharedWithoutKey ? 'text-warn' : 'text-mute'}`}>
                                    {!data.student_ai
                                        ? 'AI is off for every student, so this and the limits below are not used.'
                                        : !data.share_site_ai
                                          ? 'Off: each student must add their own free Groq key. A student without one cannot use AI and sees the steps to get a key. The two limits below are not used.'
                                          : sharedWithoutKey
                                            ? 'On, but the site has no key yet. Add a Groq or Gemini key below, or students without their own key cannot use AI.'
                                            : 'On: a student without their own key uses the site’s keys, up to the limits below. A student with their own key has no daily limit.'}
                                </p>
                                <fieldset
                                    disabled={!limitsUsed}
                                    className="grid gap-4 disabled:opacity-50 sm:grid-cols-2"
                                >
                                    <legend className="sr-only">Daily limits on the site's key</legend>
                                    <Field
                                        label="AI practice sets per student per day"
                                        error={errors.ai_practice_per_day}
                                        help={limitsUsed ? '0 means no limit.' : 'Not used now.'}
                                    >
                                        <NumberInput
                                            value={data.ai_practice_per_day}
                                            min={0}
                                            max={1000}
                                            onChange={(v) => setData('ai_practice_per_day', v)}
                                        />
                                    </Field>
                                    <Field
                                        label="Tutor questions per student per day"
                                        error={errors.tutor_per_day}
                                        help={limitsUsed ? '0 means no limit.' : 'Not used now.'}
                                    >
                                        <NumberInput
                                            value={data.tutor_per_day}
                                            min={0}
                                            max={1000}
                                            onChange={(v) => setData('tutor_per_day', v)}
                                        />
                                    </Field>
                                </fieldset>
                            </div>
                            <h3 className="pt-2 font-semibold">The site's own keys</h3>
                            <p className="text-xs text-mute">
                                These always run staff work, such as writing questions. Keys saved here are used instead
                                of the server's .env keys (now:{' '}
                                {[env.groq_key && 'Groq', env.gemini_key && 'Gemini'].filter(Boolean).join(' and ') ||
                                    'none'}
                                ).
                            </p>
                            <div className="grid gap-4 sm:grid-cols-2">
                                {secretField('groq_key', 'Groq API key', 'From console.groq.com. Tried first.')}
                                {secretField(
                                    'gemini_key',
                                    'Gemini API key',
                                    'From aistudio.google.com. Used when Groq fails.',
                                )}
                                {modelsField(
                                    'groq_models',
                                    'Groq model IDs (optional)',
                                    `One per line, best first. Students' own keys use these too. Empty uses: ${env.groq_models?.join(', ') || 'the defaults'}`,
                                )}
                                {modelsField(
                                    'gemini_models',
                                    'Gemini model IDs (optional)',
                                    `One per line. Empty uses: ${env.gemini?.join(', ') || 'the defaults'}`,
                                )}
                                <Field
                                    label="Monthly token budget"
                                    error={errors.ai_monthly_tokens}
                                    help="The site's keys stop for the month when it is reached. Students' own keys go on working. 0 means no budget."
                                >
                                    <NumberInput
                                        value={data.ai_monthly_tokens}
                                        min={0}
                                        max={2_000_000_000}
                                        onChange={(v) => setData('ai_monthly_tokens', v)}
                                    />
                                </Field>
                            </div>
                        </fieldset>
                    </Section>

                    <Section name="security" open={section}>
                        {canManageTwoFactorPolicy ? (
                            <Toggle
                                label="Require two-factor sign-in by default for staff"
                                checked={data.staff_two_factor}
                                onChange={(v) => setData('staff_two_factor', v)}
                                error={errors.staff_two_factor}
                            />
                        ) : (
                            <p className="text-sm">
                                Staff two-factor default: {data.staff_two_factor ? 'required' : 'optional'}. Only Super
                                admins can change it.
                            </p>
                        )}
                        <p className="text-xs text-mute">
                            Staff without an authenticator must set one up before opening the admin panel when their
                            effective policy is required. Super admins can override this per person on the Users page.
                            Enrolled authenticators remain active until the user turns one off or a Super admin resets
                            it.
                        </p>
                        <Field
                            label="Staff session length (minutes)"
                            error={errors.staff_session_minutes}
                            help="Staff who make no request for this long are signed out and must sign in again. Staff are then never remembered on a device. 0 turns this off."
                        >
                            <NumberInput
                                value={data.staff_session_minutes}
                                min={0}
                                max={10_080}
                                onChange={(v) => setData('staff_session_minutes', v)}
                            />
                        </Field>
                        <Field
                            label="Days to undo an account deletion · অ্যাকাউন্ট মুছে ফেলা ফেরানোর দিন"
                            error={errors.delete_after_days}
                            help="A student who deletes their account can undo it for this many days; then the account and its data are removed."
                        >
                            <NumberInput
                                value={data.delete_after_days}
                                min={1}
                                max={90}
                                onChange={(v) => setData('delete_after_days', v)}
                            />
                        </Field>
                    </Section>

                    <Section name="changes" open={section}>
                        <p className="text-xs text-mute">
                            Students can change their class or study group on their own this many times. After that,
                            each change waits in Students → Class change requests until an admin approves it, and the
                            student gets a message either way. Staff accounts always change straight away.
                        </p>
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field
                                label="Free changes · ফ্রি পরিবর্তন"
                                error={errors.study_change_free_limit}
                                help="0 sends every change to an admin."
                            >
                                <NumberInput
                                    value={data.study_change_free_limit}
                                    min={0}
                                    max={50}
                                    onChange={(v) => setData('study_change_free_limit', v)}
                                />
                            </Field>
                            <Field
                                label="Counted over (days) · কত দিনের মধ্যে"
                                error={errors.study_change_window_days}
                                help="Free changes made in this many days count toward the limit, such as 365 for a year. 0 counts every change ever."
                            >
                                <NumberInput
                                    value={data.study_change_window_days}
                                    min={0}
                                    max={3650}
                                    onChange={(v) => setData('study_change_window_days', v)}
                                />
                            </Field>
                        </div>
                    </Section>

                    <Section name="content" open={section}>
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field
                                label="Curricula"
                                error={errors.curricula}
                                help="NCTB curriculum years a subject or chapter can follow, one per line, such as 2012, 2027 and 2028."
                            >
                                <textarea
                                    className="field"
                                    rows={3}
                                    value={data.curricula}
                                    onChange={(e) => setData('curricula', e.target.value)}
                                />
                            </Field>
                            <Field
                                label="Questions per chapter"
                                error={errors.coverage_target}
                                help="Questions per chapter marks a chapter green once it has this many published questions."
                            >
                                <NumberInput
                                    value={data.coverage_target}
                                    min={1}
                                    max={10_000}
                                    onChange={(v) => setData('coverage_target', v)}
                                />
                            </Field>
                            <Field
                                label="Quality sample (%) · মান যাচাই নমুনা"
                                error={errors.quality_sample_percent}
                                help="Each month this share of every group's published questions goes back to a second reviewer. 0 turns sampling off."
                            >
                                <NumberInput
                                    value={data.quality_sample_percent}
                                    min={0}
                                    max={100}
                                    onChange={(v) => setData('quality_sample_percent', v)}
                                />
                            </Field>
                        </div>
                    </Section>

                    <Section name="alerts" open={section}>
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field
                                label="Alert threshold"
                                error={errors.alert_threshold}
                                help="Server errors plus failed jobs in 5 minutes that send an alert. 0 turns alerts off."
                            >
                                <NumberInput
                                    value={data.alert_threshold}
                                    min={0}
                                    max={100_000}
                                    onChange={(v) => setData('alert_threshold', v)}
                                />
                            </Field>
                            <Field
                                label="Alert contact"
                                error={errors.alert_contact}
                                help="An email or a mobile number. Empty uses the support email, then the support phone."
                            >
                                <input
                                    className="field"
                                    placeholder="you@example.com or 01712345678"
                                    value={data.alert_contact}
                                    onChange={(e) => setData('alert_contact', e.target.value)}
                                />
                            </Field>
                        </div>
                    </Section>

                    <Section name="site" open={section}>
                        <Field
                            label="Notice for all students"
                            error={errors.notice}
                            help="Shown at the top of every page. Leave empty to hide."
                        >
                            <input
                                className="field"
                                maxLength={300}
                                value={data.notice}
                                onChange={(e) => setData('notice', e.target.value)}
                            />
                        </Field>
                        <Toggle
                            label="Support form"
                            help="Signed-in people can send a message to support. Visitors are asked to sign in first. When off, the Support links disappear; messages already sent stay open."
                            checked={data.support_form}
                            onChange={(v) => setData('support_form', v)}
                            error={errors.support_form}
                        />
                        <Toggle
                            label="Public contact form"
                            help="People who cannot sign in can write to support. They leave a mobile number or email, and you call or email them back."
                            checked={data.contact_form}
                            onChange={(v) => setData('contact_form', v)}
                            error={errors.contact_form}
                        />
                        <Toggle
                            label="Show the support email on the website"
                            help="When off, the email below only receives error alerts."
                            checked={data.show_support_email}
                            onChange={(v) => setData('show_support_email', v)}
                            error={errors.show_support_email}
                        />
                        <Toggle
                            label="Show the support phone on the website"
                            help="When off, the number below only receives error alerts."
                            checked={data.show_support_phone}
                            onChange={(v) => setData('show_support_phone', v)}
                            error={errors.show_support_phone}
                        />
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="Support email" error={errors.support_email}>
                                <input
                                    type="email"
                                    className="field"
                                    value={data.support_email}
                                    onChange={(e) => setData('support_email', e.target.value)}
                                />
                            </Field>
                            <Field label="Support phone" error={errors.support_phone}>
                                <input
                                    className="field"
                                    value={data.support_phone}
                                    onChange={(e) => setData('support_phone', e.target.value)}
                                />
                            </Field>
                            <Field
                                label="Board result SMS number"
                                error={errors.result_sms_number}
                                help="Students text SSC DHA <roll> <year> here. Check the number the boards announce each year."
                            >
                                <input
                                    className="field"
                                    inputMode="numeric"
                                    value={data.result_sms_number}
                                    onChange={(e) => setData('result_sms_number', e.target.value)}
                                />
                            </Field>
                        </div>
                        <Field
                            label="Address for pictures and sound (CDN)"
                            error={errors.media_url}
                            help="Optional. Question pictures and sound clips load from here, such as https://cdn.example.com. The CDN must fetch from this site’s /storage."
                        >
                            <input
                                className="field"
                                placeholder="https://"
                                value={data.media_url ?? ''}
                                onChange={(e) => setData('media_url', e.target.value)}
                            />
                        </Field>
                    </Section>

                    <div className="sticky bottom-[var(--tabbar)] z-10 flex items-center justify-end gap-3 bg-bg/90 py-3 backdrop-blur">
                        <span role="status" className="text-sm">
                            {form.processing ? (
                                <span className="text-mute">Saving…</span>
                            ) : form.hasErrors ? (
                                <span className="text-bad">Not saved. Fix what is marked in red.</span>
                            ) : form.isDirty ? (
                                <span className="text-warn">Not saved yet</span>
                            ) : (
                                savedAt && (
                                    <span className="flex items-center gap-1.5 rounded-full bg-pri-soft px-3 py-1.5 font-semibold text-pri">
                                        <Icon name="check" className="size-5" />
                                        Saved at {savedAt}
                                    </span>
                                )
                            )}
                        </span>
                        <button className="btn-pri shrink-0" disabled={form.processing}>
                            Save settings
                        </button>
                    </div>
                </div>
            </form>
        </AdminLayout>
    );
}

function SmsTest() {
    const form = useForm({ phone: '' });

    return (
        <div className="rounded-lg border border-dashed border-line p-3">
            <p className="text-sm font-medium">Send a test SMS</p>
            <p className="text-xs text-mute">Uses the saved settings, so save first.</p>
            <div className="mt-2 flex gap-2">
                <input
                    className="field"
                    type="tel"
                    placeholder="01XXXXXXXXX"
                    aria-label="Phone number for the test"
                    value={form.data.phone}
                    onChange={(e) => form.setData('phone', e.target.value)}
                />
                <button
                    type="button"
                    className="btn-soft"
                    disabled={form.processing || !form.data.phone}
                    onClick={() => form.post('/admin/sms-tests', { preserveScroll: true })}
                >
                    Send
                </button>
            </div>
            {form.errors.phone && <p className="mt-1 text-sm text-bad">{form.errors.phone}</p>}
        </div>
    );
}

/** One group of settings, drawn only while it is open. What is typed in the others is kept until it is saved. */
function Section({ name, open, children }: { name: SectionKey; open: SectionKey; children: ReactNode }) {
    if (name !== open) return null;
    const { label, labelBn } = sections.find((s) => s.key === name)!;
    return (
        <section className="card space-y-4 p-5 sm:p-6">
            <h2 className="text-xl font-bold">
                {label}{' '}
                <span lang="bn" className="text-base font-normal text-mute">
                    {labelBn}
                </span>
            </h2>
            {children}
        </section>
    );
}

function Field({
    label,
    error,
    help,
    children,
}: {
    label: string;
    error?: string;
    help?: string;
    children: ReactNode;
}) {
    return (
        <label className="block">
            <span className="label">{label}</span>
            {children}
            {help && <span className="mt-1 block text-xs text-mute">{help}</span>}
            {error && <span className="mt-1 block text-sm text-bad">{error}</span>}
        </label>
    );
}

function Toggle({
    label,
    help,
    checked,
    onChange,
    error,
}: {
    label: string;
    help?: string;
    checked: boolean;
    onChange: (v: boolean) => void;
    error?: string;
}) {
    return (
        <div>
            <label className="flex items-center justify-between gap-4">
                <span className="text-sm font-medium">
                    {label}
                    {help && <span className="mt-0.5 block text-xs font-normal text-mute">{help}</span>}
                </span>
                <input
                    type="checkbox"
                    role="switch"
                    checked={checked}
                    onChange={(e) => onChange(e.target.checked)}
                    className="size-5 shrink-0 accent-[var(--color-pri)]"
                />
            </label>
            {error && <p className="mt-1 text-sm text-bad">{error}</p>}
        </div>
    );
}

function NumberInput({
    value,
    min,
    max,
    onChange,
}: {
    value: number;
    min: number;
    max: number;
    onChange: (v: number) => void;
}) {
    return (
        <input
            type="number"
            className="field"
            min={min}
            max={max}
            value={value}
            onChange={(e) => onChange(Number(e.target.value))}
        />
    );
}
