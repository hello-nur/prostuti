/** One numbered step of a form that a teacher fills in from top to bottom. */
export function Step({ n, title, children }: { n: number; title: string; children: React.ReactNode }) {
    return (
        <fieldset className="card p-5">
            <legend className="contents">
                <span className="mb-3 flex items-center gap-3 text-lg font-semibold">
                    <span className="grid size-7 place-items-center rounded-full bg-pri-soft text-sm font-bold text-pri">
                        {n}
                    </span>
                    {title}
                </span>
            </legend>
            {children}
        </fieldset>
    );
}

/** The look of a button that picks one answer of a step. */
export const choice = (on: boolean) =>
    `rounded-xl border px-4 py-2.5 text-sm font-semibold transition-colors outline-none focus-visible:ring-2 focus-visible:ring-pri/40 ${
        on ? 'border-pri bg-pri-soft text-pri' : 'border-line bg-card hover:border-pri/50'
    }`;
