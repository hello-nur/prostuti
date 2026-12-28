import AvatarArt, { avatarName } from '@/components/AvatarArt';
import { Avatar } from '@/components/SiteNav';
import { t } from '@/lib/lang';
import type { AuthUser } from '@/types';

/** The drawn pictures a person can pick for themselves, or "none" for their letter or Google photo. */
export default function PictureChoice({
    user,
    avatars,
    value,
    error,
    onChange,
}: {
    user: AuthUser;
    avatars: string[];
    value: string;
    error?: string;
    onChange: (icon: string) => void;
}) {
    return (
        <fieldset className="mt-5">
            <legend className="mb-2 font-semibold">{t('Choose your picture')}</legend>
            <div className="flex flex-wrap gap-2">
                {['none', ...avatars].map((icon) => {
                    const name = icon === 'none' ? t('My own letter or photo') : avatarName(icon);
                    return (
                        <label key={icon} title={name} className="cursor-pointer">
                            <input
                                type="radio"
                                name="avatar_icon"
                                className="peer sr-only"
                                checked={value === icon}
                                onChange={() => onChange(icon)}
                                aria-label={name}
                            />
                            <span className="block rounded-full border-4 border-transparent p-0.5 peer-checked:border-pri peer-focus-visible:ring-2 peer-focus-visible:ring-pri/40">
                                {icon === 'none' ? (
                                    <Avatar
                                        user={{
                                            ...user,
                                            avatar_icon: null,
                                        }}
                                        className="size-13 text-xl"
                                    />
                                ) : (
                                    <AvatarArt icon={icon} className="size-13" />
                                )}
                            </span>
                        </label>
                    );
                })}
            </div>
            {error && <p className="mt-1 text-sm text-bad">{error}</p>}
        </fieldset>
    );
}
