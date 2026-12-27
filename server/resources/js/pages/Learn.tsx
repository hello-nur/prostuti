import AppLayout from '@/layouts/AppLayout';

/**
 * A page of the public syllabus or the circulars for someone signed in, with their own menu around it. The server draws
 * the content with the same template visitors and search engines get.
 */
export default function Learn({ title, html }: { title: string; html: string }) {
    return (
        <AppLayout title={title}>
            <div dangerouslySetInnerHTML={{ __html: html }} />
        </AppLayout>
    );
}
