import { Link, useForm } from '@inertiajs/react';
import type { ReactNode } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Subject } from '@/types';

interface Paper {
    id: number;
    source_key: string;
    exam: string;
    board: string | null;
    year: number | null;
    subject_id: number;
    paper_code: string | null;
    source_url: string;
    source_hash: string;
    rights_basis: string;
    rights_reference: string;
    rights_status: string;
    rights_verified_at: string;
}

interface FormData {
    source_key: string;
    exam: string;
    board: string;
    year: number | '';
    subject_id: number;
    paper_code: string;
    source_url: string;
    source_hash: string;
    rights_basis: string;
    rights_reference: string;
    rights_status: string;
    rights_verified_at: string;
}

export default function Edit({
    paper,
    subjects,
    exams,
    boards,
    rightsBases,
    rightsStatuses,
    canPublishSubjectIDs,
}: {
    paper: Paper | null;
    subjects: Subject[];
    exams: string[];
    boards: string[];
    rightsBases: string[];
    rightsStatuses: string[];
    canPublishSubjectIDs: number[];
}) {
    const form = useForm<FormData>({
        source_key: paper?.source_key ?? '',
        exam: paper?.exam ?? 'SSC',
        board: paper?.board ?? '',
        year: paper?.year ?? '',
        subject_id: paper?.subject_id ?? subjects[0]?.id ?? 0,
        paper_code: paper?.paper_code ?? '',
        source_url: paper?.source_url ?? '',
        source_hash: paper?.source_hash ?? '',
        rights_basis: paper?.rights_basis ?? 'written_permission',
        rights_reference: paper?.rights_reference ?? '',
        rights_status: paper?.rights_status ?? 'pending',
        rights_verified_at: paper?.rights_verified_at ?? '',
    });
    const boardRequired = form.data.exam === 'SSC' || form.data.exam === 'HSC';
    const canPublish = canPublishSubjectIDs.includes(form.data.subject_id);
    const canEditRights = !paper || canPublish;
    const action = paper ? `/admin/question-papers/${paper.id}` : '/admin/question-papers';

    return (
        <AdminLayout title={paper ? 'Edit board paper' : 'Add board paper'}>
            <Link href="/admin/question-papers" className="text-sm text-mute hover:text-ink">
                ← Board papers
            </Link>
            <h1 className="mt-2 text-2xl font-bold">{paper ? 'Edit board paper' : 'Add board paper'}</h1>
            <p className="mt-1 max-w-3xl text-sm text-mute">
                Record where the original paper came from and why Prostuti is allowed to reuse it. A paper is not
                visible to students until its rights are authorized and its questions are reviewed and published.
            </p>

            <form
                className="card mt-4 max-w-3xl space-y-4 p-4"
                onSubmit={(event) => {
                    event.preventDefault();
                    if (paper) {
                        form.put(action);
                    } else {
                        form.post(action);
                    }
                }}
            >
                <Field label="Stable source key" error={form.errors.source_key}>
                    <input
                        className="field"
                        value={form.data.source_key}
                        readOnly={Boolean(paper)}
                        onChange={(event) => form.setData('source_key', event.target.value)}
                        placeholder="ssc-rajshahi-physics-2023"
                        required
                    />
                </Field>

                <div className="grid gap-4 sm:grid-cols-2">
                    <Field label="Exam" error={form.errors.exam}>
                        <select
                            className="field"
                            value={form.data.exam}
                            onChange={(event) => form.setData('exam', event.target.value)}
                        >
                            {exams.map((exam) => (
                                <option key={exam}>{exam}</option>
                            ))}
                        </select>
                    </Field>
                    <Field label="Board" error={form.errors.board}>
                        <select
                            className="field"
                            value={form.data.board}
                            required={boardRequired}
                            onChange={(event) => form.setData('board', event.target.value)}
                        >
                            <option value="">Select board</option>
                            {boards.map((board) => (
                                <option key={board}>{board}</option>
                            ))}
                        </select>
                    </Field>
                    <Field label="Year" error={form.errors.year}>
                        <input
                            className="field"
                            type="number"
                            min={1990}
                            max={2100}
                            value={form.data.year}
                            onChange={(event) =>
                                form.setData('year', event.target.value ? Number(event.target.value) : '')
                            }
                            required
                        />
                    </Field>
                    <Field label="Subject" error={form.errors.subject_id}>
                        <select
                            className="field"
                            value={form.data.subject_id}
                            onChange={(event) => form.setData('subject_id', Number(event.target.value))}
                            required
                        >
                            {subjects.map((subject) => (
                                <option key={subject.id} value={subject.id}>
                                    {subject.name_en} ({subject.slug})
                                </option>
                            ))}
                        </select>
                    </Field>
                    <Field label="Paper / paper code" error={form.errors.paper_code}>
                        <input
                            className="field"
                            value={form.data.paper_code}
                            onChange={(event) => form.setData('paper_code', event.target.value)}
                            placeholder="Optional"
                        />
                    </Field>
                    <Field label="Rights basis" error={form.errors.rights_basis}>
                        <select
                            className="field"
                            value={form.data.rights_basis}
                            disabled={!canEditRights}
                            onChange={(event) => form.setData('rights_basis', event.target.value)}
                        >
                            {rightsBases.map((basis) => (
                                <option key={basis} value={basis}>
                                    {basis.replaceAll('_', ' ')}
                                </option>
                            ))}
                        </select>
                    </Field>
                </div>

                <Field label="Original paper URL" error={form.errors.source_url}>
                    <input
                        className="field"
                        type="url"
                        value={form.data.source_url}
                        disabled={!canEditRights}
                        onChange={(event) => form.setData('source_url', event.target.value)}
                        placeholder="https://..."
                        required
                    />
                </Field>
                <Field label="Original file SHA-256" error={form.errors.source_hash}>
                    <input
                        className="field font-mono"
                        minLength={64}
                        maxLength={64}
                        value={form.data.source_hash}
                        disabled={!canEditRights}
                        onChange={(event) => form.setData('source_hash', event.target.value.trim())}
                        placeholder="64 hexadecimal characters"
                        required
                    />
                </Field>
                <Field label="Rights evidence reference" error={form.errors.rights_reference}>
                    <textarea
                        className="field"
                        rows={3}
                        value={form.data.rights_reference}
                        disabled={!canEditRights}
                        onChange={(event) => form.setData('rights_reference', event.target.value)}
                        placeholder="License URL, permission letter reference, or public-domain evidence"
                        required
                    />
                </Field>

                <div className="grid gap-4 sm:grid-cols-2">
                    <Field label="Rights status" error={form.errors.rights_status}>
                        <select
                            className="field"
                            value={form.data.rights_status}
                            disabled={!canPublish}
                            onChange={(event) => form.setData('rights_status', event.target.value)}
                        >
                            {rightsStatuses.map((status) => (
                                <option key={status}>{status}</option>
                            ))}
                        </select>
                        {!canPublish && (
                            <span className="mt-1 block text-xs text-mute">
                                A question reviewer manages reuse rights and their evidence.
                            </span>
                        )}
                    </Field>
                    <Field label="Rights verified at (Bangladesh time)" error={form.errors.rights_verified_at}>
                        <input
                            className="field"
                            type="datetime-local"
                            value={form.data.rights_verified_at}
                            disabled={!canEditRights}
                            required={form.data.rights_status === 'authorized'}
                            onChange={(event) => form.setData('rights_verified_at', event.target.value)}
                        />
                    </Field>
                </div>

                {paper && (
                    <p className="rounded-lg bg-warn-soft p-3 text-sm text-warn">
                        Exam, board, year, and subject are locked once questions have been linked. The source key is
                        always immutable so reseeding can safely match this record.
                    </p>
                )}
                {form.errors.exam && <p className="text-sm text-bad">{form.errors.exam}</p>}
                <div className="flex flex-wrap items-center gap-3">
                    <button type="submit" className="btn-pri" disabled={form.processing}>
                        {form.processing ? 'Saving…' : paper ? 'Save paper' : 'Create paper'}
                    </button>
                    {paper && (
                        <Link href={`/admin/question-papers/${paper.id}`} className="btn-soft">
                            Cancel
                        </Link>
                    )}
                    {!paper && (
                        <Link href="/admin/question-papers" className="btn-soft">
                            Cancel
                        </Link>
                    )}
                </div>
            </form>
        </AdminLayout>
    );
}

function Field({ label, error, children }: { label: string; error: string | undefined; children: ReactNode }) {
    return (
        <label className="block space-y-1 text-sm font-medium">
            <span>{label}</span>
            {children}
            {error && <span className="block text-sm text-bad">{error}</span>}
        </label>
    );
}
