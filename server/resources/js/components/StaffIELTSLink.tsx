import { Link, usePage } from '@inertiajs/react';
import { can, type SharedProps } from '@/types';

/** On a closed or empty IELTS page, staff get a way to the page that fixes it. Students never see it. */
export default function StaffIELTSLink() {
    const user = usePage<SharedProps>().props.auth.user;
    if (!user || !(can(user, 'questions.view') || can(user, 'ai.settings'))) return null;

    return (
        <p className="mt-3 text-sm">
            <Link href="/admin/ielts" className="font-medium text-pri hover:underline">
                Staff: add questions or change the limits in Admin → IELTS practice
            </Link>
        </p>
    );
}
