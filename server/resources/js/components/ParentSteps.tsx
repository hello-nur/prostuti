const steps: [string, string][] = [
    [
        'Your child signs in to Prostuti, opens Profile and finds “For your parents”.',
        'সন্তান প্রস্তুতিতে ঢুকে প্রোফাইল পাতায় “অভিভাবকের জন্য” অংশটি খুলবে।',
    ],
    [
        'They send you the link there, or read you the 8-letter code.',
        'সেখান থেকে লিংকটি আপনাকে পাঠাবে, অথবা ৮ অক্ষরের কোডটি বলবে।',
    ],
    [
        'Open your own free parent account, enter the code and press Link.',
        'নিজের ফ্রি অভিভাবক অ্যাকাউন্ট খুলে কোডটি দিয়ে “যুক্ত করুন” চাপুন।',
    ],
];

/** The three steps that connect a parent to a child. */
export default function ParentSteps() {
    return (
        <ol className="mt-3 space-y-3">
            {steps.map(([en, bn], i) => (
                <li key={en} className="flex gap-3">
                    <span className="grid size-7 shrink-0 place-items-center rounded-full bg-pri-soft text-sm font-bold text-pri">
                        {i + 1}
                    </span>
                    <span>
                        {en}
                        <span className="block text-mute">{bn}</span>
                    </span>
                </li>
            ))}
        </ol>
    );
}
