import { t } from '@/lib/lang';

// The pictures a student can pick for their profile. The server's list is Avatars in look/look.go; keep the two in step.
// Only the fixed drawing code below goes into the SVG.
const drawings: Record<string, { name: string; bg: string; art: string }> = {
    tiger: {
        name: t('Tiger'),
        bg: '#ffe2b8',
        art:
            '<circle cx="21" cy="24" r="9" fill="#f28c28"/><circle cx="59" cy="24" r="9" fill="#f28c28"/>' +
            '<circle cx="21" cy="24" r="4" fill="#fff"/><circle cx="59" cy="24" r="4" fill="#fff"/>' +
            '<circle cx="40" cy="43" r="25" fill="#f79a35"/><path d="M40 18v11M32 20l2 8M48 20l-2 8M16 40l8 2M16 48l8-1M64 40l-8 2M64 48l-8-1" stroke="#3a2415" stroke-width="3.5" stroke-linecap="round"/>' +
            '<ellipse cx="40" cy="53" rx="12" ry="9" fill="#fff"/><path d="M36 48h8l-4 4z" fill="#3a2415"/>' +
            '<path d="M40 52v3M34 56c3 3 9 3 12 0" stroke="#3a2415" stroke-width="2" fill="none" stroke-linecap="round"/><circle cx="28" cy="40" r="3.6" fill="#1d2622"/>' +
            '<circle cx="52" cy="40" r="3.6" fill="#1d2622"/>',
    },
    owl: {
        name: t('Owl'),
        bg: '#d9e6ff',
        art:
            '<path d="M18 20l12 6h20l12-6-2 26a20 20 0 0 1-40 0z" fill="#5a6fd6"/><circle cx="30" cy="38" r="11" fill="#fff"/>' +
            '<circle cx="50" cy="38" r="11" fill="#fff"/><path d="M35 46h10l-5 8z" fill="#ffb627"/>' +
            '<path d="M31 61c5 3 13 3 18 0" stroke="#c3cdf7" stroke-width="3" stroke-linecap="round" fill="none"/><circle cx="30" cy="38" r="5" fill="#1d2622"/>' +
            '<circle cx="50" cy="38" r="5" fill="#1d2622"/>',
    },
    panda: {
        name: t('Panda'),
        bg: '#d5f3e3',
        art:
            '<circle cx="21" cy="23" r="9" fill="#26332d"/><circle cx="59" cy="23" r="9" fill="#26332d"/>' +
            '<circle cx="40" cy="43" r="25" fill="#fff"/><ellipse cx="29" cy="40" rx="7" ry="8.5" fill="#26332d" transform="rotate(20 29 40)"/>' +
            '<ellipse cx="51" cy="40" rx="7" ry="8.5" fill="#26332d" transform="rotate(-20 51 40)"/><circle cx="30" cy="40" r="3" fill="#fff"/>' +
            '<circle cx="50" cy="40" r="3" fill="#fff"/><path d="M36 50h8l-4 4z" fill="#26332d"/>' +
            '<path d="M34 57c3 3 9 3 12 0" stroke="#26332d" stroke-width="2.4" fill="none" stroke-linecap="round"/>',
    },
    elephant: {
        name: t('Elephant'),
        bg: '#ffe0ea',
        art:
            '<circle cx="16" cy="38" r="14" fill="#7f95ab"/><circle cx="64" cy="38" r="14" fill="#7f95ab"/>' +
            '<circle cx="16" cy="38" r="8" fill="#f4a9bd"/><circle cx="64" cy="38" r="8" fill="#f4a9bd"/>' +
            '<circle cx="40" cy="38" r="20" fill="#9db1c5"/><path d="M40 42v18c0 5 8 5 8 0" stroke="#7f95ab" stroke-width="9" stroke-linecap="round" fill="none"/>' +
            '<circle cx="31" cy="36" r="3.6" fill="#1d2622"/><circle cx="49" cy="36" r="3.6" fill="#1d2622"/>',
    },
    frog: {
        name: t('Frog'),
        bg: '#fff0c2',
        art:
            '<circle cx="25" cy="25" r="11" fill="#4fbf62"/><circle cx="55" cy="25" r="11" fill="#4fbf62"/>' +
            '<ellipse cx="40" cy="46" rx="27" ry="21" fill="#5fd074"/><circle cx="25" cy="25" r="7" fill="#fff"/>' +
            '<circle cx="55" cy="25" r="7" fill="#fff"/><path d="M25 50c8 9 22 9 30 0" stroke="#1f6b35" stroke-width="3.5" stroke-linecap="round" fill="none"/>' +
            '<circle cx="20" cy="46" r="4" fill="#ff9eb0"/><circle cx="60" cy="46" r="4" fill="#ff9eb0"/>' +
            '<circle cx="25" cy="25" r="3.6" fill="#1d2622"/><circle cx="55" cy="25" r="3.6" fill="#1d2622"/>',
    },
    cat: {
        name: t('Cat'),
        bg: '#e9ddff',
        art:
            '<path d="M17 18l16 8h14l16-8v26a23 23 0 0 1-46 0z" fill="#5b4a72"/><path d="M22 26l7 4-7 5zM58 26l-7 4 7 5z" fill="#f4a9bd"/>' +
            '<circle cx="29" cy="41" r="5.5" fill="#ffe27a"/><circle cx="51" cy="41" r="5.5" fill="#ffe27a"/>' +
            '<path d="M36 49h8l-4 4z" fill="#f4a9bd"/><path d="M34 56c3 2 9 2 12 0M12 48l10 1M12 55l10-2M68 48l-10 1M68 55l-10-2" stroke="#d9cdec" stroke-width="2" stroke-linecap="round" fill="none"/>' +
            '<circle cx="29" cy="41" r="2.6" fill="#1d2622"/><circle cx="51" cy="41" r="2.6" fill="#1d2622"/>',
    },
};

export const avatarName = (icon: string) => drawings[icon]?.name ?? icon;

/** A drawn face, or nothing for a name this version of the site does not know. */
export default function AvatarArt({ icon, className = 'size-9' }: { icon: string; className?: string }) {
    const drawing = drawings[icon];
    if (!drawing) return null;

    return (
        <svg
            viewBox="0 0 80 80"
            aria-hidden="true"
            className={`block shrink-0 rounded-full ${className}`}
            style={{ background: drawing.bg }}
            dangerouslySetInnerHTML={{ __html: drawing.art }}
        />
    );
}
