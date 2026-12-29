import { bn } from '@/lang/bn';
import { named, namedBn } from '@/lib/brand';

export type Language = 'bn' | 'en';

/** Text is an English sentence that has a Bangla one in resources/js/lang/bn.ts. */
export type Text = keyof typeof bn;

type Value = string | number | boolean | null | undefined;

/**
 * language is the one language this page is shown in. The server writes it on <html lang>, and app.tsx loads
 * the page again when it changes, so it is safe to use t() in constants outside a component too.
 */
export const language: Language =
    typeof document !== 'undefined' && document.documentElement.lang === 'bn' ? 'bn' : 'en';

/** t shows a text in the student's language. {0}, {1}… in it are filled with the values, and the site's name takes the place of Prostuti. */
export function t(text: Text, ...values: Value[]): string {
    let shown: string = language === 'bn' ? bn[text] : text;
    if (text.includes('Prostuti')) shown = language === 'bn' ? namedBn(shown) : named(shown);
    if (!values.length) return shown;
    return shown.replace(/\{(\d+)\}/g, (_, i: string) => {
        const value = values[Number(i)];
        return value === null || value === undefined || typeof value === 'boolean' ? '' : String(value);
    });
}

/** digits writes a number inside a sentence with the digits of the page's language: 15 or ১৫. */
export const digits = (n: number): string =>
    language === 'bn' ? String(n).replace(/\d/g, (d) => '০১২৩৪৫৬৭৮৯'[Number(d)]) : String(n);

/** say picks between two texts that both come from the database, such as a subject's names. */
export function say(en: string | null | undefined, bnText: string | null | undefined): string {
    return (language === 'bn' ? bnText || en : en || bnText) ?? '';
}

const bangla = /[\u0980-\u09ff]/;

/** pick shows one half of a message that holds both languages, "English · বাংলা". */
export function pick(text: string): string {
    const parts = text.split(' · ');
    const first = parts.findIndex((part) => bangla.test(part));
    if (first < 1) return text;
    return (language === 'bn' ? parts.slice(first) : parts.slice(0, first)).join(' · ');
}

/** The date style that goes with the page: "14 Mar" or "১৪ মার্চ" with the digits students type. */
export const dateLocale = language === 'bn' ? 'bn-BD-u-nu-latn' : 'en-GB';
