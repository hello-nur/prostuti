import { t } from '@/lib/lang';

// The colours and pictures of a group's cover. The server's lists are GroupCovers and GroupEmblems in models/social.go;
// keep them in step. Every colour is dark enough for the yellow marks to stand out.
export const covers: Record<string, { name: string; color: string }> = {
    board: { name: t('Green'), color: '#0b5d45' },
    sky: { name: t('Blue'), color: '#1b4b96' },
    grape: { name: t('Purple'), color: '#573299' },
    brick: { name: t('Red'), color: '#9c3322' },
    amber: { name: t('Brown'), color: '#7a4a00' },
    slate: { name: t('Grey'), color: '#2e3f4f' },
};

export const emblems: Record<string, { name: string; art: string }> = {
    books: { name: t('Books'), art: '📚' },
    atom: { name: t('Atom'), art: '⚛️' },
    maths: { name: t('Maths'), art: '🧮' },
    globe: { name: t('Globe'), art: '🌍' },
    pen: { name: t('Pencil'), art: '✏️' },
    flask: { name: t('Test tube'), art: '🧪' },
    rocket: { name: t('Rocket'), art: '🚀' },
    trophy: { name: t('Trophy'), art: '🏆' },
    star: { name: t('Star'), art: '⭐' },
    laptop: { name: t('Laptop'), art: '💻' },
    dna: { name: t('DNA'), art: '🧬' },
    tiger: { name: t('Tiger'), art: '🐯' },
};

export const coverOf = (cover: string) => covers[cover] ?? covers.board;
export const emblemOf = (emblem: string) => emblems[emblem] ?? emblems.books;
