import { t } from '@/lib/lang';
import Swal, { type SweetAlertIcon } from 'sweetalert2';
import 'sweetalert2/dist/sweetalert2.min.css';

/** Asks a yes-or-no question in a dialog styled like the site. Resolves to true when the person confirms. */
export async function confirmAction({
    title,
    text,
    confirm,
    cancel = t('Cancel'),
    icon = 'warning',
    tone = 'pri',
}: {
    title: string;
    text: string;
    confirm: string;
    cancel?: string;
    icon?: SweetAlertIcon;
    tone?: 'pri' | 'bad';
}) {
    const result = await Swal.fire({
        title,
        text,
        icon,
        showCancelButton: true,
        confirmButtonText: confirm,
        cancelButtonText: cancel,
        reverseButtons: true,
        focusCancel: tone === 'bad',
        buttonsStyling: false,
        background: 'var(--color-card)',
        color: 'var(--color-ink)',
        customClass: {
            popup: 'card',
            title: 'text-ink',
            htmlContainer: 'text-mute',
            actions: 'gap-2',
            confirmButton: tone === 'bad' ? 'btn-bad' : 'btn-pri',
            cancelButton: 'btn-soft',
        },
    });

    return result.isConfirmed;
}
