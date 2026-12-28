import { usePage } from '@inertiajs/react';
import { siteName, siteNameBn } from '@/lib/brand';
import type { Brand, SharedProps } from '@/types';

/** The site's name and pictures. An error page may come without them, so it draws the name alone. */
export function useBrand(): Brand {
    return (
        usePage<Partial<SharedProps>>().props.brand ?? {
            name_en: siteName,
            name_bn: siteNameBn,
            tagline_en: '',
            tagline_bn: '',
            show_name: true,
            letters: siteNameBn === 'প্রস্তুতি' ? 'প্র' : siteNameBn.slice(0, 1),
            logo_url: '',
            logo_dark_url: '',
            icon_url: '',
            phone_icon_url: '',
            address: '',
            facebook: '',
            youtube: '',
        }
    );
}
