import { Link, useForm } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Chapter, Subject } from '@/types';

const example = `# Equations of motion · গতির সমীকরণ
- v = u + at
- s = ut + ½at²
- v² = u² + 2as
## Force · বল
**Newton's second law:** F = ma`;

export default function Sheet({
    chapter,
    sheet,
    pdf,
    max,
}: {
    chapter: Chapter & { subject: Subject };
    sheet: string;
    pdf: string;
    max: number;
}) {
    const form = useForm({ sheet });

    return (
        <AdminLayout title="Formula sheet">
            <Link href="/admin/syllabus" className="text-sm text-pri hover:underline">
                ← Syllabus
            </Link>
            <h1 className="mt-2 text-2xl font-bold">Formula and summary sheet · সূত্র ও সারসংক্ষেপ</h1>
            <p className="mt-1 text-sm text-mute">
                {chapter.subject.name_en} · Chapter {chapter.number}: {chapter.name}. Students download it as a one-page
                PDF from the chapter page and the app. Longer sheets print smaller, so keep to the key formulas and
                facts.
            </p>

            <form
                className="card mt-6 p-4 text-sm"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put(`/admin/chapters/${chapter.id}/sheet`, { preserveScroll: true });
                }}
            >
                <label className="block">
                    <span className="font-medium">Sheet</span>
                    <span className="block text-xs text-mute">
                        Start a line with “# ” or “## ” for a heading and “- ” for a bullet. Wrap words in ** for bold.
                        Use ², ₂, θ, √, → and other signs as plain text. Leave it empty to hide the sheet.
                    </span>
                    <textarea
                        className="field mt-2 h-96 font-mono"
                        placeholder={example}
                        value={form.data.sheet}
                        onChange={(e) => form.setData('sheet', e.target.value)}
                    />
                </label>
                <p className={`mt-1 text-xs ${form.data.sheet.length > max ? 'text-bad' : 'text-mute'}`}>
                    {form.data.sheet.length} / {max} characters
                </p>
                {form.errors.sheet && <p className="mt-1 text-bad">{form.errors.sheet}</p>}
                <div className="mt-3 flex flex-wrap items-center gap-3">
                    <button className="btn-pri" disabled={form.processing}>
                        Save sheet
                    </button>
                    {sheet && (
                        <a href={pdf} target="_blank" rel="noreferrer" className="btn-soft">
                            Open the saved PDF
                        </a>
                    )}
                </div>
            </form>
        </AdminLayout>
    );
}
