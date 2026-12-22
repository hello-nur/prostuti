import { t } from '@/lib/lang';

const steps = [
    t('Your child signs in to Prostuti, opens Profile and finds “For your parents”.'),
    t('They send you the link there, or read you the 8-letter code.'),
    t('Open your own free parent account, enter the code and press Link.'),
];

/** The three steps that connect a parent to a child. */
export default function ParentSteps() {
    return (
        <ol className="mt-3 space-y-3">
            {steps.map((step, i) => (
                <li key={step} className="flex gap-3">
                    <span className="grid size-7 shrink-0 place-items-center rounded-full bg-pri-soft text-sm font-bold text-pri">
                        {i + 1}
                    </span>
                    <span>{step}</span>
                </li>
            ))}
        </ol>
    );
}
