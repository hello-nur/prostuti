import { Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { progressOf } from '@/components/AIHelp';
import { testTitle } from '@/components/format';
import Icon from '@/components/Icon';
import { focus } from '@/components/SiteNav';
import { say, t } from '@/lib/lang';
import { type Message, send } from '@/lib/notifications';
import type { AITask, SharedProps } from '@/types';

const names: Record<string, string> = {
    snap: t('Photo question'),
    marking: t('Marking your written answer'),
    writing: t('IELTS Writing score'),
    speaking: t('IELTS Speaking score'),
};

const nameOf = (task: AITask) =>
    task.kind === 'set'
        ? testTitle(task.title)
        : task.kind === 'tutor'
          ? t('AI tutor: {0}', task.title)
          : names[task.kind];

/** Messages already shown, kept over page visits so that none appears twice. */
const told = new Set<number>();

/**
 * What the AI is still doing for the student, on every page: they can leave a request and see when it is ready. It asks
 * the server only while something is on its way.
 */
export default function AIQueue() {
    const { props, url } = usePage<SharedProps>();
    const waiting = (props.aiPending ?? 0) > 0;
    const [tasks, setTasks] = useState<AITask[]>([]);
    const [ready, setReady] = useState<Message | null>(null);
    const [open, setOpen] = useState(false);

    useEffect(() => {
        if (!waiting) {
            setTasks([]);
            return;
        }
        let timer: ReturnType<typeof setTimeout>;
        let stopped = false;
        const look = async () => {
            const got =
                document.visibilityState === 'visible'
                    ? await send<{ tasks: AITask[]; done: Message[] }>('GET', '/ai-queue')
                    : null;
            if (stopped) return;
            if (got) {
                setTasks(got.tasks);
                const fresh = got.done.filter((m) => !told.has(m.id) && m.url !== url);
                const here = got.done.some((m) => !told.has(m.id) && m.url === url);
                got.done.forEach((m) => told.add(m.id));
                if (here) router.reload();
                else if (fresh[0]) {
                    setReady(fresh[0]);
                    // The bell counts the new message too.
                    router.reload({ only: ['auth'] });
                }
                if (got.tasks.length === 0) return;
            }
            timer = setTimeout(look, 4000);
        };
        void look();
        return () => {
            stopped = true;
            clearTimeout(timer);
        };
    }, [waiting, url]);

    // The page of a request shows its progress itself.
    const others = tasks.filter((task) => task.url !== url);
    if (others.length === 0 && !ready) return null;

    return (
        <div className="fixed right-4 bottom-[calc(var(--tabbar)+0.75rem)] z-40 flex w-[min(20rem,calc(100vw-2rem))] flex-col items-end gap-2 print:hidden">
            {ready && (
                <div role="status" className="card flex w-full items-start gap-2 border-pri p-3 text-sm shadow-lg">
                    <a href={`/inbox/${ready.id}`} className={`min-w-0 flex-1 rounded ${focus}`}>
                        <span className="block font-semibold">{say(ready.title_en, ready.title_bn)}</span>
                        <span className="block text-pri">{say(ready.body_en, ready.body_bn)}</span>
                    </a>
                    <button
                        type="button"
                        aria-label={t('Close')}
                        onClick={() => setReady(null)}
                        className={`grid size-8 shrink-0 place-items-center rounded-full hover:bg-pri-soft ${focus}`}
                    >
                        <Icon name="close" className="size-4" />
                    </button>
                </div>
            )}
            {others.length > 0 && open && (
                <ul id="ai-queue" className="card w-full divide-y divide-line text-sm shadow-lg">
                    {others.map((task) => (
                        <li key={task.kind + task.url}>
                            <Link href={task.url} className={`block rounded-lg p-3 hover:bg-pri-soft/60 ${focus}`}>
                                <span className="block truncate font-medium">{nameOf(task)}</span>
                                <span className="block text-mute">
                                    {task.count > 0 && `${t('{0} of {1} ready', task.ready, task.count)} · `}
                                    {progressOf(task)}
                                </span>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
            {others.length > 0 && (
                <button
                    type="button"
                    aria-expanded={open}
                    aria-controls="ai-queue"
                    onClick={() => setOpen(!open)}
                    className={`flex items-center gap-2 rounded-full border border-line bg-card px-4 py-2.5 text-sm font-semibold shadow-lg hover:bg-pri-soft ${focus}`}
                >
                    <span
                        aria-hidden
                        className="size-4 animate-spin rounded-full border-2 border-pri-soft border-t-pri"
                    />
                    {others.length === 1
                        ? t('AI is working on 1 request')
                        : t('AI is working on {0} requests', others.length)}
                </button>
            )}
        </div>
    );
}
