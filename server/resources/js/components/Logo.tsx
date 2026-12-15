export default function Logo({ className = '' }: { className?: string }) {
    return (
        <span className={`inline-flex items-center gap-2 whitespace-nowrap font-bold tracking-tight ${className}`}>
            <span className="grid size-8 place-items-center rounded-lg bg-pri text-base text-pri-ink">প্র</span>
            <span>
                Prostuti <span className="font-normal text-mute">প্রস্তুতি</span>
            </span>
        </span>
    );
}
