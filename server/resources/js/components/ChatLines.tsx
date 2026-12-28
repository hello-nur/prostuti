import { useState } from 'react';
import ChatFile, { type ChatFileInfo } from '@/components/ChatFile';
import { dateText } from '@/components/format';

export interface Line {
    id: ID;
    name: string;
    body: string;
    deleted: boolean;
    hidden: boolean;
    /** What it said before its writer changed it. */
    first: string | null;
    created_at: string;
    /** Whether staff may look at the file; those nobody reported stay private between friends. */
    openable: boolean;
    file: ChatFileInfo | null;
}

/** A file is shown only when staff ask for it, because it may be upsetting and every look is recorded. */
function StaffFile({ line }: { line: Line }) {
    const [open, setOpen] = useState(false);
    const file = line.file!;
    if (open || file.gone) return <ChatFile file={file} src={`/admin/chat-files/${line.id}`} />;
    return (
        <span className="my-1 flex flex-wrap items-center gap-2">
            {file.image ? 'Photo' : 'File'}: {file.name}
            {line.openable ? (
                <button className="btn-soft px-3 py-1" onClick={() => setOpen(true)}>
                    {file.image ? 'Show the photo' : 'Get the file'}
                </button>
            ) : (
                <span className="text-xs text-mute">Private: nobody reported it</span>
            )}
        </span>
    );
}

/** Chat messages as staff read them, with the one in question marked. */
export function Lines({ lines, mark }: { lines: Line[]; mark?: ID }) {
    return (
        <ul className="space-y-1.5 text-sm">
            {lines.map((l) => (
                <li key={l.id} className={l.id === mark ? 'rounded-lg bg-warn-soft px-2 py-1.5' : 'px-2'}>
                    <b>{l.name}</b>{' '}
                    <span className="text-xs text-mute">
                        {dateText(l.created_at)}
                        {l.deleted && ' · deleted'}
                        {l.hidden && ' · hidden'}
                    </span>
                    {l.file && <StaffFile line={l} />}
                    <span className="block break-words whitespace-pre-line">{l.body}</span>
                    {l.first !== null && (
                        <span className="block text-xs break-words whitespace-pre-line text-mute">
                            Edited. Before: {l.first || '(no words)'}
                        </span>
                    )}
                </li>
            ))}
        </ul>
    );
}
