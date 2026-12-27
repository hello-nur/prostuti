import { coverOf, covers, emblems } from '@/components/group/look';
import { Cover, Emblem } from '@/components/group/GroupCover';
import { t } from '@/lib/lang';

export interface Setup {
    name: string;
    weekly_goal: number;
    public: boolean;
    approve_posts: boolean;
    about: string;
    rules: string;
    cover: string;
    emblem: string;
}

/** The fields a leader fills in to start a group and to change it later. */
export default function SetupFields({
    data,
    set,
    errors,
    canOpen,
    look = 'PROSTUTI',
}: {
    data: Setup;
    set: (change: Partial<Setup>) => void;
    errors: Partial<Record<string, string>>;
    /** Whether this leader may make the group public. */
    canOpen: boolean;
    /** The group's key for the preview of its cover. */
    look?: string;
}) {
    const kind = (open: boolean, title: string, text: string) => (
        <label
            className={`flex cursor-pointer items-start gap-3 rounded-xl border p-3 ${data.public === open ? 'border-pri bg-pri-soft' : 'border-line'} ${open && !canOpen ? 'opacity-60' : ''}`}
        >
            <input
                type="radio"
                name="group-kind"
                className="mt-1 accent-pri"
                checked={data.public === open}
                disabled={open && !canOpen}
                onChange={() => set({ public: open })}
            />
            <span>
                <b className="block">{title}</b>
                <span className="text-xs text-mute">{text}</span>
            </span>
        </label>
    );
    const problem = (field: string) => errors[field] && <span className="mt-1 block text-bad">{errors[field]}</span>;

    return (
        <div className="space-y-4 text-sm">
            <div className="overflow-hidden rounded-xl border border-line">
                <Cover look={{ key: look, cover: data.cover }} className="h-20" />
                <div className="flex items-center gap-3 px-3 pb-3">
                    <Emblem emblem={data.emblem} className="-mt-5 size-14 text-2xl" />
                    <b className="min-w-0 truncate pt-2">{data.name || t('Group name')}</b>
                </div>
            </div>
            <fieldset>
                <legend className="label">{t('Cover color')}</legend>
                <div className="flex flex-wrap gap-2">
                    {Object.entries(covers).map(([id, c]) => (
                        <button
                            key={id}
                            type="button"
                            aria-label={c.name}
                            aria-pressed={data.cover === id}
                            className={`size-9 rounded-full ring-offset-2 ring-offset-card ${data.cover === id ? 'ring-3 ring-pri' : ''}`}
                            style={{ background: coverOf(id).color }}
                            onClick={() => set({ cover: id })}
                        />
                    ))}
                </div>
            </fieldset>
            <fieldset>
                <legend className="label">{t('Group picture')}</legend>
                <div className="flex flex-wrap gap-1.5">
                    {Object.entries(emblems).map(([id, e]) => (
                        <button
                            key={id}
                            type="button"
                            aria-label={e.name}
                            aria-pressed={data.emblem === id}
                            className={`grid size-11 place-items-center rounded-xl border text-xl ${data.emblem === id ? 'border-pri bg-pri-soft' : 'border-line'}`}
                            onClick={() => set({ emblem: id })}
                        >
                            {e.art}
                        </button>
                    ))}
                </div>
            </fieldset>
            <label className="block">
                <span className="label">{t('Group name')}</span>
                <input
                    className="field"
                    maxLength={60}
                    required
                    value={data.name}
                    onChange={(e) => set({ name: e.target.value })}
                />
                {problem('name')}
            </label>
            <fieldset className="space-y-2">
                <legend className="label">{t('Who can join')}</legend>
                {kind(false, `🔒 ${t('Private')}`, t('Nobody finds it. You let each student in.'))}
                {kind(
                    true,
                    `🌐 ${t('Public')}`,
                    canOpen
                        ? t('Students of about your age find it and join at once. Posts stay inside the group.')
                        : t('Public groups are not open to you right now.'),
                )}
                {problem('public')}
            </fieldset>
            <label className="block">
                <span className="label">{t('About the group')}</span>
                <textarea
                    className="field"
                    rows={2}
                    maxLength={300}
                    placeholder={t('What do you study together?')}
                    value={data.about}
                    onChange={(e) => set({ about: e.target.value })}
                />
                {problem('about')}
            </label>
            <label className="block">
                <span className="label">{t('Your rules, one on each line')}</span>
                <textarea
                    className="field"
                    rows={4}
                    maxLength={1500}
                    placeholder={t('For example: Be kind. Study talk only.')}
                    value={data.rules}
                    onChange={(e) => set({ rules: e.target.value })}
                />
                <span className="mt-1 block text-xs text-mute">
                    {t('Members agree to your rules before they post. If you change them, everyone is asked again.')}
                </span>
                {problem('rules')}
            </label>
            <label className="flex items-start gap-3">
                <input
                    type="checkbox"
                    className="mt-0.5 size-5 accent-pri"
                    checked={data.approve_posts}
                    onChange={(e) => set({ approve_posts: e.target.checked })}
                />
                <span>
                    <b className="block">{t('Approve posts first')}</b>
                    <span className="text-xs text-mute">
                        {t('You or a moderator read each post before the group sees it.')}
                    </span>
                </span>
            </label>
            <label className="block">
                <span className="label">{t('Weekly XP goal')}</span>
                <input
                    type="number"
                    className="field"
                    min={50}
                    max={100000}
                    value={data.weekly_goal}
                    onChange={(e) => set({ weekly_goal: Number(e.target.value) })}
                />
                {problem('weekly_goal')}
            </label>
        </div>
    );
}
