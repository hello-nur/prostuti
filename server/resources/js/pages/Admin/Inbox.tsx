import NotificationPage, { type NotificationPageProps } from '@/components/NotificationPage';
import AdminLayout from '@/layouts/AdminLayout';

export default function AdminInbox(props: NotificationPageProps) {
    return (
        <AdminLayout title="Notifications">
            <NotificationPage {...props} home="/admin" />
        </AdminLayout>
    );
}
