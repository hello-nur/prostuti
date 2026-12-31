export interface Arrival {
    key: string;
    name: string;
    ai: boolean;
    visits: number;
    before: number;
}

export interface RobotVisit {
    name: string;
    agent: string;
    visits: number;
    last_path: string;
    last_at: string | null;
}

export interface Announced {
    pages: number;
    last_at: string | null;
}

const time = (iso: string) =>
    new Date(iso).toLocaleString('en-GB', {
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        hour: 'numeric',
        minute: '2-digit',
        timeZone: 'Asia/Dhaka',
    });

const number = (n: number) => n.toLocaleString('en-US');

/** Where visitors came from, and when search engines and AI robots last read the site. */
export default function SearchResults({
    arrivals,
    days,
    robots,
    announced,
}: {
    arrivals: Arrival[];
    days: number;
    robots: RobotVisit[];
    announced: Announced;
}) {
    const most = Math.max(1, ...arrivals.map((a) => a.visits));
    const total = arrivals.reduce((sum, a) => sum + a.visits, 0);
    const came = robots.filter((r) => r.last_at);
    const missing = robots.filter((r) => !r.last_at);

    return (
        <div className="grid gap-4 xl:grid-cols-2">
            <section className="card h-fit p-5">
                <h2 className="text-lg font-semibold">Where visitors came from</h2>
                <p className="mt-1 text-sm text-mute">
                    The last {days} days: {number(total)} visits that started with a link on another site. The smaller
                    number is the {days} days before. Some apps hide where a visitor came from, so the real numbers are
                    higher. Nothing here says who a visitor is.
                </p>
                <ul className="mt-4 space-y-3">
                    {arrivals.map((a) => (
                        <li key={a.key}>
                            <div className="flex items-baseline justify-between gap-3 text-sm">
                                <span className="font-medium">
                                    {a.name}
                                    {a.ai && <span className="chip ml-2 bg-pri-soft text-pri">AI</span>}
                                </span>
                                <span className="tabular-nums">
                                    {number(a.visits)}{' '}
                                    <span className="text-xs text-mute">
                                        <span className="sr-only">before: </span>
                                        {number(a.before)}
                                    </span>
                                </span>
                            </div>
                            <div className="mt-1 h-2 rounded-full bg-line" aria-hidden="true">
                                <div
                                    className="h-2 rounded-full bg-pri"
                                    style={{ width: `${(a.visits / most) * 100}%` }}
                                />
                            </div>
                        </li>
                    ))}
                </ul>
            </section>

            <div className="space-y-4">
                <section className="card p-5">
                    <h2 className="text-lg font-semibold">Pages Bing was told about</h2>
                    <p className="mt-1 text-sm">
                        {announced.last_at
                            ? `${number(announced.pages)} pages. Last told on ${time(announced.last_at)}.`
                            : 'None yet. The site tells Bing every hour when something changed.'}
                    </p>
                </section>
                <section className="card p-5">
                    <h2 className="text-lg font-semibold">Robots that read the site</h2>
                    <p className="mt-1 text-sm text-mute">
                        By the name each robot gives itself, which others can copy. Times are in Bangladesh.
                    </p>
                    {came.length === 0 && <p className="mt-3 text-sm">None has come since counting started.</p>}
                    <ul className="mt-2 divide-y divide-line">
                        {came.map((r) => (
                            <li key={r.agent} className="py-3 text-sm">
                                <div className="flex flex-wrap items-baseline justify-between gap-x-3">
                                    <span className="font-medium">
                                        {r.name} <span className="text-xs font-normal text-mute">{r.agent}</span>
                                    </span>
                                    <span>{time(r.last_at!)}</span>
                                </div>
                                <p className="text-xs break-all text-mute">
                                    Pages read: {number(r.visits)}. Last: {r.last_path}
                                </p>
                            </li>
                        ))}
                    </ul>
                    {missing.length > 0 && (
                        <p className="mt-3 border-t border-line pt-3 text-xs text-mute">
                            Not seen yet: {missing.map((r) => r.agent).join(', ')}
                        </p>
                    )}
                </section>
            </div>
        </div>
    );
}
