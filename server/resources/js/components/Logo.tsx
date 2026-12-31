import { useBrand } from '@/lib/useBrand';
import type { Brand } from '@/types';

/** The logo as it is drawn on one background. Without a picture for dark ones, the other stands on white there. */
function Picture({ brand, dark, className = '' }: { brand: Brand; dark: boolean; className?: string }) {
    const chip = dark && !brand.logo_dark_url ? 'rounded-lg bg-white p-1' : '';

    return (
        <img
            src={(dark && brand.logo_dark_url) || brand.logo_url}
            // Pages show a logo for light and one for dark; the browser then loads only the one it shows.
            loading="lazy"
            alt={brand.show_name ? '' : brand.name_en}
            className={`h-9 w-auto max-w-40 object-contain max-sm:max-w-24 ${chip} ${className}`}
        />
    );
}

/** The site's logo and name, as the Super admin set them; the first letters of the name stand in for a logo. */
export default function Logo({
    className = '',
    onBand = false,
    brand: draft,
}: {
    className?: string;
    onBand?: boolean;
    /** Not saved yet, for the preview on the admin page. */
    brand?: Brand;
}) {
    const saved = useBrand();
    const brand = draft ?? saved;
    const mark = onBand ? 'bg-paper text-band' : 'bg-pri text-pri-ink';

    return (
        <span className={`inline-flex items-center gap-2 whitespace-nowrap font-bold tracking-tight ${className}`}>
            {!brand.logo_url ? (
                <span className={`grid size-8 place-items-center rounded-lg text-base ${mark}`}>{brand.letters}</span>
            ) : onBand ? (
                <Picture brand={brand} dark />
            ) : (
                <>
                    <Picture brand={brand} dark={false} className="on-light" />
                    <Picture brand={brand} dark className="on-dark" />
                </>
            )}
            {(brand.show_name || !brand.logo_url) && (
                <span className={`truncate ${brand.logo_url ? 'max-sm:max-w-19' : 'max-sm:max-w-36'}`}>
                    {brand.name_en}
                    {brand.name_bn !== brand.name_en && (
                        <span
                            className={`font-normal ${onBand ? 'text-band-mute' : 'text-mute'} ${brand.logo_url ? 'max-sm:hidden' : 'max-[22rem]:hidden'}`}
                        >
                            {' '}
                            {brand.name_bn}
                        </span>
                    )}
                </span>
            )}
        </span>
    );
}
