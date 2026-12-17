import { Form, Link, usePage } from '@inertiajs/react';
import AuthShell from '@/components/AuthShell';
import { SubmitButton, TextField } from '@/components/AuthFields';
import Icon from '@/components/Icon';
import type { SharedProps } from '@/types';

export default function ForgotPassword({ bySMS, byEmail }: { bySMS: boolean; byEmail: boolean }) {
    const { site } = usePage<SharedProps>().props;
    const back = (
        <Link
            href="/login"
            className="inline-flex items-center gap-1.5 font-medium text-pri underline-offset-4 hover:underline"
        >
            <Icon name="arrow" className="size-4 rotate-180" />
            Back to sign in
        </Link>
    );

    if (!bySMS && !byEmail) {
        return (
            <AuthShell title="Forgot password" titleBn="পাসওয়ার্ড ভুলে গেছেন?" footer={back}>
                <div className="rounded-2xl border border-line bg-card p-5">
                    <p className="font-semibold">Ask Prostuti support to reset it.</p>
                    <p className="mt-1 text-sm text-mute">
                        আপনার পাসওয়ার্ড রিসেট করতে সাপোর্টে যোগাযোগ করুন। Tell them the mobile number you registered with.
                    </p>
                    {(site.support_phone || site.support_email) && (
                        <ul className="mt-4 space-y-2 text-sm">
                            {site.support_phone && (
                                <li>
                                    <a
                                        href={`tel:${site.support_phone}`}
                                        className="inline-flex items-center gap-2 font-medium text-pri"
                                    >
                                        <Icon name="phone" className="size-4" />
                                        {site.support_phone}
                                    </a>
                                </li>
                            )}
                            {site.support_email && (
                                <li>
                                    <a
                                        href={`mailto:${site.support_email}`}
                                        className="inline-flex items-center gap-2 font-medium text-pri"
                                    >
                                        <Icon name="mail" className="size-4" />
                                        {site.support_email}
                                    </a>
                                </li>
                            )}
                        </ul>
                    )}
                </div>
            </AuthShell>
        );
    }

    const what = bySMS && byEmail ? 'Mobile number or email' : bySMS ? 'Mobile number' : 'Email';
    const lead =
        bySMS && byEmail
            ? 'Enter your mobile number and we will text a code, or your email and we will send a link.'
            : bySMS
              ? 'Enter your mobile number and we will text you a 6-digit code.'
              : 'Enter your email and we will send you a link to choose a new password.';

    return (
        <AuthShell title="Forgot password" titleBn="পাসওয়ার্ড ভুলে গেছেন?" lead={lead} footer={back}>
            <Form action="/forgot-password" method="post" className="space-y-5">
                {({ errors, processing }) => (
                    <>
                        <TextField
                            name="login"
                            label={what}
                            autoComplete="username"
                            inputMode={bySMS ? 'text' : 'email'}
                            placeholder={bySMS ? '01XXXXXXXXX' : 'you@example.com'}
                            error={errors.login}
                            autoFocus
                        />
                        <SubmitButton processing={processing}>
                            {bySMS ? 'Send me a code' : 'Send me a link'}
                        </SubmitButton>
                    </>
                )}
            </Form>
        </AuthShell>
    );
}
