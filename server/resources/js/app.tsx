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

// A page is built in the one language it was opened in. Going to a page in the other one, such as from the English
// admin panel to a student page in Bangla, loads it in full.
router.on('navigate', ({ detail }) => {
    const next = detail.page.props.lang;
    if (typeof next === 'string' && next !== language) window.location.reload();
    // Signing in brings the account's own light or dark choice.
    const theme = detail.page.props.theme;
    if (typeof theme === 'string') document.documentElement.dataset.theme = theme;
});

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#3fbf8f',
    },
});
