export interface PaymentFilter {
    method: string;
    from: string;
    to: string;
}

/** Method and days, for the lists of payments and of money received. */
export function PaymentFilters({
    ways,
    filters,
    onChange,
}: {
    ways: { key: string; name: string }[];
    filters: PaymentFilter;
    onChange: (change: Partial<PaymentFilter>) => void;
}) {
    return (
        <div className="mt-3 grid grid-cols-2 gap-3 sm:max-w-2xl sm:grid-cols-[1.4fr_1fr_1fr]">
            <label className="col-span-2 block text-sm sm:col-span-1">
                Method
                <select
                    className="field mt-1"
                    value={filters.method}
                    onChange={(e) => onChange({ method: e.target.value })}
                >
                    <option value="">All methods</option>
                    {ways.map((w) => (
                        <option key={w.key} value={w.key}>
                            {w.name}
                        </option>
                    ))}
                </select>
            </label>
            <label className="block text-sm">
                From
                <input
                    type="date"
                    className="field mt-1"
                    value={filters.from}
                    max={filters.to || undefined}
                    onChange={(e) => onChange({ from: e.target.value })}
                />
            </label>
            <label className="block text-sm">
                To
                <input
                    type="date"
                    className="field mt-1"
                    value={filters.to}
                    min={filters.from || undefined}
                    onChange={(e) => onChange({ to: e.target.value })}
                />
            </label>
        </div>
    );
}
