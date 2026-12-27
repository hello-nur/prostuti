import Icon from '@/components/Icon';
import { t } from '@/lib/lang';
import { featureName, planName } from './text';
import type { PlanFeature, PlanView } from './types';

/** What everyone has without paying. */
const always = {
    student: [
        t('Practice with answers and explanations'),
        t('Mock tests, live exams and past papers'),
        t('Books, mistakes to review, and progress'),
    ],
    teacher: [
        t('Classes, homework and marks'),
        t('Question papers with an answer sheet'),
        t('Written answers to read and mark'),
    ],
};

const Yes = () => (
    <span className="grid size-6 place-items-center rounded-full bg-ok-soft text-ok">
        <Icon name="check" className="size-4" />
        <span className="sr-only">{t('Included')}</span>
    </span>
);

const No = () => (
    <span className="text-mute">
        <span aria-hidden="true">–</span>
        <span className="sr-only">{t('Not included')}</span>
    </span>
);

function Value({ feature, amount }: { feature: PlanFeature; amount: number }) {
    if (!feature.count) return amount ? <Yes /> : <No />;
    if (feature.no_limit && amount === 0) return <span className="text-sm font-semibold">{t('No limit')}</span>;
    if (amount === 0) return <No />;
    return <span className="font-semibold tabular-nums">{amount.toLocaleString('en-US')}</span>;
}

/** Free and paid side by side, with only what the plan really adds under today's settings. */
export default function PlanTable({ view }: { view: PlanView }) {
    const cell = 'w-22 p-3 text-center align-middle sm:w-36';
    const box = 'flex min-h-6 items-center justify-center';

    return (
        <section className="mt-8" aria-labelledby="compare">
            <h2 id="compare" className="font-display text-2xl font-bold">
                {t('What is in each plan')}
            </h2>
            <div className="card mt-3 overflow-hidden">
                <table className="w-full table-fixed text-left">
                    <thead>
                        <tr className="border-b border-line">
                            <th scope="col" className="p-3 text-sm font-medium text-mute sm:px-5">
                                <span className="sr-only">{t('What you get')}</span>
                            </th>
                            <th scope="col" className={`${cell} font-semibold`}>
                                {t('Free')}
                            </th>
                            <th scope="col" className={`${cell} bg-pri-soft font-semibold text-pri`}>
                                {planName[view.plan]}
                            </th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-line">
                        {view.features.map((f) => (
                            <tr key={f.key}>
                                <th scope="row" className="p-3 text-sm font-medium sm:px-5 sm:text-base">
                                    {featureName[f.key] ?? f.key}
                                </th>
                                <td className={cell}>
                                    <span className={box}>
                                        <Value feature={f} amount={f.free} />
                                    </span>
                                </td>
                                <td className={`${cell} bg-pri-soft/60`}>
                                    <span className={box}>
                                        <Value feature={f} amount={f.paid} />
                                    </span>
                                </td>
                            </tr>
                        ))}
                        {always[view.plan].map((text) => (
                            <tr key={text}>
                                <th scope="row" className="p-3 text-sm font-normal text-mute sm:px-5 sm:text-base">
                                    {text}
                                </th>
                                <td className={cell}>
                                    <span className={box}>
                                        <Yes />
                                    </span>
                                </td>
                                <td className={`${cell} bg-pri-soft/60`}>
                                    <span className={box}>
                                        <Yes />
                                    </span>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </section>
    );
}
