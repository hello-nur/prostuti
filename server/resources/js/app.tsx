import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/react';
import { siteName, siteNameBn } from '@/lib/brand';
import { language } from '@/lib/lang';
import type { Brand } from '@/types';

// The offline page (public/offline.html) cannot ask the server, so it reads the language and the site's name from here.
if (!/^\/(admin|staff|two-factor)(\/|$)/.test(window.location.pathname)) {
    try {
        localStorage.setItem('prostuti.language', language);
        localStorage.setItem('prostuti.name', JSON.stringify([siteName, siteNameBn]));
    } catch {
        // Private windows may not allow it; the offline page then opens in Bangla.
    }
}

/** Signing in brings the account's own theme and color, and an admin may have changed the site's font. */
function showLook({ theme, panelColor, siteFont, brand }: Record<string, unknown>) {
    const look = document.documentElement.dataset;
    if (typeof theme === 'string') look.theme = theme;
    if (typeof panelColor === 'string') look.color = panelColor;
    if (typeof siteFont === 'string') look.font = siteFont;
    if (brand)
        document.querySelector('link[rel="icon"]')?.setAttribute('href', (brand as Brand).icon_url || '/favicon.ico');
}

// A page is built in the one language it was opened in. Going to a page in the other one, such as from the English
// admin panel to a student page in Bangla, loads it in full. So does the first page after the site got a new name.
router.on('navigate', ({ detail }) => {
    const next = detail.page.props.lang;
    const brand = detail.page.props.brand as Brand | undefined;
    const renamed = brand && (brand.name_en !== siteName || brand.name_bn !== siteNameBn);
    if ((typeof next === 'string' && next !== language) || renamed) window.location.reload();
    showLook(detail.page.props);
});

// Saving a setting stays on the same page, which is not a navigation.
router.on('success', ({ detail }) => showLook(detail.page.props));

// The server sends the words of a public page with it, for search engines and for the first moments. They go once the
// page itself is drawn. See server/publicpage.
const first = document.getElementById('first');
const app = document.getElementById('app');
if (first && app)
    new MutationObserver((_, watch) => {
        first.remove();
        watch.disconnect();
    }).observe(app, { childList: true });

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#3fbf8f',
    },
});
