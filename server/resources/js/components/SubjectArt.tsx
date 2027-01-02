// The same flat subject illustrations as the Android app (web/art.js), so a subject looks alike on the phone and the website.
// Keep the two in step when a drawing changes. Letters here are in the page's own font, so none is loaded for them. Only fixed drawing code goes into the SVG; a subject's own glyph is escaped.

type Drawing = (g?: string, c?: string, bg?: string) => string;

const W = (bg: string, body: string) =>
    '<svg viewBox="0 0 120 90" aria-hidden="true" focusable="false" class="size-full"><circle cx="60" cy="47" r="42" fill="' +
    bg +
    '"/>' +
    body +
    '</svg>';
const T = (x: number, y: number, size: number, fill: string, txt: string, extra = '') =>
    '<text x="' +
    x +
    '" y="' +
    y +
    '" font-size="' +
    size +
    '" font-weight="700" fill="' +
    fill +
    '" text-anchor="middle"' +
    extra +
    '>' +
    txt +
    '</text>';

const ART: Record<string, Drawing> = {
    atom: () =>
        W(
            '#e6eeff',
            '<g fill="none" stroke="#3d6fe0" stroke-width="3"><ellipse cx="60" cy="47" rx="36" ry="12"/><ellipse cx="60" cy="47" rx="36" ry="12" transform="rotate(60 60 47)"/><ellipse cx="60" cy="47" rx="36" ry="12" transform="rotate(-60 60 47)"/></g>' +
                '<circle cx="60" cy="47" r="8" fill="#ff7a45"/><circle cx="96" cy="47" r="4.5" fill="#3d6fe0"/><circle cx="42" cy="16" r="4.5" fill="#22b07d"/><circle cx="42" cy="78" r="4.5" fill="#f2b400"/>',
        ),
    flask: () =>
        W(
            '#f4ebff',
            '<path d="M44 56h32l10 16a5 5 0 0 1-4.3 7.5H38.3A5 5 0 0 1 34 72z" fill="#b06ef0"/>' +
                '<path d="M52 16h16v22l18 32a6 6 0 0 1-5.2 9H39.2A6 6 0 0 1 34 70l18-32z" fill="none" stroke="#6a3fc0" stroke-width="3.5" stroke-linejoin="round"/>' +
                '<rect x="48" y="11" width="24" height="7" rx="3.5" fill="#6a3fc0"/><circle cx="58" cy="48" r="3.2" fill="#b06ef0"/><circle cx="65" cy="39" r="2.4" fill="#b06ef0"/><circle cx="56" cy="31" r="2" fill="#b06ef0"/>' +
                '<circle cx="92" cy="26" r="6" fill="#ffc93c"/><circle cx="26" cy="34" r="4" fill="#ff7a9a"/>',
        ),
    leaf: () =>
        W(
            '#e4f6e8',
            '<path d="M26 74C26 38 56 16 94 18c0 34-24 58-68 56z" fill="#3dbb6b"/>' +
                '<path d="M26 74L82 28M46 58l-3-14M56 50l12 2M64 42l-2-12M72 36l10 1" stroke="#e4f6e8" stroke-width="3" stroke-linecap="round" fill="none"/>' +
                '<circle cx="90" cy="68" r="13" fill="#ffd166" stroke="#e0a800" stroke-width="2.5"/><circle cx="92" cy="66" r="4.5" fill="#e07a00"/>',
        ),
    math: (g) =>
        W(
            '#fff2d6',
            '<path d="M20 76V24l50 52z" fill="#ff9f1c"/><path d="M28 68V44l24 24z" fill="#fff2d6"/>' +
                '<g stroke="#c46f00" stroke-width="2"><path d="M20 34h6M20 44h4M20 54h6M20 64h4"/></g>' +
                T(88, 62, 40, '#2b59c3', g || 'π') +
                '<circle cx="96" cy="20" r="5" fill="#ef476f"/><path d="M78 18h8M82 14v8" stroke="#22b07d" stroke-width="3" stroke-linecap="round"/>',
        ),
    laptop: () =>
        W(
            '#e2f4ff',
            '<rect x="28" y="18" width="64" height="44" rx="5" fill="#1f2a44"/><rect x="33" y="23" width="54" height="34" rx="2" fill="#2ec4f1"/>' +
                T(60, 46, 16, '#ffffff', '&lt;/&gt;') +
                '<path d="M16 66h88l-7 9H23z" fill="#9aa9bf"/><rect x="50" y="66" width="20" height="3" rx="1.5" fill="#6b7a90"/>',
        ),
    book: (g = '✦', c = '#0b5d45', bg = '#e3f1ea') =>
        W(
            bg,
            '<path d="M60 28C48 21 30 21 18 25v46c12-4 30-4 42 3z" fill="#fff" stroke="' +
                c +
                '" stroke-width="3" stroke-linejoin="round"/>' +
                '<path d="M60 28c12-7 30-7 42-3v46c-12-4-30-4-42 3z" fill="#fff" stroke="' +
                c +
                '" stroke-width="3" stroke-linejoin="round"/>' +
                T(39, 60, g.length > 1 ? 20 : 28, c, g) +
                '<path d="M70 38h22M70 47h22M70 56h16" stroke="' +
                c +
                '" stroke-width="3" stroke-linecap="round" opacity=".45"/>' +
                '<path d="M86 10l3 7 7 1-5 5 1 7-6-3-6 3 1-7-5-5 7-1z" fill="#ffc93c"/>',
        ),
    flag: () =>
        W(
            '#e2f4ec',
            '<rect x="24" y="12" width="4.5" height="68" rx="2.2" fill="#8a6d3b"/><circle cx="26.2" cy="11" r="4" fill="#d4a017"/>' +
                '<path d="M28 18c20-7 36 7 66-1v38c-30 8-46-6-66 1z" fill="#006a4e"/><circle cx="56" cy="36" r="11" fill="#f42a41"/>' +
                '<rect x="14" y="78" width="26" height="5" rx="2.5" fill="#8a6d3b"/>',
        ),
    globe: () =>
        W(
            '#e0f0ff',
            '<circle cx="60" cy="44" r="30" fill="#4aa3f0"/>' +
                '<path d="M43 28c6-7 17-5 19 2 2 6-6 8-4 14 2 7-9 9-13 2-4-6-8-12-2-18zM70 48c6-3 13 1 13 8 0 7-9 11-13 7-5-4-4-13 0-15zM72 20c5-1 10 2 9 6-2 4-9 3-11 0z" fill="#5cc87a"/>' +
                '<g fill="none" stroke="#fff" stroke-width="1.6" opacity=".55"><ellipse cx="60" cy="44" rx="13" ry="30"/><path d="M30 44h60M34 30h52M34 58h52"/></g>' +
                '<path d="M28 44a32 32 0 0 0 32 32" fill="none" stroke="#8a97a8" stroke-width="3"/><rect x="56" y="76" width="8" height="6" fill="#8a97a8"/><rect x="44" y="81" width="32" height="5" rx="2.5" fill="#6b7a90"/>',
        ),
    mountain: () =>
        W(
            '#e3f5f0',
            '<circle cx="88" cy="25" r="10" fill="#ffc93c"/><path d="M12 76l34-44 34 44z" fill="#4f8a8b"/><path d="M46 32l-8 11 8-3 8 3z" fill="#fff"/>' +
                '<path d="M50 76l28-36 28 36z" fill="#6fb3a0"/><path d="M78 40l-6 8 6-2 6 2z" fill="#fff"/>' +
                '<rect x="10" y="74" width="100" height="5" rx="2.5" fill="#3c7a5a"/><path d="M60 79c6 4-6 6 2 10" stroke="#4aa3f0" stroke-width="4" fill="none" stroke-linecap="round"/>',
        ),
    scales: () =>
        W(
            '#efe9ff',
            '<rect x="58" y="20" width="4.5" height="54" rx="2" fill="#6c4ab6"/><rect x="42" y="72" width="36" height="7" rx="3.5" fill="#6c4ab6"/>' +
                '<rect x="22" y="24" width="76" height="4.5" rx="2.2" fill="#6c4ab6"/><circle cx="60" cy="20" r="6" fill="#ffb703"/>' +
                '<path d="M30 28l-9 22M30 28l9 22M90 28l-9 22M90 28l9 22" stroke="#6c4ab6" stroke-width="2"/>' +
                '<path d="M18 50h24a12 9 0 0 1-24 0zM78 50h24a12 9 0 0 1-24 0z" fill="#ffb703"/>',
        ),
    calc: () =>
        W(
            '#ffeee2',
            '<rect x="36" y="12" width="48" height="68" rx="9" fill="#ff7f50"/><rect x="42" y="19" width="36" height="15" rx="3" fill="#fff6ee"/>' +
                T(60, 31, 13, '#c2410c', '= 250') +
                [0, 1, 2]
                    .map((r) =>
                        [0, 1, 2]
                            .map(
                                (c) =>
                                    '<rect x="' +
                                    (43 + c * 12) +
                                    '" y="' +
                                    (40 + r * 12) +
                                    '" width="9" height="8" rx="2.5" fill="#fff" opacity=".92"/>',
                            )
                            .join(''),
                    )
                    .join('') +
                '<rect x="43" y="40" width="9" height="8" rx="2.5" fill="#ffd166"/>' +
                '<path d="M90 30h14M90 38h10M90 46h14" stroke="#ff7f50" stroke-width="3" stroke-linecap="round" opacity=".5"/>',
        ),
    coins: () =>
        W(
            '#fff6d6',
            [0, 1, 2, 3]
                .map(
                    (k) =>
                        '<ellipse cx="42" cy="' +
                        (72 - k * 7) +
                        '" rx="17" ry="6.5" fill="#f4b400" stroke="#c98b00" stroke-width="2"/>',
                )
                .join('') +
                [0, 1, 2, 3, 4, 5]
                    .map(
                        (k) =>
                            '<ellipse cx="78" cy="' +
                            (72 - k * 7) +
                            '" rx="17" ry="6.5" fill="#f4b400" stroke="#c98b00" stroke-width="2"/>',
                    )
                    .join('') +
                T(78, 41, 10, '#8a5a00', '৳') +
                '<path d="M22 30l12-12 8 6 14-14" stroke="#22b07d" stroke-width="3.5" fill="none" stroke-linecap="round" stroke-linejoin="round"/><path d="M50 10h7v7" stroke="#22b07d" stroke-width="3.5" fill="none" stroke-linecap="round"/>',
        ),
    case: () =>
        W(
            '#e7efff',
            '<path d="M48 30v-7a4 4 0 0 1 4-4h16a4 4 0 0 1 4 4v7" stroke="#2b4c7e" stroke-width="4.5" fill="none"/>' +
                '<rect x="22" y="30" width="76" height="48" rx="9" fill="#3b6fc4"/><rect x="22" y="47" width="76" height="6" fill="#2b4c7e"/>' +
                '<rect x="53" y="43" width="14" height="14" rx="3.5" fill="#ffc93c"/>',
        ),
    box: () =>
        W(
            '#fff0de',
            '<path d="M28 42l32 13v31L28 73z" fill="#d9a066"/><path d="M60 55l32-13v31L60 86z" fill="#c08040"/><path d="M28 42l32-13 32 13-32 13z" fill="#e8b97f"/>' +
                '<path d="M44 35.5l32 13v9" stroke="#fff3e0" stroke-width="4" fill="none"/>' +
                '<path d="M88 26l13-13M101 13h-9M101 13v9" stroke="#2a9d8f" stroke-width="4" fill="none" stroke-linecap="round"/>',
        ),
    chart: () =>
        W(
            '#e6f8ee',
            '<path d="M24 16v62h76" stroke="#40566b" stroke-width="3" fill="none" stroke-linecap="round"/>' +
                '<rect x="32" y="60" width="11" height="18" rx="2" fill="#2a9d8f"/><rect x="49" y="50" width="11" height="28" rx="2" fill="#3dbb6b"/><rect x="66" y="42" width="11" height="36" rx="2" fill="#2a9d8f"/><rect x="83" y="30" width="11" height="48" rx="2" fill="#3dbb6b"/>' +
                '<path d="M30 48l17-12 14 6 28-24" stroke="#e76f51" stroke-width="3.5" fill="none" stroke-linecap="round" stroke-linejoin="round"/><path d="M80 18h10v10" stroke="#e76f51" stroke-width="3.5" fill="none" stroke-linecap="round"/>',
        ),
    column: () =>
        W(
            '#f6eee3',
            '<path d="M20 30l40-19 40 19z" fill="#c8a27a"/><rect x="20" y="30" width="80" height="7" fill="#b08560"/>' +
                [28, 46, 64, 82]
                    .map(
                        (x) =>
                            '<rect x="' +
                            x +
                            '" y="37" width="10" height="34" fill="#e7d3b8"/><path d="M' +
                            (x + 5) +
                            ' 39v30" stroke="#cdb08c" stroke-width="1.5"/>',
                    )
                    .join('') +
                '<rect x="16" y="71" width="88" height="8" rx="2" fill="#b08560"/>',
        ),
    bulb: () =>
        W(
            '#fff8d9',
            '<circle cx="60" cy="38" r="20" fill="#ffd60a"/><path d="M50 50h20v8H50z" fill="#ffd60a"/><rect x="50" y="58" width="20" height="12" rx="3" fill="#8d99ae"/><path d="M50 63h20" stroke="#6b7a90" stroke-width="2"/><rect x="55" y="70" width="10" height="5" rx="2.5" fill="#6b7a90"/>' +
                '<path d="M60 6v4M30 38h-6M96 38h-6M38 16l-4-4M82 16l4-4" stroke="#ffb703" stroke-width="3.5" stroke-linecap="round"/>' +
                T(60, 45, 18, '#8a5a00', '∴'),
        ),
    people: () =>
        W(
            '#ffecf2',
            '<circle cx="34" cy="38" r="9" fill="#118ab2"/><rect x="21" y="50" width="26" height="26" rx="13" fill="#118ab2"/>' +
                '<circle cx="86" cy="38" r="9" fill="#06d6a0"/><rect x="73" y="50" width="26" height="26" rx="13" fill="#06d6a0"/>' +
                '<circle cx="60" cy="31" r="11" fill="#ef476f"/><rect x="44" y="46" width="32" height="32" rx="16" fill="#ef476f"/>',
        ),
    tubes: () =>
        W(
            '#e6f5ff',
            (
                [
                    [32, 44, '#ef476f'],
                    [54, 34, '#06d6a0'],
                    [76, 50, '#ffd166'],
                ] as [number, number, string][]
            )
                .map(
                    (t) =>
                        '<rect x="' +
                        t[0] +
                        '" y="16" width="13" height="54" rx="6.5" fill="#fff" stroke="#457b9d" stroke-width="2.5"/><rect x="' +
                        (t[0] + 2.5) +
                        '" y="' +
                        t[1] +
                        '" width="8" height="' +
                        (66 - t[1]) +
                        '" rx="4" fill="' +
                        t[2] +
                        '"/>',
                )
                .join('') +
                '<rect x="22" y="56" width="76" height="7" rx="3" fill="#8d6e63"/><rect x="26" y="63" width="5" height="16" fill="#8d6e63"/><rect x="89" y="63" width="5" height="16" fill="#8d6e63"/>' +
                '<circle cx="104" cy="22" r="4" fill="#ef476f" opacity=".6"/><circle cx="98" cy="12" r="2.6" fill="#06d6a0" opacity=".7"/>',
        ),
    puzzle: () =>
        W(
            '#f2eaff',
            '<rect x="28" y="18" width="28" height="28" rx="5" fill="#8338ec"/><circle cx="56" cy="32" r="6" fill="#8338ec"/>' +
                '<rect x="62" y="18" width="28" height="28" rx="5" fill="#ff006e"/><circle cx="76" cy="46" r="6" fill="#ff006e"/>' +
                '<rect x="28" y="52" width="28" height="28" rx="5" fill="#3a86ff"/><circle cx="42" cy="52" r="6" fill="#3a86ff"/>' +
                '<g transform="rotate(14 82 70)"><rect x="68" y="56" width="28" height="28" rx="5" fill="#ffbe0b"/><circle cx="68" cy="70" r="6" fill="#f2eaff"/></g>',
        ),
    care: () =>
        W(
            '#ffe9ee',
            '<path d="M60 78 31 49a17 17 0 0 1 24-24l5 5 5-5a17 17 0 0 1 24 24z" fill="#ef476f"/>' +
                '<path d="M60 38v22M49 49h22" stroke="#fff" stroke-width="7" stroke-linecap="round"/>' +
                '<circle cx="101" cy="22" r="5" fill="#ffb627"/><circle cx="20" cy="72" r="4" fill="#06d6a0"/>',
        ),
};

const MAP: Record<string, string> = {
    phy: 'atom',
    che: 'flask',
    bio: 'leaf',
    ict: 'laptop',
    bgs: 'globe',
    acc: 'calc',
    fin: 'coins',
    bus: 'case',
    bom: 'case',
    his: 'column',
    geo: 'mountain',
    civ: 'scales',
    ethics: 'scales',
    eco: 'chart',
    mkt: 'box',
    log: 'bulb',
    soc: 'people',
    bd: 'flag',
    int: 'globe',
    sci: 'tubes',
    mental: 'puzzle',
    med_hum: 'care',
};
const BOOK: Record<string, [string, string, string]> = {
    ban: ['অ', '#d6336c', '#ffe8ef'],
    eng: ['Aa', '#3b5bdb', '#e8ecff'],
    ban1: ['অ', '#c2410c', '#fff0e6'],
    soho: ['ক', '#7c3aed', '#f1eaff'],
    eng1: ['A', '#0f766e', '#e2f5f2'],
};

const escape = (s: string) =>
    s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

/** The illustration for a subject slug such as ssc_phy or ban; glyph is the subject's own icon, used where a drawing shows a letter. */
export function subjectArt(slug: string, glyph?: string | null): string {
    const k = slug.replace(/^(ssc|hsc|job|gk|c\d+)_/, '');
    const g = glyph ? escape(glyph) : undefined;
    if (BOOK[k]) return ART.book(...BOOK[k]);
    if (k === 'hmath' || k === 'math') return ART.math(g);
    const draw = ART[MAP[k]];
    return draw ? draw() : ART.book(g);
}

export default function SubjectArt({
    slug,
    icon,
    className = 'h-18 w-24',
}: {
    slug: string;
    icon?: string | null;
    className?: string;
}) {
    return (
        <span className={`block shrink-0 ${className}`} dangerouslySetInnerHTML={{ __html: subjectArt(slug, icon) }} />
    );
}
