import { useState } from 'react';
import Icon from '@/components/Icon';
import { t } from '@/lib/lang';

/** A key or code that copies itself when tapped. */
export default function CopyText({ text, className = '' }: { text: string; className?: string }) {
    const [copied, setCopied] = useState(false);
    return (
        <button
            type="button"
            title={t('Copy')}
            className={`inline-flex items-center gap-1.5 font-bold text-ink hover:text-pri ${className}`}
            onClick={async () => {
                try {
                    await navigator.clipboard.writeText(text);
                    setCopied(true);
                    setTimeout(() => setCopied(false), 2000);
                } catch {
                    /* The text is on the page to copy by hand. */
                }
            }}
        >
            {text}
            <Icon name={copied ? 'check' : 'copy'} className="size-4" />
            <span role="status" className="text-xs font-medium tracking-normal text-ok">
                {copied && t('Copied')}
            </span>
        </button>
    );
}
