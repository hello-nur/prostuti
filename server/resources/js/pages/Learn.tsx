import { useEffect, useRef } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { enliven } from '@/lib/publicPage';

/**
 * A page of the public syllabus or the circulars for someone signed in, with their own menu around it. The server draws
 * the content with the same template visitors and search engines get.
 */
export default function Learn({ title, html }: { title: string; html: string }) {
    const page = useRef<HTMLDivElement>(null);
    useEffect(() => enliven(page.current!), [html]);

    return (
        <AppLayout title={title}>
            <div key={html} ref={page} dangerouslySetInnerHTML={{ __html: html }} />
        </AppLayout>
    );
}
