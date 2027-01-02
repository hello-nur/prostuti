import { useState } from 'react';
import { banglaDay } from '@/components/admission';

// The facts of the 2026-27 circular of the Directorate General of Medical Education (25 November 2026). Change them
// together with the unit's questions, minutes and split when the next circular comes.
const session = '2026-27';
const pass = 40;
const gpaNeeded = 8.5;
const lessFor = [
    { key: 'none', marks: 0, name: 'কোনোটিই নয়' },
    { key: 'again', marks: 3, name: 'আগের বছর এইচএসসি পাস করেছি' },
    { key: 'admitted', marks: 5, name: 'আগের শিক্ষাবর্ষে সরকারি মেডিকেল বা ডেন্টালে ভর্তি হয়েছি' },
] as const;

const mbbs: [number, string[]][] = [
    [
        225,
        [
            'ঢাকা',
            'চট্টগ্রাম',
            'রাজশাহী',
            'ময়মনসিংহ',
            'সিলেট এমএজি ওসমানী',
            'শের-ই-বাংলা (বরিশাল)',
            'রংপুর',
            'স্যার সলিমুল্লাহ (ঢাকা)',
            'শহীদ সোহরাওয়ার্দী (ঢাকা)',
        ],
    ],
    [220, ['শহীদ জিয়াউর রহমান (বগুড়া)']],
    [200, ['কুমিল্লা', 'দিনাজপুর', 'ফরিদপুর', 'খুলনা']],
    [125, ['গোপালগঞ্জ', 'শহীদ তাজউদ্দীন আহমদ (গাজীপুর)', 'মানিকগঞ্জ', 'টাঙ্গাইল']],
    [
        100,
        [
            'কক্সবাজার',
            'নোয়াখালী',
            'পাবনা',
            'যশোর',
            'কুষ্টিয়া',
            'সাতক্ষীরা',
            'শহীদ সৈয়দ নজরুল ইসলাম (কিশোরগঞ্জ)',
            'জামালপুর',
            'পটুয়াখালী',
            'সিরাজগঞ্জ',
            'মুগদা (ঢাকা)',
        ],
    ],
    [75, ['রাঙ্গামাটি', 'নীলফামারী', 'সুনামগঞ্জ']],
    [50, ['হবিগঞ্জ', 'চাঁদপুর', 'মাগুরা', 'নওগাঁ', 'নেত্রকোনা', 'ঠাকুরগাঁও', 'নরসিংদী', 'সরকারি কর্মচারী হাসপাতাল (ঢাকা)']],
];
const bds: [number, string[]][] = [
    [110, ['ঢাকা ডেন্টাল কলেজ']],
    [60, ['চট্টগ্রাম মেডিকেল, ডেন্টাল ইউনিট']],
    [59, ['রাজশাহী মেডিকেল, ডেন্টাল ইউনিট']],
    [56, ['শহীদ সোহরাওয়ার্দী মেডিকেল, ডেন্টাল ইউনিট']],
    [
        52,
        [
            'সিলেট এমএজি ওসমানী, ডেন্টাল ইউনিট',
            'ময়মনসিংহ, ডেন্টাল ইউনিট',
            'রংপুর, ডেন্টাল ইউনিট',
            'শের-ই-বাংলা, ডেন্টাল ইউনিট',
            'স্যার সলিমুল্লাহ, ডেন্টাল ইউনিট',
        ],
    ],
];
const colleges = (list: [number, string[]][]) => list.reduce((n, [, names]) => n + names.length, 0);
const seats = (list: [number, string[]][]) => list.reduce((n, [each, names]) => n + each * names.length, 0);

/** Said above the past questions of the medical unit, since the site has those of one subject only. */
export const pastNote =
    'এখন শুধু জীববিজ্ঞানের প্রশ্ন আছে, তাই এগুলো পুরো প্রশ্নপত্র নয়। 2025-26 থেকে এমবিবিএস ও বিডিএস এক পরীক্ষায় হয়, আগে আলাদা হতো।';

/** Said in place of the exam's dates once the last test is off the calendar. */
export const noDateNote =
    'শিক্ষাবর্ষ 2026-27 এর পরীক্ষা হয়েছে 18 ডিসেম্বর 2026। পরের পরীক্ষার তারিখ এখনো ঘোষণা হয়নি, ঘোষণা হলে এখানে দেখাবে।';

/** What the circular says: marks, who may apply, the merit score and the seats. */
export default function MedicalInfo({ parts }: { parts: { name: string; count: number }[] }) {
    return (
        <section className="mt-5 space-y-4" aria-label="পরীক্ষার তথ্য">
            <div className="card p-5">
                <h2 className="text-lg font-semibold">নম্বর বণ্টন</h2>
                <p className="mt-1 text-sm text-mute">
                    এমবিবিএস ও বিডিএস একই পরীক্ষা: 100টি এমসিকিউ, 100 নম্বর, 1 ঘণ্টা 15 মিনিট। প্রতিটি ভুলে 0.25 কাটা যায়, পাস নম্বর{' '}
                    {pass}।
                </p>
                <ul className="mt-4 space-y-2.5">
                    {parts.map((p) => (
                        <li key={p.name} className="text-sm">
                            <span className="flex justify-between gap-3 font-medium">
                                <span>{p.name}</span>
                                <b className="tabular-nums">{p.count}</b>
                            </span>
                            <span className="mt-1 block h-2 rounded-full bg-line">
                                <span className="block h-2 rounded-full bg-pri" style={{ width: `${p.count * 2}%` }} />
                            </span>
                        </li>
                    ))}
                </ul>
                <p className="mt-3 text-sm text-mute">
                    বিজ্ঞপ্তিতে সাধারণ জ্ঞান, পেশাগত দক্ষতা ও মানবিক গুণাবলি মিলিয়ে 15 নম্বর। এর ভেতরের ভাগটি আমাদের অনুমান।
                </p>
            </div>

            <Score />

            <div className="card p-5">
                <h2 className="text-lg font-semibold">কারা আবেদন করতে পারে</h2>
                <ul className="mt-2 list-disc space-y-1.5 pl-5">
                    <li>বাংলাদেশের নাগরিক, বিজ্ঞান বিভাগে পদার্থবিজ্ঞান, রসায়ন ও জীববিজ্ঞানসহ পাস।</li>
                    <li>এইচএসসি 2025 বা 2026 সালে, এসএসসি 2023 সালের আগে নয়।</li>
                    <li>এসএসসি ও এইচএসসির জিপিএ মিলে অন্তত 8.50, এইচএসসির জীববিজ্ঞানে অন্তত 3.50।</li>
                    <li>
                        পার্বত্য জেলা ও ক্ষুদ্র নৃগোষ্ঠীর প্রার্থীদের জিপিএ মিলে অন্তত 8.00, কোনোটি 3.00-এর কম নয়, জীববিজ্ঞানে অন্তত
                        3.00।
                    </li>
                </ul>
            </div>

            <Seats title="সরকারি মেডিকেল কলেজ (এমবিবিএস)" list={mbbs} />
            <Seats title="সরকারি ডেন্টাল কলেজ ও ইউনিট (বিডিএস)" list={bds} />

            <p className="text-sm text-mute">
                সব তথ্য শিক্ষাবর্ষ {session}-এর, স্বাস্থ্য শিক্ষা অধিদপ্তরের {banglaDay('2026-11-25')} তারিখের বিজ্ঞপ্তি থেকে। 2027-28
                এর তারিখ ও নিয়ম এখনো প্রকাশ হয়নি, বদলাতে পারে।{' '}
                <a
                    href="https://dgme.gov.bd"
                    target="_blank"
                    rel="noopener noreferrer"
                    className="font-medium text-pri hover:underline"
                >
                    অধিদপ্তরের ওয়েবসাইট ↗
                </a>
            </p>
        </section>
    );
}

/** A number typed with Bangla or English digits, or null while it is empty or out of range. */
function read(text: string, most: number): number | null {
    const plain = text.replace(/[০-৯]/g, (d) => String('০১২৩৪৫৬৭৮৯'.indexOf(d))).trim();
    const n = Number(plain);
    return plain === '' || Number.isNaN(n) || n < 0 || n > most ? null : n;
}

const round = (n: number) => String(Math.round(n * 100) / 100);

function Score() {
    const [ssc, setSsc] = useState('');
    const [hsc, setHsc] = useState('');
    const [test, setTest] = useState('');
    const [less, setLess] = useState<(typeof lessFor)[number]['key']>('none');
    const a = read(ssc, 5);
    const b = read(hsc, 5);
    const marks = read(test, 100);
    const cut = lessFor.find((l) => l.key === less)!.marks;
    const fromGpa = a !== null && b !== null ? a * 8 + b * 12 : null;
    const boxes = [
        { label: 'এসএসসি জিপিএ', value: ssc, set: setSsc, ok: a !== null, hint: '0 থেকে 5' },
        { label: 'এইচএসসি জিপিএ', value: hsc, set: setHsc, ok: b !== null, hint: '0 থেকে 5' },
        { label: 'পরীক্ষার নম্বর', value: test, set: setTest, ok: marks !== null, hint: '0 থেকে 100' },
    ];

    return (
        <div className="card p-5">
            <h2 className="text-lg font-semibold">মেধা স্কোর হিসাব করো</h2>
            <p className="mt-1 text-sm text-mute">
                এসএসসি জিপিএ × 8 + এইচএসসি জিপিএ × 12 + পরীক্ষার নম্বর, মোট 200। মক টেস্টের নম্বর বসিয়েও দেখতে পারো।
            </p>
            <div className="mt-4 grid gap-3 sm:grid-cols-3">
                {boxes.map((x) => (
                    <label key={x.label} className="block text-sm font-medium">
                        {x.label}
                        <input
                            inputMode="decimal"
                            className="field mt-1"
                            value={x.value}
                            placeholder={x.hint}
                            aria-invalid={x.value !== '' && !x.ok}
                            onChange={(e) => x.set(e.target.value)}
                        />
                        {x.value !== '' && !x.ok && <span className="mt-1 block text-bad">{x.hint} এর মধ্যে লেখো</span>}
                    </label>
                ))}
            </div>
            <fieldset className="mt-4">
                <legend className="text-sm font-medium">কোনটি তোমার জন্য সত্যি?</legend>
                {lessFor.map((l) => (
                    <label key={l.key} className="flex min-h-11 cursor-pointer items-center gap-2.5 text-sm">
                        <input
                            type="radio"
                            name="less"
                            className="size-4.5 shrink-0 accent-[var(--color-pri)]"
                            checked={less === l.key}
                            onChange={() => setLess(l.key)}
                        />
                        <span>
                            {l.name}
                            {l.marks > 0 && <span className="text-mute"> ({l.marks} নম্বর কাটা)</span>}
                        </span>
                    </label>
                ))}
            </fieldset>
            <div role="status" className="mt-3 rounded-2xl bg-pri-soft p-4">
                {fromGpa === null ? (
                    <p className="text-sm text-mute">দুটি জিপিএ লিখলে হিসাব দেখাবে।</p>
                ) : (
                    <>
                        <p className="text-sm">
                            জিপিএ থেকে {round(fromGpa)}
                            {marks !== null && ` + পরীক্ষা ${round(marks)}`}
                            {cut > 0 && ` − ${cut}`}
                        </p>
                        <p className="text-2xl font-bold text-pri">
                            {marks === null
                                ? `সর্বোচ্চ হতে পারে ${round(fromGpa + 100 - cut)}`
                                : `${round(fromGpa + marks - cut)} / 200`}
                        </p>
                        {marks !== null && marks < pass && (
                            <p className="mt-1 text-sm font-medium text-bad">
                                পরীক্ষায় {pass} না পেলে পাস হয় না, তাই মেধাতালিকায় নাম আসে না।
                            </p>
                        )}
                        {a! + b! < gpaNeeded && (
                            <p className="mt-1 text-sm font-medium text-bad">
                                দুই জিপিএ মিলে {round(a! + b!)}, আবেদন করতে সাধারণত 8.50 লাগে।
                            </p>
                        )}
                    </>
                )}
            </div>
        </div>
    );
}

function Seats({ title, list }: { title: string; list: [number, string[]][] }) {
    return (
        <details className="card p-5">
            <summary className="cursor-pointer rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-pri/40">
                <h2 className="inline text-lg font-semibold">{title}</h2>
                <span className="mt-1 block text-sm text-mute">
                    {colleges(list)}টি প্রতিষ্ঠানে {seats(list)}টি আসন
                </span>
            </summary>
            <dl className="mt-3 divide-y divide-line">
                {list.map(([each, names]) => (
                    <div key={each} className="flex gap-4 py-3">
                        <dt className="w-16 shrink-0 text-center">
                            <b className="block text-xl text-pri">{each}</b>
                            <span className="text-xs text-mute">আসন করে</span>
                        </dt>
                        <dd className="min-w-0 flex-1 text-sm leading-relaxed">{names.join(', ')}</dd>
                    </div>
                ))}
            </dl>
        </details>
    );
}
