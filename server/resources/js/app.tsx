import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/react';
import { language } from '@/lib/lang';

// The offline page (public/offline.html) cannot ask the server, so it reads the language from here.
if (!/^\/(admin|staff|two-factor)(\/|$)/.test(window.location.pathname)) {
    try {
        localStorage.setItem('prostuti.language', language);
    } catch {
        // Private windows may not allow it; the offline page then opens in Bangla.
    }
}

/** Signing in brings the account's own theme and color, and an admin may have changed the site's font. */
function showLook({ theme, panelColor, siteFont }: Record<string, unknown>) {
    const look = document.documentElement.dataset;
    if (typeof theme === 'string') look.theme = theme;
    if (typeof panelColor === 'string') look.color = panelColor;
    if (typeof siteFont === 'string') look.font = siteFont;
}

// A page is built in the one language it was opened in. Going to a page in the other one, such as from the English
// admin panel to a student page in Bangla, loads it in full.
router.on('navigate', ({ detail }) => {
    const next = detail.page.props.lang;
    if (typeof next === 'string' && next !== language) window.location.reload();
    showLook(detail.page.props);
});

// Saving a setting stays on the same page, which is not a navigation.
router.on('success', ({ detail }) => showLook(detail.page.props));

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#3fbf8f',
    },
});
