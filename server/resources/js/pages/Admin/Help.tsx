import { router, useForm } from '@inertiajs/react';
import { usePages } from '@/components/Pager';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import type { HelpArticle } from '@/types';

const blank = {
    slug: '',
    category: 'General',
    title_en: '',
    title_bn: '',
    body_en: '',
    body_bn: '',
    published: false,
    sort: 0,
};

export default function Help({ articles }: { articles: HelpArticle[] }) {
    const { shown, pager } = usePages(articles, 15);
    const [editing, setEditing] = useState<HelpArticle | null>(null);

    return (
        <AdminLayout title="Help articles">
            <h1 className="text-2xl font-bold">Help articles</h1>
            <p className="mt-1 text-sm text-mute">
                Published articles appear on the Help page (/help) and in the app, in Bangla and English.
            </p>

            <div className="mt-4 grid gap-6 xl:grid-cols-[460px_minmax(0,1fr)]">
                <ArticleForm key={editing?.id ?? 'new'} article={editing} onDone={() => setEditing(null)} />
                <div data-list>
                    <ul className="space-y-3">
                        {articles.length === 0 && <li className="card p-5 text-sm text-mute">No articles yet.</li>}
                        {shown.map((a) => (
                            <li key={a.id} className="card p-4">
                                <div className="flex flex-wrap items-center gap-2 text-xs text-mute">
                                    <span
                                        className={`chip ${a.published ? 'bg-ok-soft text-ok' : 'bg-line text-mute'}`}
                                    >
                                        {a.published ? 'Published' : 'Draft'}
                                    </span>
                                    <span>{a.category}</span>
                                    <span>· /help#{a.slug}</span>
                                    <span>· order {a.sort}</span>
                                </div>
                                <h2 className="mt-2 font-semibold">{a.title_en}</h2>
                                <p className="text-sm text-mute">{a.title_bn}</p>
                                <div className="mt-3 flex gap-2">
                                    <button className="btn-soft py-1.5" onClick={() => setEditing(a)}>
                                        Edit
                                    </button>
                                    <button
                                        className="btn-soft py-1.5 text-bad"
                                        onClick={() => {
                                            if (window.confirm(`Delete “${a.title_en}”?`))
                                                router.delete(`/admin/help-articles/${a.id}`, {
                                                    preserveScroll: true,
                                                });
                                        }}
                                    >
                                        Delete
                                    </button>
                                </div>
                            </li>
                        ))}
                    </ul>
                    {pager}
                </div>
            </div>
        </AdminLayout>
    );
}

function ArticleForm({ article, onDone }: { article: HelpArticle | null; onDone: () => void }) {
    const form = useForm(article ? { ...article } : { ...blank });
    const { data, setData, errors } = form;
    const field = (name: 'slug' | 'category' | 'title_en' | 'title_bn', label: string, placeholder = '') => (
        <label className="block text-sm font-medium">
            {label}
            <input
                className="field mt-1"
                placeholder={placeholder}
                value={data[name]}
                onChange={(e) => setData(name, e.target.value)}
            />
            {errors[name] && <span className="text-xs text-bad">{errors[name]}</span>}
        </label>
    );
    const body = (name: 'body_en' | 'body_bn', label: string) => (
        <label className="block text-sm font-medium">
            {label}
            <textarea
                className="field mt-1"
                rows={6}
                value={data[name]}
                onChange={(e) => setData(name, e.target.value)}
            />
            {errors[name] && <span className="text-xs text-bad">{errors[name]}</span>}
        </label>
    );

    return (
        <form
            className="card h-fit space-y-3 p-5"
            onSubmit={(e) => {
                e.preventDefault();
                const done = {
                    preserveScroll: true,
                    onSuccess: () => (article ? onDone() : form.reset()),
                };
                if (article) form.put(`/admin/help-articles/${article.id}`, done);
                else form.post('/admin/help-articles', done);
            }}
        >
            <h2 className="font-semibold">{article ? 'Edit article' : 'New article'}</h2>
            <div className="grid gap-3 sm:grid-cols-2">
                {field('slug', 'Web address', 'forgot-password')}
                {field('category', 'Category', 'Account')}
            </div>
            {field('title_en', 'Title (English)')}
            {field('title_bn', 'শিরোনাম (বাংলা)')}
            {body('body_en', 'Article (English)')}
            {body('body_bn', 'লেখা (বাংলা)')}
            <div className="flex flex-wrap items-center gap-4">
                <label className="flex items-center gap-2 text-sm">
                    <input
                        type="checkbox"
                        checked={data.published}
                        onChange={(e) => setData('published', e.target.checked)}
                    />
                    Published
                </label>
                <label className="flex items-center gap-2 text-sm">
                    Order
                    <input
                        type="number"
                        className="field w-20"
                        value={data.sort}
                        onChange={(e) => setData('sort', Number(e.target.value))}
                    />
                </label>
            </div>
            <div className="flex gap-2">
                <button className="btn-pri" disabled={form.processing}>
                    Save article
                </button>
                {article && (
                    <button type="button" className="btn-soft" onClick={onDone}>
                        Cancel
                    </button>
                )}
            </div>
        </form>
    );
}
