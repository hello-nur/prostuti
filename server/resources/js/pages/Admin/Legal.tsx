import { useForm } from '@inertiajs/react';
import { useState } from 'react';
import LegalText, { legalLook, type LegalPageName, type LegalVersion } from '@/components/LegalText';
import AdminLayout from '@/layouts/AdminLayout';

/** A text that was shown at some time. The first of each page shows now, and the last is the one the site came with. */
interface Version extends LegalVersion {
    by: string;
    built_in: boolean;
}

const tabs: { page: LegalPageName; label: string }[] = [
    { page: 'privacy', label: 'Privacy policy' },
    { page: 'terms', label: 'Terms of use' },
];

const day = (iso: string) =>
    new Date(iso).toLocaleDateString('en-GB', {
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        timeZone: 'Asia/Dhaka',
    });

export default function Legal({ pages }: { pages: Record<LegalPageName, Version[]> }) {
    const [open, setOpen] = useState<LegalPageName>('privacy');

    return (
        <AdminLayout title="Privacy policy and terms">
            <h1 className="text-2xl font-bold">Privacy policy and terms · গোপনীয়তা নীতি ও শর্তাবলি</h1>
            <p className="mt-1 max-w-3xl text-sm text-mute">
                What you save here shows at once on the website, and in the app when someone opens these pages.
            </p>
            <div className="mt-4 flex gap-2">
                {tabs.map((tab) => (
                    <button
                        key={tab.page}
                        type="button"
                        aria-pressed={open === tab.page}
                        className={open === tab.page ? 'btn-pri' : 'btn-soft'}
                        onClick={() => setOpen(tab.page)}
                    >
                        {tab.label}
                    </button>
                ))}
            </div>
            {/* Both stay on the page, so changing tabs loses nothing. */}
            {tabs.map((tab) => (
                <div key={tab.page} hidden={open !== tab.page}>
                    <Editor page={tab.page} label={tab.label} versions={pages[tab.page]} />
                </div>
            ))}
        </AdminLayout>
    );
}

function Editor({ page, label, versions }: { page: LegalPageName; label: string; versions: Version[] }) {
    const now = versions[0];
    const form = useForm({ page, body_en: now.body_en, body_bn: now.body_bn });
    const { data, setData, errors } = form;
    const [bangla, setBangla] = useState(false);
    const body = bangla ? 'body_bn' : 'body_en';
    const changed = data.body_en.trim() !== now.body_en || data.body_bn.trim() !== now.body_bn;

    return (
        <form
            className="mt-4 space-y-4"
            onSubmit={(e) => {
                e.preventDefault();
                form.put('/admin/legal', { preserveScroll: true });
            }}
        >
            <div className="card flex flex-wrap items-center gap-3 p-4">
                <p className="text-sm">
                    <span className="font-semibold">Showing now:</span>{' '}
                    {now.built_in
                        ? 'the text the site came with'
                        : `saved ${day(now.updated_at)} by ${now.by || 'a removed account'}`}
                </p>
                <a href={`/${page}`} target="_blank" rel="noreferrer" className="text-sm text-pri">
                    Open the page ↗
                </a>
                <div className="ml-auto flex items-center gap-3">
                    {changed && <span className="text-sm text-warn">Not saved yet</span>}
                    <button className="btn-pri" disabled={form.processing || !changed}>
                        Save {label.toLowerCase()}
                    </button>
                </div>
            </div>

            <div className="grid gap-4 xl:grid-cols-2">
                <section className="card h-fit space-y-3 p-5">
                    <div className="flex gap-2">
                        {[false, true].map((bn) => (
                            <button
                                key={String(bn)}
                                type="button"
                                aria-pressed={bangla === bn}
                                className={`${bangla === bn ? 'btn-pri' : 'btn-soft'} py-1.5`}
                                onClick={() => setBangla(bn)}
                            >
                                {bn ? 'বাংলা' : 'English'}
                            </button>
                        ))}
                    </div>
                    <textarea
                        key={body}
                        className="field text-sm leading-relaxed"
                        aria-label={`${label}, ${bangla ? 'Bangla' : 'English'}`}
                        rows={24}
                        maxLength={60000}
                        value={data[body]}
                        placeholder={bangla ? 'এখানে বাংলা লেখা দিন' : ''}
                        onChange={(e) => setData(body, e.target.value)}
                    />
                    {(errors.body_en || errors.body_bn) && (
                        <p className="text-sm text-bad">{errors.body_en || errors.body_bn}</p>
                    )}
                    {bangla && !data.body_bn.trim() && (
                        <p className="text-sm text-warn">While this is empty, Bangla readers see the English text.</p>
                    )}
                    <ul className="space-y-1 text-xs text-mute">
                        <li>
                            Start a heading with <code>##</code> and a space, and a bullet with <code>-</code> and a
                            space. Leave an empty line between paragraphs.
                        </li>
                        <li>
                            <code>**words**</code> makes bold, <code>[words](https://…)</code> a link, and{' '}
                            <code>{'{site}'}</code> writes the website’s name.
                        </li>
                        {page === 'terms' && (
                            <li>
                                Keep <code>{'{#paid-plans}'}</code> after the paid plans heading: the payment page links
                                to it. Readers do not see it.
                            </li>
                        )}
                        <li>The date and the contact details from Notice and contacts are added for you.</li>
                    </ul>
                </section>

                <section className="card h-fit p-5">
                    <p className="text-xs font-semibold text-mute">Preview</p>
                    <div className={`max-h-[44rem] overflow-y-auto ${legalLook}`}>
                        <h1 className="mt-2 text-2xl font-bold">{label}</h1>
                        <LegalText text={data[body] || data.body_en} bangla={bangla && data.body_bn !== ''} />
                    </div>
                </section>
            </div>

            {versions.length > 1 && (
                <section className="card p-5">
                    <h2 className="font-semibold">Earlier texts</h2>
                    <p className="text-sm text-mute">
                        Bring one back into the editor. It shows to readers after you save.
                    </p>
                    <ul className="mt-3 divide-y divide-line">
                        {versions.slice(1).map((v, i) => (
                            <li key={i} className="flex flex-wrap items-center gap-3 py-2 text-sm">
                                <span>
                                    {v.built_in
                                        ? 'The text the site came with'
                                        : `Saved ${day(v.updated_at)} by ${v.by || 'a removed account'}`}
                                </span>
                                <button
                                    type="button"
                                    className="btn-soft ml-auto py-1.5"
                                    onClick={() => setData({ page, body_en: v.body_en, body_bn: v.body_bn })}
                                >
                                    Use this text
                                </button>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
        </form>
    );
}
