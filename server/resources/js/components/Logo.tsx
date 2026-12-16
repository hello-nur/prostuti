export default function Logo({ className = '', onBand = false }: { className?: string; onBand?: boolean }) {
    return (
        <span className={`inline-flex items-center gap-2 whitespace-nowrap font-bold tracking-tight ${className}`}>
            <span
                className={`grid size-8 place-items-center rounded-lg text-base ${
                    onBand ? 'bg-paper text-band' : 'bg-pri text-pri-ink'
                }`}
            >
                প্র
            </span>
            <span>
                Prostuti <span className={`font-normal ${onBand ? 'text-band-mute' : 'text-mute'}`}>প্রস্তুতি</span>
            </span>
        </span>
    );
}
