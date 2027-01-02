import { siteName } from '@/lib/brand';
import { Link, useForm } from '@inertiajs/react';
import { type ReactNode, useState } from 'react';
import { rightsText } from '@/components/PaperPublication';
import AdminLayout from '@/layouts/AdminLayout';
import type { Subject, Track } from '@/types';

interface Paper {
    id: ID;
    source_key: string;
    title_en: string;
    exam: string;
    board: string | null;
    institution: string | null;
    unit: string | null;
    year: number | null;
    subject_id: ID | null;
    track_id: ID | null;
    name_en: string | null;
    name_bn: string | null;
    duration_minutes: number | null;
    negative_mark: number;
    paper_code: string | null;
    source_url: string;
    source_hash: string;
    rights_basis: string;
    rights_reference: string;
    rights_status: string;
    rights_verified_at: string;
}

/** nowInDhaka is the time now in Bangladesh, as a datetime field takes it. */
const nowInDhaka = () => new Date(Date.now() + 6 * 3600 * 1000).toISOString().slice(0, 16);

export default function Edit({
    paper,
    subjects,
    tracks,
    exams,
    boards,
    rightsBases,
    rightsStatuses,
    canPublishSubjectIDs,
    canManageWhole,
    canPublishWhole,
}: {
    paper: Paper | null;
    subjects: Subject[];
    tracks: (Track & { level?: { name_en: string } })[];
    exams: string[];
    boards: string[];
    rightsBases: string[];
    rightsStatuses: string[];
    canPublishSubjectIDs: ID[];
    canManageWhole: boolean;
    canPublishWhole: boolean;
}) {
    const form = useForm({
        source_key: paper?.source_key ?? '',
        exam: paper?.exam ?? 'SSC',
        board: paper?.board ?? '',
        institution: paper?.institution ?? '',
        unit: paper?.unit ?? '',
        year: paper?.year ?? ('' as number | ''),
        whole: paper ? paper.subject_id === null : false,
        subject_id: paper?.subject_id ?? subjects[0]?.id ?? 0,
        track_id: paper?.track_id ?? '',
        name_en: paper?.name_en ?? '',
        name_bn: paper?.name_bn ?? '',
        duration_minutes: paper?.duration_minutes ?? ('' as number | ''),
        negative_mark: paper?.negative_mark ?? 0,
        paper_code: paper?.paper_code ?? '',
        source_url: paper?.source_url ?? '',
        source_hash: paper?.source_hash ?? '',
        rights_basis: paper?.rights_basis ?? 'written_permission',
        rights_reference: paper?.rights_reference ?? '',
        rights_status: paper?.rights_status ?? 'pending',
        rights_verified_at: paper?.rights_verified_at ?? '',
    });
    const { data, setData } = form;
    const errors = form.errors as Record<string, string | undefined>;
    const [fileError, setFileError] = useState('');
    const boardExam = data.exam === 'SSC' || data.exam === 'HSC';
    const canPublish = data.whole ? canPublishWhole : canPublishSubjectIDs.includes(data.subject_id);
    const canEditRights = !paper || canPublish;
    const back = paper ? `/admin/question-papers/${paper.id}` : '/admin/question-papers';

    // The fingerprint proves later which file the questions were typed from. The file itself stays on this computer.
    const fingerprint = async (file: File | undefined) => {
        if (!file) return;
        setFileError('');
        if (!window.crypto?.subtle) {
            setFileError('This browser can only do this on a secure (https) address. Paste the fingerprint instead.');
            return;
        }
        const hash = await window.crypto.subtle.digest('SHA-256', await file.arrayBuffer());
        setData('source_hash', Array.from(new Uint8Array(hash), (b) => b.toString(16).padStart(2, '0')).join(''));
    };
    const text = (
        key:
            | 'institution'
            | 'unit'
            | 'name_en'
            | 'name_bn'
            | 'paper_code'
            | 'source_url'
            | 'rights_reference'
            | 'source_key',
        label: string,
        placeholder: string,
        props: { required?: boolean; disabled?: boolean; readOnly?: boolean; hint?: string } = {},
    ) => (
        <Field label={label} error={errors[key]} hint={props.hint}>
            <input
                className="field"
                value={data[key]}
                placeholder={placeholder}
                required={props.required}
                disabled={props.disabled}
                readOnly={props.readOnly}
                onChange={(e) => setData(key, e.target.value)}
            />
        </Field>
    );

    return (
        <AdminLayout title={paper ? 'Edit past paper' : 'Add past paper'}>
            <Link href={back} className="text-sm text-mute hover:text-ink">
                ← {paper ? paper.title_en : 'Past papers'}
            </Link>
            <h1 className="mt-2 text-2xl font-bold">
                {paper ? 'Edit past paper · প্রশ্নপত্র সম্পাদনা' : 'Add past paper · প্রশ্নপত্র যোগ'}
            </h1>
            <p className="mt-1 max-w-3xl text-sm text-mute">
                First the paper’s details, then why {siteName} may reuse it. After saving, add its questions and publish
                it.
            </p>

            <form
                className="mt-4 max-w-3xl space-y-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.transform((d) => ({
                        ...d,
                        year: Number(d.year) || 0,
                        duration_minutes: Number(d.duration_minutes) || 0,
                        negative_mark: Number(d.negative_mark) || 0,
                    }));
                    if (paper) form.put(back);
                    else form.post(back);
                }}
            >
                <fieldset className="card grid gap-4 p-4 sm:grid-cols-2">
                    <legend className="sr-only">Paper</legend>
                    <h2 className="font-semibold sm:col-span-2">The paper · প্রশ্নপত্র</h2>
                    <Field label="Exam" error={errors.exam}>
                        <select className="field" value={data.exam} onChange={(e) => setData('exam', e.target.value)}>
                            {exams.map((exam) => (
                                <option key={exam}>{exam}</option>
                            ))}
                        </select>
                    </Field>
                    <Field label="Year" error={errors.year}>
                        <input
                            className="field"
                            type="number"
                            min={1970}
                            max={2100}
                            value={data.year}
                            onChange={(e) => setData('year', e.target.value ? Number(e.target.value) : '')}
                            required
                        />
                    </Field>
                    <Field label="Board" error={errors.board}>
                        <select
                            className="field"
                            value={data.board}
                            required={boardExam}
                            onChange={(e) => setData('board', e.target.value)}
                        >
                            <option value="">{boardExam ? 'Select board' : 'None'}</option>
                            {boards.map((board) => (
                                <option key={board}>{board}</option>
                            ))}
                        </select>
                    </Field>
                    <Field label="Subject" error={errors.subject_id}>
                        <select
                            className="field"
                            value={data.whole ? 'whole' : data.subject_id}
                            onChange={(e) =>
                                setData((d) =>
                                    e.target.value === 'whole'
                                        ? { ...d, whole: true }
                                        : { ...d, whole: false, subject_id: e.target.value },
                                )
                            }
                            required
                        >
                            {canManageWhole && <option value="whole">Several subjects (unit, BCS, bank…)</option>}
                            {subjects.map((subject) => (
                                <option key={subject.id} value={subject.id}>
                                    {subject.name_en} ({subject.slug})
                                </option>
                            ))}
                        </select>
                    </Field>
                    {data.whole && (
                        <Field
                            label="For group"
                            error={errors.track_id}
                            hint="Who finds it in their own list. Others still find it under “Show every group”."
                        >
                            <select
                                className="field"
                                value={data.track_id}
                                onChange={(e) => setData('track_id', e.target.value)}
                            >
                                <option value="">Every group</option>
                                {tracks.map((track) => (
                                    <option key={track.id} value={track.id}>
                                        {track.level?.name_en} · {track.name_en}
                                    </option>
                                ))}
                            </select>
                        </Field>
                    )}
                    {!boardExam && (
                        <>
                            {text('institution', 'University or organisation', 'University of Dhaka', {
                                required: data.exam === 'Admission',
                            })}
                            {text('unit', 'Unit', 'A')}
                        </>
                    )}
                    {text('paper_code', 'Paper or set', '1st paper, set Ka')}
                    <Field
                        label="Time in minutes"
                        error={errors.duration_minutes}
                        hint="For the timed sitting. Empty: one minute for each MCQ."
                    >
                        <input
                            className="field"
                            type="number"
                            min={0}
                            max={600}
                            value={data.duration_minutes}
                            onChange={(e) => setData('duration_minutes', e.target.value ? Number(e.target.value) : '')}
                        />
                    </Field>
                    <Field
                        label="Taken off for a wrong answer"
                        error={errors.negative_mark}
                        hint="0: no negative marks."
                    >
                        <input
                            className="field"
                            type="number"
                            min={0}
                            max={5}
                            step={0.01}
                            value={data.negative_mark}
                            onChange={(e) => setData('negative_mark', Number(e.target.value))}
                        />
                    </Field>
                    {text('name_en', 'Name (English)', '46th BCS preliminary', {
                        hint: 'Empty: made from the exam, subject, board and year.',
                    })}
                    {text('name_bn', 'Name (Bangla)', '৪৬তম বিসিএস প্রিলিমিনারি')}
                </fieldset>

                <fieldset className="card grid gap-4 p-4 sm:grid-cols-2">
                    <legend className="sr-only">Reuse rights</legend>
                    <h2 className="font-semibold sm:col-span-2">Why we may reuse it · ব্যবহারের অনুমতি</h2>
                    <Field label="Rights basis" error={errors.rights_basis}>
                        <select
                            className="field"
                            value={data.rights_basis}
                            disabled={!canEditRights}
                            onChange={(e) => setData('rights_basis', e.target.value)}
                        >
                            {rightsBases.map((basis) => (
                                <option key={basis} value={basis}>
                                    {basis.replaceAll('_', ' ')}
                                </option>
                            ))}
                        </select>
                    </Field>
                    {text('rights_reference', 'Evidence', 'Permission letter number, or the licence’s link', {
                        required: true,
                        disabled: !canEditRights,
                    })}
                    <div className="sm:col-span-2">
                        {text('source_url', 'Link to the original paper', 'https://…', {
                            required: true,
                            disabled: !canEditRights,
                        })}
                    </div>
                    <div className="space-y-2 sm:col-span-2">
                        <Field
                            label="Original file’s fingerprint (SHA-256)"
                            error={errors.source_hash ?? fileError}
                            hint="Choose the PDF or photo below and this fills itself. The file is not uploaded."
                        >
                            <input
                                className="field font-mono"
                                minLength={64}
                                maxLength={64}
                                value={data.source_hash}
                                disabled={!canEditRights}
                                onChange={(e) => setData('source_hash', e.target.value.trim())}
                                required
                            />
                        </Field>
                        <input
                            type="file"
                            className="field"
                            aria-label="Original file"
                            disabled={!canEditRights}
                            onChange={(e) => void fingerprint(e.target.files?.[0])}
                        />
                    </div>
                    <Field
                        label="Rights status"
                        error={errors.rights_status}
                        hint={
                            canPublish
                                ? 'Authorized needs a permission. No permission means you use the paper at your own risk. Publishing a pending paper sets that by itself.'
                                : 'A question reviewer manages reuse rights.'
                        }
                    >
                        <select
                            className="field"
                            value={data.rights_status}
                            disabled={!canPublish}
                            onChange={(e) =>
                                setData((d) => ({
                                    ...d,
                                    rights_status: e.target.value,
                                    rights_verified_at:
                                        e.target.value === 'authorized' && !d.rights_verified_at
                                            ? nowInDhaka()
                                            : d.rights_verified_at,
                                }))
                            }
                        >
                            {rightsStatuses.map((status) => (
                                <option key={status} value={status}>
                                    {rightsText(status)}
                                </option>
                            ))}
                        </select>
                    </Field>
                    <Field label="Rights checked at (Bangladesh time)" error={errors.rights_verified_at}>
                        <input
                            className="field"
                            type="datetime-local"
                            value={data.rights_verified_at}
                            disabled={!canEditRights}
                            required={data.rights_status === 'authorized'}
                            onChange={(e) => setData('rights_verified_at', e.target.value)}
                        />
                    </Field>
                    <div className="sm:col-span-2">
                        {text('source_key', 'Record key', 'Made for you when empty', {
                            readOnly: !!paper,
                            hint: 'A fixed name for this record, such as ssc-rajshahi-physics-2023. It cannot change later.',
                        })}
                    </div>
                </fieldset>

                {paper && (
                    <p className="rounded-lg bg-warn-soft p-3 text-sm text-warn">
                        Once questions are on the paper, its exam, board, university, unit, year and subject stay as
                        they are.
                    </p>
                )}
                <div className="flex flex-wrap items-center gap-3">
                    <button type="submit" className="btn-pri" disabled={form.processing}>
                        {form.processing ? 'Saving…' : paper ? 'Save paper' : 'Create paper'}
                    </button>
                    <Link href={back} className="btn-soft">
                        Cancel
                    </Link>
                </div>
            </form>
        </AdminLayout>
    );
}

function Field({
    label,
    error,
    hint,
    children,
}: {
    label: string;
    error: string | undefined;
    hint?: string;
    children: ReactNode;
}) {
    return (
        <label className="block space-y-1 text-sm font-medium">
            <span>{label}</span>
            {children}
            {hint && <span className="block text-xs font-normal text-mute">{hint}</span>}
            {error && <span className="block text-sm text-bad">{error}</span>}
        </label>
    );
}
