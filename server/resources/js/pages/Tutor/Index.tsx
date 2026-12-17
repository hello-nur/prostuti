import { router, useForm } from '@inertiajs/react';
import { useEffect, useRef } from 'react';
import MathText from '@/components/MathText';
import AppLayout from '@/layouts/AppLayout';

interface Message {
    id: number;
    role: 'user' | 'assistant';
    content: string;
}

export default function Index({
    messages,
    enabled,
    limit,
    used,
}: {
    messages: Message[];
    enabled: boolean;
    limit: number;
    used: number;
}) {
    const form = useForm({ message: '' });
    const end = useRef<HTMLDivElement>(null);
    const left = limit > 0 ? Math.max(0, limit - used) : null;

    useEffect(() => end.current?.scrollIntoView({ block: 'end' }), [messages.length, form.processing]);

    const send = () => {
        if (!form.data.message.trim()) return;
        form.post('/tutor/messages', { preserveScroll: true, onSuccess: () => form.reset() });
    };

    return (
        <AppLayout title="AI tutor">
            <div className="mx-auto flex max-w-2xl flex-col">
                <div className="flex flex-wrap items-end justify-between gap-3">
                    <div>
                        <h1 className="text-2xl font-bold">AI tutor</h1>
                        <p className="mt-1 text-sm text-mute">
                            Ask about anything in your syllabus, in Bangla or English. The tutor explains step by step.
                            Check important facts in your textbook.
                        </p>
                    </div>
                    {messages.length > 0 && (
                        <button
                            type="button"
                            className="text-sm text-mute hover:text-bad"
                            onClick={() => {
                                if (window.confirm('Clear this chat?'))
                                    router.delete('/tutor/messages', { preserveScroll: true });
                            }}
                        >
                            New chat
                        </button>
                    )}
                </div>

                {!enabled ? (
                    <p className="card mt-6 p-6 text-center text-mute">The AI tutor is turned off right now.</p>
                ) : (
                    <>
                        <div className="mt-6 space-y-3" aria-live="polite">
                            {messages.length === 0 && (
                                <p className="card p-5 text-sm text-mute">
                                    Try: “Explain Newton's third law with an everyday example” or “সালোকসংশ্লেষণ কীভাবে
                                    হয়?”
                                </p>
                            )}
                            {messages.map((m) => (
                                <div
                                    key={m.id}
                                    className={`max-w-[85%] rounded-2xl px-4 py-3 text-sm leading-relaxed ${
                                        m.role === 'user' ? 'ml-auto bg-pri text-pri-ink' : 'card'
                                    }`}
                                >
                                    <MathText text={m.content} />
                                </div>
                            ))}
                            {form.processing && <div className="card w-fit px-4 py-3 text-sm text-mute">Thinking…</div>}
                            <div ref={end} />
                        </div>

                        <form
                            className="sticky bottom-[var(--tabbar)] mt-4 border-t border-line bg-bg py-3"
                            onSubmit={(e) => {
                                e.preventDefault();
                                send();
                            }}
                        >
                            <div className="flex gap-2">
                                <textarea
                                    className="field min-h-12 resize-none"
                                    rows={2}
                                    maxLength={2000}
                                    aria-label="Your question"
                                    placeholder="Type your question…"
                                    value={form.data.message}
                                    onChange={(e) => form.setData('message', e.target.value)}
                                    onKeyDown={(e) => {
                                        if (e.key === 'Enter' && !e.shiftKey) {
                                            e.preventDefault();
                                            send();
                                        }
                                    }}
                                />
                                <button className="btn-pri self-end" disabled={form.processing || left === 0}>
                                    Ask
                                </button>
                            </div>
                            {form.errors.message && <p className="mt-1 text-sm text-bad">{form.errors.message}</p>}
                            {left !== null && <p className="mt-1 text-xs text-mute">{left} questions left today.</p>}
                        </form>
                    </>
                )}
            </div>
        </AppLayout>
    );
}
