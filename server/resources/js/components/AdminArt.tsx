import Icon from '@/components/Icon';
import MenuArt from '@/components/MenuArt';
import type { AdminPage, Tone } from '@/lib/adminMenu';

export const tones: Record<Tone, string> = {
    green: 'bg-pri-soft text-pri',
    amber: 'bg-warn-soft text-warn',
    red: 'bg-bad-soft text-bad',
    blue: 'bg-sky-soft text-sky',
    purple: 'bg-grape-soft text-grape',
};

// Admin pages that share the picture of the student page they fill.
const shared: Record<string, string> = {
    '/admin/questions': '/bank',
    '/admin/review': '/tests',
    '/admin/ai': '/ai-practice',
    '/admin/syllabus': '/dashboard#subjects',
    '/admin/exams': '/exams',
    '/admin/admission': '/admission',
    '/admin/question-papers': '/papers',
    '/admin/users': '/friends',
    '/admin/board': '/ask',
    '/admin/chats': '/chats',
    '/admin/classes': '/classes',
    '/admin/lab': '/lab',
    '/teacher': '/creative',
    '/admin/official': '/current-affairs',
    '/admin/success': '/progress',
};

// Flat pictures for the other main admin pages, in the style of MenuArt. Only this fixed drawing code goes into the SVG.
const pictures: Record<string, string> = {
    '/admin/reports':
        '<rect x="12" y="6" width="6" height="53" rx="3" fill="#7a4a1e"/>' +
        '<path d="M18 9c12-6 20 6 36 0v27c-16 6-24-6-36 0z" fill="#ef476f"/>' +
        '<path d="M36 15v9" stroke="#fff" stroke-width="5" stroke-linecap="round"/><circle cx="36" cy="31" r="2.8" fill="#fff"/>',
    '/admin/coverage':
        '<rect x="7" y="9" width="50" height="12" rx="6" fill="#c9d6e6"/><rect x="7" y="9" width="42" height="12" rx="6" fill="#22b07d"/>' +
        '<rect x="7" y="27" width="50" height="12" rx="6" fill="#c9d6e6"/><rect x="7" y="27" width="26" height="12" rx="6" fill="#ffb627"/>' +
        '<rect x="7" y="45" width="50" height="12" rx="6" fill="#c9d6e6"/><rect x="7" y="45" width="13" height="12" rx="6" fill="#ef476f"/>',
    '/admin/coming-soon':
        '<path d="M8 14c9-4 17-3 24 2v40c-7-5-15-6-24-2z" fill="#3a6df0"/><path d="M56 14c-9-4-17-3-24 2v40c7-5 15-6 24-2z" fill="#7fa3f7"/>' +
        '<circle cx="46" cy="44" r="15" fill="#ffb627"/><path d="M46 35v9l6 4" stroke="#fff" stroke-width="4.5" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
    '/admin/notices':
        '<path d="M17 40h11l5 17a3 3 0 0 1-3 3h-5a3 3 0 0 1-3-2z" fill="#b3680a"/>' +
        '<path d="M10 23h17v20H10a5 5 0 0 1-5-5V28a5 5 0 0 1 5-5z" fill="#3a6df0"/>' +
        '<path d="M27 23 48 9v48L27 43z" fill="#ffb627"/><rect x="45" y="6" width="7" height="54" rx="3.5" fill="#ef476f"/>' +
        '<path d="M56 26c4 4 4 10 0 14" stroke="#ef476f" stroke-width="4" stroke-linecap="round" fill="none"/>',
    '/admin/campaigns':
        '<rect x="4" y="14" width="50" height="37" rx="6" fill="#18a0c9"/>' +
        '<path d="M6 18l23 18 23-18" stroke="#fff" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" fill="none"/>' +
        '<circle cx="50" cy="47" r="12" fill="#22b07d"/>' +
        '<path d="M44 47h11M50.5 42l5 5-5 5" stroke="#fff" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
    '/admin/tickets':
        '<circle cx="32" cy="32" r="26" fill="#ef476f"/>' +
        '<path d="M26 6.7a26 26 0 0 1 12 0V20H26zM26 57.3a26 26 0 0 0 12 0V44H26zM6.7 26a26 26 0 0 0 0 12H20V26zM57.3 26a26 26 0 0 1 0 12H44V26z" fill="#fff"/>' +
        '<circle cx="32" cy="32" r="13" fill="#ffd3dc"/><circle cx="32" cy="32" r="9" fill="#8a5cf0"/>',
    '/admin/settings?section=site':
        '<path d="M32 5v54M5 32h54M13 13l38 38M51 13 13 51" stroke="#5a6fd6" stroke-width="11" stroke-linecap="round"/>' +
        '<circle cx="32" cy="32" r="20" fill="#5a6fd6"/><circle cx="32" cy="32" r="11" fill="#fff"/><circle cx="32" cy="32" r="6" fill="#ffb627"/>',
    '/admin/student-portal':
        '<rect x="15" y="4" width="34" height="56" rx="7" fill="#178a5e"/><rect x="19" y="10" width="26" height="42" rx="3" fill="#fff"/>' +
        '<rect x="22" y="14" width="20" height="10" rx="2.5" fill="#ffc542"/><rect x="22" y="28" width="9" height="9" rx="2.5" fill="#3a6df0"/>' +
        '<rect x="33" y="28" width="9" height="9" rx="2.5" fill="#ef476f"/><rect x="22" y="40" width="9" height="9" rx="2.5" fill="#8a5cf0"/>' +
        '<rect x="33" y="40" width="9" height="9" rx="2.5" fill="#22b07d"/>',
    '/admin/roles':
        '<path d="M32 4l23 8v18c0 15-10 25-23 30C19 55 9 45 9 30V12z" fill="#8a5cf0"/>' +
        '<path d="M32 4l23 8v18c0 15-10 25-23 30z" fill="#6f42d6"/>' +
        '<circle cx="32" cy="27" r="8" fill="#ffc542"/><path d="M32 32v14M32 42h6" stroke="#ffc542" stroke-width="5" stroke-linecap="round"/>',
};

/** The picture of an admin page, or its icon on a coloured square when it has none. */
export default function AdminArt({ page, small = false }: { page: AdminPage; small?: boolean }) {
    const size = small ? 'size-9' : 'size-13';
    if (!small && page.href in shared) return <MenuArt href={shared[page.href]} className={size} />;
    if (!small && page.href in pictures) {
        return (
            <svg
                viewBox="0 0 64 64"
                aria-hidden="true"
                className={`shrink-0 ${size}`}
                dangerouslySetInnerHTML={{ __html: pictures[page.href] }}
            />
        );
    }
    return (
        <span
            className={`grid shrink-0 place-items-center ${size} ${small ? 'rounded-lg' : 'rounded-2xl'} ${tones[page.tone]}`}
        >
            <Icon name={page.icon} className={small ? 'size-5' : 'size-7'} />
        </span>
    );
}
