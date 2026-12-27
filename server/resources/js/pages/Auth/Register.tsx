import { Form, Link, usePage } from '@inertiajs/react';
import Icon from '@/components/Icon';
import AuthShell from '@/components/AuthShell';
import { t } from '@/lib/lang';
import { GoogleMark, PasswordField, PhoneField, SubmitButton, TextField } from '@/components/AuthFields';
import type { SharedProps } from '@/types';

export default function Register({
    parent = false,
    teacher = false,
    open,
    emailNeeded,
    smsVerify,
    googleLogin,
    waiting = 0,
}: {
    parent?: boolean;
    teacher?: boolean;
    open: boolean;
    emailNeeded: boolean;
    smsVerify: boolean;
    googleLogin: boolean;
    /** Right answers from the front page that move into the new account. */
    waiting?: number;
}) {
    const { site } = usePage<SharedProps>().props;
    const link = 'font-semibold text-pri underline-offset-4 hover:underline';
    const signIn = (
        <div className="space-y-3">
            <p className="text-base text-ink">
                {t('Already have an account?')}{' '}
                <Link href={parent ? '/parent' : teacher ? '/teach' : '/login'} className={link}>
                    {t('Sign in')}
                </Link>
            </p>
            {parent || teacher ? (
                <p>
                    {t('Are you a student?')}{' '}
                    <Link href="/register" className={link}>
                        {t('Create a student account')}
                    </Link>
                </p>
            ) : (
                <>
                    <p>
                        {t('Are you a parent?')}{' '}
                        <Link href="/for-parents" className={link}>
                            {t('Follow your child')}
                        </Link>
                    </p>
                    <p>
                        {t('Are you a teacher?')}{' '}
                        <Link href="/for-teachers" className={link}>
                            {t('See the teacher panel')}
                        </Link>
                    </p>
                </>
            )}
        </div>
    );

    if (!open) {
        return (
            <AuthShell title={t('Create account')} footer={signIn}>
                <div className="rounded-2xl bg-warn-soft p-5 text-warn">
                    <p className="font-semibold">{t('New accounts are closed for now.')}</p>
                    <p className="mt-1 text-sm">
                        {site.support_phone || site.support_email
                            ? t(
                                  'Please try again later, or contact us at {0}.',
                                  site.support_phone || site.support_email,
                              )
                            : t('Please try again later.')}
                    </p>
                </div>
            </AuthShell>
        );
    }

    return (
        <AuthShell
            title={parent ? t('Parent account') : teacher ? t('Teacher account') : t('Create account')}
            lead={
                parent
                    ? t('Free. Use your own mobile number, not your child’s. Next you add your child with their code.')
                    : teacher
                      ? t('Free. Use your own mobile number. Next you choose your school.')
                      : t('Free for every student. You only need your mobile number.')
            }
            footer={signIn}
        >
            {waiting > 0 && !parent && !teacher && (
                <p className="mb-5 flex items-center gap-3 rounded-2xl bg-sun p-4 font-semibold text-sun-ink">
                    <Icon name="trophy" className="size-6 shrink-0" />
                    {t('Your {0} right answers from the front page will be saved in this account.', waiting)}
                </p>
            )}
            <Form action="/register" method="post" className="space-y-5" resetOnError={['password']}>
                {({ errors, processing }) => (
                    <>
                        {parent && <input type="hidden" name="as" value="parent" />}
                        {teacher && <input type="hidden" name="as" value="teacher" />}
                        <TextField
                            name="name"
                            label={t('Your name')}
                            autoComplete="name"
                            placeholder={t('For example Rahim Uddin')}
                            error={errors.name}
                            autoFocus
                        />
                        <PhoneField
                            name="phone"
                            label={t('Mobile number')}
                            error={errors.phone}
                            hint={
                                smsVerify
                                    ? t('We will text a 6-digit code to confirm it.')
                                    : t('You will sign in with this number.')
                            }
                        />
                        <TextField
                            name="email"
                            type="email"
                            label={
                                <>
                                    {t('Email')}{' '}
                                    {!emailNeeded && <span className="font-normal text-mute">{t('(optional)')}</span>}
                                </>
                            }
                            inputMode="email"
                            autoComplete="email"
                            placeholder="you@example.com"
                            error={errors.email}
                            hint={
                                emailNeeded
                                    ? t('We will send a link to confirm it.')
                                    : t('Handy if you ever forget your password.')
                            }
                        />
                        <PasswordField
                            name="password"
                            label={t('Choose a password')}
                            autoComplete="new-password"
                            error={errors.password}
                            hint={t('At least 8 characters.')}
                        />
                        <SubmitButton processing={processing}>{t('Create free account')}</SubmitButton>
                        <p className="text-xs leading-relaxed text-mute">
                            {t('By creating an account you agree to our')}{' '}
                            <Link href="/terms" className="underline underline-offset-2 hover:text-ink">
                                {t('Terms')}
                            </Link>{' '}
                            {t('and')}{' '}
                            <Link href="/privacy" className="underline underline-offset-2 hover:text-ink">
                                {t('Privacy policy')}
                            </Link>
                            {t('. ')}
                        </p>
                    </>
                )}
            </Form>

            {googleLogin && !parent && !teacher && (
                <>
                    <p className="my-6 flex items-center gap-3 text-xs font-medium text-mute uppercase">
                        <span className="h-px flex-1 bg-line" /> {t('or')} <span className="h-px flex-1 bg-line" />
                    </p>
                    <a href="/auth/google/redirect" className="btn-soft w-full py-3">
                        <GoogleMark />
                        {t('Continue with Google')}
                    </a>
                </>
            )}
        </AuthShell>
    );
}
