// A flat picture for each page of the menu, in the same style as SubjectArt. Only this fixed drawing code goes into the SVG.
const pictures: Record<string, string> = {
    '/dashboard#subjects':
        '<rect x="8" y="42" width="46" height="12" rx="3" fill="#ef476f"/>' +
        '<rect x="12" y="45" width="38" height="6" rx="2" fill="#fff"/>' +
        '<rect x="12" y="28" width="44" height="12" rx="3" fill="#3a6df0"/>' +
        '<rect x="16" y="31" width="36" height="6" rx="2" fill="#fff"/>' +
        '<rect x="9" y="14" width="42" height="12" rx="3" fill="#ffb627"/>' +
        '<rect x="13" y="17" width="34" height="6" rx="2" fill="#fff"/>',
    '/exam-plan':
        '<rect x="8" y="12" width="48" height="44" rx="7" fill="#178a5e"/>' +
        '<rect x="13" y="24" width="38" height="27" rx="4" fill="#fff"/>' +
        '<path d="M20 8v9M44 8v9" stroke="#0f6b48" stroke-width="5" stroke-linecap="round"/>' +
        '<path d="M19 31h5M29.500 31h5M40 31h5M19 39h5" stroke="#9ed9c0" stroke-width="4" stroke-linecap="round"/>' +
        '<circle cx="43" cy="44" r="10" fill="#ffb627"/>' +
        '<path d="M38.500 44l3 3.500 6-6.500" stroke="#fff" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
    '/plus':
        '<circle cx="32" cy="27" r="19" fill="#ffb627"/>' +
        '<path d="M21 42l-5 15 9-3 5 5 4-13zM43 42l5 15-9-3-5 5-4-13z" fill="#ef476f"/>' +
        '<circle cx="32" cy="27" r="14" fill="#ffd76f"/>' +
        '<path d="M32 19v16M24 27h16" stroke="#8a5a00" stroke-width="5" stroke-linecap="round"/>',
    '/admission':
        '<path d="M8 26 32 9l24 17z" fill="#8a5cf0"/>' +
        '<rect x="11" y="28" width="42" height="24" fill="#f1eaff"/>' +
        '<path d="M17 29v22M27 29v22M37 29v22M47 29v22" stroke="#cbb8f7" stroke-width="5"/>' +
        '<rect x="7" y="50" width="50" height="7" rx="3" fill="#5a3aa8"/>' +
        '<circle cx="32" cy="20" r="3.5" fill="#fff"/>' +
        '<circle cx="48" cy="46" r="10" fill="#22b07d"/>' +
        '<path d="M43.5 46l3 3.5 6-6.5" stroke="#fff" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
    '/admission/medical':
        '<path d="M32 58 9 35a14 14 0 0 1 20-20l3 3 3-3a14 14 0 0 1 20 20z" fill="#ef476f"/>' +
        '<path d="M32 24v20M22 34h20" stroke="#fff" stroke-width="7" stroke-linecap="round"/>' +
        '<circle cx="50" cy="50" r="9" fill="#3a6df0"/>' +
        '<path d="M46 50l3 3.500 5.500-6" stroke="#fff" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
    '/books':
        '<rect x="12" y="7" width="40" height="50" rx="6" fill="#178a5e"/>' +
        '<rect x="12" y="7" width="9" height="50" rx="4" fill="#0f6b48"/>' +
        '<rect x="26" y="16" width="20" height="12" rx="3" fill="#fff"/>' +
        '<path d="M28 38h16M28 45h10" stroke="#9ed9c0" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>' +
        '<path d="M40 7h7v16l-3.5-3-3.5 3z" fill="#ffb627"/>',
    '/bank':
        '<path d="M6 18c9-5 18-4 26 2v36c-8-6-17-7-26-2z" fill="#22b07d"/>' +
        '<path d="M58 18c-9-5-18-4-26 2v36c8-6 17-7 26-2z" fill="#178a5e"/>' +
        '<path d="M11 20c7-3 13-2 18 1v28c-6-3-12-4-18-2z" fill="#fff"/>' +
        '<path d="M53 20c-7-3-13-2-18 1v28c6-3 12-4 18-2z" fill="#eafaf2"/>' +
        '<path d="M15 28c4-1 7-1 10 1M15 36c4-1 7-1 10 1" stroke="#9ed9c0" stroke-width="2.8" stroke-linecap="round" fill="none"/>' +
        '<path d="M41 31a4 4 0 1 1 5 4c-1 .5-1.5 1-1.5 3" stroke="#ef476f" stroke-width="3" stroke-linecap="round" fill="none"/>' +
        '<circle cx="44.5" cy="43" r="2" fill="#ef476f"/>',
    '/papers':
        '<rect x="16" y="6" width="38" height="46" rx="5" fill="#c9d6f7"/>' +
        '<rect x="9" y="12" width="38" height="46" rx="5" fill="#3a6df0"/>' +
        '<rect x="14" y="18" width="28" height="34" rx="3" fill="#fff"/>' +
        '<path d="M19 26h18M19 33h18M19 40h11" stroke="#9db3ee" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>' +
        '<circle cx="46" cy="48" r="10" fill="#ef476f"/>' +
        '<path d="M41.5 48l3 3.5 6-6.5" stroke="#fff" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
    '/creative':
        '<rect x="9" y="9" width="38" height="48" rx="6" fill="#8a5cf0"/>' +
        '<rect x="14" y="15" width="28" height="36" rx="3" fill="#fff"/>' +
        '<path d="M19 23h18M19 30h18M19 37h10" stroke="#cbb8f7" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>' +
        '<path d="M34 48 52 24l7 5-18 24-9 4z" fill="#ffb627"/><path d="m52 24 3-4 7 5-3 4z" fill="#ef476f"/>',
    '/lab':
        '<path d="M24 8h16v16l15 25a6 6 0 0 1-5 9H14a6 6 0 0 1-5-9l15-25z" fill="#cdeaf7"/>' +
        '<path d="M18 36h28l9 14a6 6 0 0 1-5 8H14a6 6 0 0 1-5-8z" fill="#8a5cf0"/>' +
        '<rect x="20" y="5" width="24" height="7" rx="3.5" fill="#3a6df0"/>' +
        '<circle cx="26" cy="47" r="4" fill="#fff"/><circle cx="37" cy="43" r="3" fill="#ffd76f"/><circle cx="40" cy="52" r="2.5" fill="#fff"/>',
    '/jobs':
        '<path d="M24 18v-5a5 5 0 0 1 5-5h6a5 5 0 0 1 5 5v5" stroke="#8a4b16" stroke-width="5" fill="none"/>' +
        '<rect x="6" y="17" width="52" height="38" rx="6" fill="#c9742b"/>' +
        '<path d="M6 23a6 6 0 0 1 6-6h40a6 6 0 0 1 6 6v9c-16 7-36 7-52 0z" fill="#e79445"/>' +
        '<rect x="27" y="31" width="10" height="9" rx="2.5" fill="#ffd76f"/>',
    '/tutor':
        '<path d="M8 12h48a6 6 0 0 1 6 6v24a6 6 0 0 1-6 6H32L18 60V48H8a6 6 0 0 1-6-6V18a6 6 0 0 1 6-6z" fill="#18a0c9"/>' +
        '<circle cx="22" cy="29" r="4.5" fill="#fff"/><circle cx="42" cy="29" r="4.5" fill="#fff"/>' +
        '<path d="M24 38c5 4 11 4 16 0" stroke="#fff" stroke-width="3.5" stroke-linecap="round" fill="none"/>' +
        '<path d="M32 12V5" stroke="#18a0c9" stroke-width="4"/><circle cx="32" cy="5" r="4" fill="#ffb627"/>',
    '/ask':
        '<path d="M8 8h48a5 5 0 0 1 5 5v28a5 5 0 0 1-5 5H34L20 58V46H8a5 5 0 0 1-5-5V13a5 5 0 0 1 5-5z" fill="#22b07d"/>' +
        '<path d="M25 21a7 7 0 1 1 10 6c-2 1-3 2-3 5" stroke="#fff" stroke-width="4.5" stroke-linecap="round" stroke-linejoin="round" fill="none"/>' +
        '<circle cx="32" cy="39" r="2.8" fill="#fff"/>',
    '/snap':
        '<rect x="6" y="17" width="52" height="38" rx="8" fill="#3a6df0"/>' +
        '<path d="M22 17l4-8h12l4 8z" fill="#2450b8"/><circle cx="32" cy="36" r="13" fill="#fff"/>' +
        '<circle cx="32" cy="36" r="8" fill="#18a0c9"/><circle cx="29" cy="33" r="2.6" fill="#fff"/>' +
        '<circle cx="50" cy="25" r="3" fill="#ffb627"/>',
    '/current-affairs':
        '<rect x="6" y="10" width="46" height="46" rx="5" fill="#c9d6e6"/>' +
        '<rect x="6" y="10" width="40" height="46" rx="5" fill="#fff" stroke="#7f95ab" stroke-width="3"/>' +
        '<rect x="13" y="18" width="26" height="8" rx="2" fill="#ef476f"/>' +
        '<rect x="13" y="31" width="12" height="12" rx="2" fill="#ffb627"/>' +
        '<path d="M30 33h9M30 40h9M14 49h25" stroke="#9db1c5" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
    '/ielts/writing':
        '<rect x="8" y="8" width="40" height="48" rx="6" fill="#18a0c9"/>' +
        '<rect x="13" y="14" width="30" height="36" rx="3" fill="#fff"/>' +
        '<path d="M18 23h20M18 31h14" stroke="#a9dcea" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>' +
        '<path d="M34 46 50 26l7 6-16 20-9 3z" fill="#ef476f"/>',
    '/ielts/speaking':
        '<rect x="23" y="5" width="18" height="33" rx="9" fill="#ef476f"/>' +
        '<rect x="23" y="5" width="8" height="33" rx="4" fill="#ff7a95"/>' +
        '<path d="M14 28a18 18 0 0 0 36 0M32 46v10M22 57h20" stroke="#5a6fd6" stroke-width="5" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
    '/mistakes':
        '<circle cx="32" cy="32" r="25" fill="#ffd3dc"/>' +
        '<path d="M48 24a18 18 0 1 0 2 12" stroke="#ef476f" stroke-width="7" stroke-linecap="round" fill="none"/>' +
        '<path d="M53 12v15H38z" fill="#ef476f"/>' +
        '<path d="m24 33 6 6 11-12" stroke="#22b07d" stroke-width="6" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
    '/ai-practice':
        '<path d="M28 6l5.5 15.5L49 27l-15.5 5.5L28 48l-5.5-15.5L7 27l15.5-5.5z" fill="#8a5cf0"/>' +
        '<path d="M49 38l3 8 8 3-8 3-3 8-3-8-8-3 8-3z" fill="#ffb627"/>' +
        '<path d="M51 5l2 5 5 2-5 2-2 5-2-5-5-2 5-2z" fill="#ef476f"/>',
    '/bookmarks':
        '<path d="M14 6h36a4 4 0 0 1 4 4v48L32 45 10 58V10a4 4 0 0 1 4-4z" fill="#3a6df0"/>' +
        '<path d="M32 14l4.5 9 10 1.5-7.2 7 1.7 9.9-9-4.7-9 4.7 1.7-9.9-7.2-7 10-1.5z" fill="#ffc542"/>',
    '/friends':
        '<circle cx="22" cy="23" r="11" fill="#8a5cf0"/>' +
        '<path d="M4 56c0-12 8-19 18-19s18 7 18 19z" fill="#8a5cf0"/>' +
        '<circle cx="44" cy="27" r="9.5" fill="#ffb627"/>' +
        '<path d="M28 57c0-11 7-17 16-17s16 6 16 17z" fill="#ffb627"/>',
    '/groups':
        '<rect x="6" y="10" width="52" height="44" rx="9" fill="#0b5d45"/>' +
        '<path d="M15 21h.01M27 21h.01M39 21h.01M51 21h.01" stroke="#ffc542" stroke-width="7" stroke-linecap="round"/>' +
        '<circle cx="22" cy="38" r="6" fill="#ffb627"/><circle cx="42" cy="38" r="6" fill="#8a5cf0"/>' +
        '<path d="M11 54c0-6 5-9 11-9s10 3 10 9zM32 54c0-6 4-9 10-9s11 3 11 9z" fill="#fff"/>',
    '/chats':
        '<path d="M10 6h32a6 6 0 0 1 6 6v18a6 6 0 0 1-6 6H22L10 46V36a6 6 0 0 1-6-6V12a6 6 0 0 1 6-6z" fill="#3a6df0"/>' +
        '<circle cx="16" cy="21" r="3" fill="#fff"/><circle cx="26" cy="21" r="3" fill="#fff"/><circle cx="36" cy="21" r="3" fill="#fff"/>' +
        '<path d="M52 24a8 8 0 0 1 8 8v12a8 8 0 0 1-8 8v8l-10-8H30a8 8 0 0 1-8-8v-4h20a10 10 0 0 0 10-10z" fill="#22b07d"/>',
    '/quests':
        '<path d="M20 34 12 60l11-4 6 6 5-24zM44 34l8 26-11-4-6 6-5-24z" fill="#ef476f"/>' +
        '<circle cx="32" cy="26" r="21" fill="#ffb627"/><circle cx="32" cy="26" r="15" fill="#ffe3a1"/>' +
        '<path d="M25 26l5 5.5 10-11" stroke="#b3680a" stroke-width="5" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
    '/school-battle':
        '<rect x="10" y="26" width="44" height="30" rx="3" fill="#ef8f5a"/>' +
        '<path d="M6 27 32 9l26 18z" fill="#ef476f"/>' +
        '<rect x="27" y="40" width="10" height="16" rx="2" fill="#7a2f1a"/>' +
        '<rect x="15" y="34" width="7" height="8" rx="1.5" fill="#fff"/>' +
        '<rect x="42" y="34" width="7" height="8" rx="1.5" fill="#fff"/>' +
        '<path d="M32 9V3" stroke="#7a2f1a" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>' +
        '<path d="M32 2h11l-3 3.5 3 3.5H32z" fill="#22b07d"/>',
    '/tests/new':
        '<rect x="8" y="8" width="38" height="50" rx="7" fill="#3a6df0"/>' +
        '<rect x="14" y="15" width="26" height="37" rx="3" fill="#fff"/>' +
        '<circle cx="20" cy="23" r="3" fill="#22b07d"/><circle cx="20" cy="33" r="3" fill="#cdd8f5"/>' +
        '<circle cx="20" cy="43" r="3" fill="#22b07d"/>' +
        '<path d="M26 23h10M26 33h10M26 43h6" stroke="#9db3ee" stroke-width="3" stroke-linecap="round"/>' +
        '<circle cx="45" cy="45" r="14" fill="#ffb627"/><circle cx="45" cy="45" r="9.5" fill="#fff"/>' +
        '<path d="M45 39v6l4 3" stroke="#22312b" stroke-width="2.8" stroke-linecap="round" fill="none"/>',
    '/exams':
        '<circle cx="32" cy="34" r="24" fill="#ef476f"/><circle cx="32" cy="34" r="17" fill="#fff"/>' +
        '<circle cx="32" cy="34" r="10" fill="#ef476f"/><circle cx="32" cy="34" r="4" fill="#fff"/>' +
        '<path d="M32 34 52 12" stroke="#5a3a1e" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" fill="none"/>' +
        '<path d="M48 9l9-5-1 7 6 1-6 8-7-1z" fill="#ffb627"/>',
    '/exam-calendar':
        '<rect x="7" y="11" width="50" height="46" rx="7" fill="#8a5cf0"/>' +
        '<rect x="7" y="24" width="50" height="33" rx="6" fill="#f1eaff"/>' +
        '<path d="M20 6v10M44 6v10" stroke="#5a3aa8" stroke-width="5" stroke-linecap="round" stroke-linejoin="round" fill="none"/>' +
        '<circle cx="20" cy="34" r="4" fill="#cbb8f7"/><circle cx="32" cy="34" r="4" fill="#cbb8f7"/>' +
        '<circle cx="44" cy="34" r="4" fill="#ef476f"/><circle cx="20" cy="46" r="4" fill="#cbb8f7"/>' +
        '<circle cx="32" cy="46" r="4" fill="#cbb8f7"/>',
    '/tests':
        '<rect x="10" y="9" width="44" height="49" rx="6" fill="#d08a4a"/>' +
        '<rect x="15" y="16" width="34" height="37" rx="3" fill="#fff"/>' +
        '<rect x="23" y="5" width="18" height="10" rx="4" fill="#7f95ab"/>' +
        '<path d="M20 26l3 3 5-6M20 40l3 3 5-6" stroke="#22b07d" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>' +
        '<path d="M34 26h10M34 40h10" stroke="#c3cfdb" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
    '/results':
        '<circle cx="32" cy="24" r="19" fill="#3a6df0"/><circle cx="32" cy="24" r="13" fill="#fff"/>' +
        '<path d="M22 38 16 60l9-4 7 5 7-5 9 4-6-22z" fill="#2450b8"/>' +
        '<path d="M26 24l4.5 5 8-9" stroke="#22b07d" stroke-width="4.5" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
    '/progress':
        '<rect x="8" y="36" width="12" height="20" rx="3" fill="#ffb627"/>' +
        '<rect x="26" y="24" width="12" height="32" rx="3" fill="#3a6df0"/>' +
        '<rect x="44" y="11" width="12" height="45" rx="3" fill="#22b07d"/>' +
        '<path d="M8 27 24 15l9 5L48 5" stroke="#ef476f" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
    '/leaderboard':
        '<path d="M17 14H7c0 11 4 17 12 18M47 14h10c0 11-4 17-12 18" stroke="#e09a12" stroke-width="5" stroke-linecap="round" stroke-linejoin="round" fill="none"/>' +
        '<path d="M16 6h32v18a16 16 0 0 1-32 0z" fill="#ffb627"/>' +
        '<path d="M16 6h9v30a16 16 0 0 1-9-12z" fill="#ffcf66"/>' +
        '<rect x="28" y="38" width="8" height="10" rx="1" fill="#e09a12"/>' +
        '<rect x="18" y="47" width="28" height="10" rx="3" fill="#7a4a1e"/>',
    '/classes':
        '<rect x="5" y="8" width="54" height="36" rx="5" fill="#0f6b48"/>' +
        '<rect x="9" y="12" width="46" height="28" rx="3" fill="#178a5e"/>' +
        '<path d="M16 22h16M16 30h24" stroke="#c8eedd" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>' +
        '<circle cx="20" cy="50" r="7" fill="#ffb627"/><circle cx="44" cy="50" r="7" fill="#8a5cf0"/>',
    '/profile':
        '<rect x="5" y="12" width="54" height="42" rx="7" fill="#18a0c9"/>' +
        '<rect x="10" y="17" width="44" height="32" rx="4" fill="#fff"/>' +
        '<circle cx="22" cy="28" r="6" fill="#ffb627"/>' +
        '<path d="M12 46c0-8 4-11 10-11s10 3 10 11z" fill="#ffb627"/>' +
        '<path d="M38 27h11M38 35h8" stroke="#a9dcea" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" fill="none"/>',
};

export const hasMenuArt = (href: string) => href in pictures;

export default function MenuArt({ href, className = 'size-14' }: { href: string; className?: string }) {
    return (
        <svg
            viewBox="0 0 64 64"
            aria-hidden="true"
            className={`shrink-0 ${className}`}
            dangerouslySetInnerHTML={{ __html: pictures[href] }}
        />
    );
}
