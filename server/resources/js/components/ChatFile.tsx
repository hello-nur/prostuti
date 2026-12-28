import { dateText } from '@/components/format';
import Icon from '@/components/Icon';
import { sizeText } from '@/lib/chatFiles';
import { t } from '@/lib/lang';

export interface ChatFileInfo {
    name: string;
    size: number;
    width: number;
    height: number;
    image: boolean;
    expires_at: string;
    /** Its time is over and it was deleted. */
    gone: boolean;
}

/** A photo or file on a chat message, with when it will be deleted. */
export default function ChatFile({
    file,
    src,
    onPicture,
}: {
    file: ChatFileInfo;
    src: string;
    /** Shows a photo larger on the page; without it the photo opens in a new tab. */
    onPicture?: (file: ChatFileInfo, src: string) => void;
}) {
    if (file.gone)
        return (
            <span className="flex items-center gap-2 text-sm italic opacity-80">
                <Icon name="timer" className="size-4" />
                {file.image ? t('This photo was deleted.') : t('This file was deleted.')}
            </span>
        );
    return (
        <span className="block">
            {file.image ? (
                <a
                    href={src}
                    target="_blank"
                    rel="noopener"
                    onClick={(e) => {
                        e.stopPropagation();
                        if (!onPicture) return;
                        e.preventDefault();
                        onPicture(file, src);
                    }}
                >
                    <img
                        src={src}
                        alt={file.name}
                        width={file.width}
                        height={file.height}
                        loading="lazy"
                        className="h-auto max-h-80 w-auto max-w-full rounded-xl"
                    />
                </a>
            ) : (
                <a
                    href={src}
                    download={file.name}
                    onClick={(e) => e.stopPropagation()}
                    className="flex items-center gap-2 font-medium hover:underline"
                >
                    <Icon name="paper" />
                    <span className="min-w-0 break-all">{file.name}</span>
                    <span className="shrink-0 text-xs opacity-80">{sizeText(file.size)}</span>
                </a>
            )}
            <span className="mt-1 block px-1 text-[11px] opacity-80">
                {t('Will be deleted on {0}', dateText(file.expires_at))}
            </span>
        </span>
    );
}
