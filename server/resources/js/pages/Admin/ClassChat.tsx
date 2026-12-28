import { Link } from '@inertiajs/react';
import { type Line, Lines } from '@/components/ChatLines';
import AdminLayout from '@/layouts/AdminLayout';

export default function ClassChat({ names, lines }: { names: string[]; lines: Line[] }) {
    return (
        <AdminLayout title="Read a chat">
            <h1 className="text-2xl font-bold">{names.join(' and ')}</h1>
            <p className="mt-1 text-sm text-mute">
                The latest 500 messages you can read, deleted ones too. The audit log notes that you read this chat.{' '}
                <Link href="/admin/chat-checks" className="font-medium text-pri hover:underline">
                    Back to chats
                </Link>
            </p>
            <div className="card mt-4 p-4">
                <Lines lines={lines} />
            </div>
        </AdminLayout>
    );
}
