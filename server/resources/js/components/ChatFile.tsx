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
export default function ChatFile({ file, src }: { file: ChatFileInfo; src: string }) {
    if (file.gone)
        return (
            <span className="flex items-center gap-2 text-sm text-mute italic">
                <Icon name="timer" className="size-4" />
                {file.image ? t('This photo was deleted.') : t('This file was deleted.')}
            </span>
        );
    return (
        <span className="block">
            {file.image ? (
                <a href={src} target="_blank" rel="noopener">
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
                    className="flex items-center gap-2 font-medium text-pri hover:underline"
                >
                    <Icon name="paper" />
                    <span className="min-w-0 break-all">{file.name}</span>
                    <span className="shrink-0 text-xs text-mute">{sizeText(file.size)}</span>
                </a>
            )}
            <span className="mt-1 block text-xs text-mute">
                {t('Will be deleted on {0}', dateText(file.expires_at))}
            </span>
        </span>
    );
}
