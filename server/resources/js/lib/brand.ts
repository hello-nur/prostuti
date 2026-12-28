/**
 * The site's name, which the Super admin sets in Settings → Name and logo. The server writes it on <html>, and app.tsx
 * loads the page again when it changes, so it is safe in constants outside a component too.
 */
const page = typeof document !== 'undefined' ? document.documentElement.dataset : {};
const builtIn = { en: 'Prostuti', bn: 'প্রস্তুতি' };

export const siteName = page.nameEn || builtIn.en;
export const siteNameBn = page.nameBn || builtIn.bn;

/** After a consonant, or a name in English letters, "র" (of) and "তে" (on) are "-এর" and "-এ". */
function ending(name: string, end: string): string {
    if (!end || /[\u09be-\u09cc]$/.test(name)) return end;
    return end === 'র' ? '-এর' : '-এ';
}

/** Puts the site's name into one of the site's own English texts, which are written with "Prostuti". */
export const named = (text: string) => (siteName === builtIn.en ? text : text.replaceAll(builtIn.en, siteName));

/**
 * The same for a Bangla text that names the site. Only the first "প্রস্তুতি" is the name: it is also the word for
 * preparation. settings/website.go does the same on the server.
 */
export const namedBn = (text: string) =>
    siteNameBn === builtIn.bn
        ? text
        : text.replace(/প্রস্তুতি(তে|র)?/, (_, end: string = '') => siteNameBn + ending(siteNameBn, end));
