import { Head, Link, usePage } from '@inertiajs/react';
import Flash from '@/components/Flash';
import Icon, { type IconName } from '@/components/Icon';
import { SiteFooter, SiteHeader } from '@/components/SiteChrome';
import { t } from '@/lib/lang';
import { can, type SharedProps } from '@/types';

const gives: { icon: IconName; title: string; text: string }[] = [
    { icon: 'book', title: t('Open a class'), text: t('Students join with a short code.') },
    { icon: 'list', title: t('Give homework'), text: t('Choose a chapter and a day. The questions are ready.') },
    { icon: 'chart', title: t('See the marks'), text: t('Every student’s mark, and what the class got wrong.') },
    {
        icon: 'paper',
        title: t('Print a question paper'),
        text: t('With your school’s name, an answer sheet and the right answers.'),
    },
    { icon: 'chat', title: t('Answer questions'), text: t('Help students who are stuck.') },
];

const steps = [
    t('Create a free account with your mobile number.'),
    t('Choose your school and press “Apply”.'),
    t('We check your details. Then your teacher panel opens.'),
];

/** The public page that shows teachers what they get and how to begin. */
export default function TeacherGuide({ registration }: { registration: boolean }) {
    const { user } = usePage<SharedProps>().props.auth;

    return (
        <div className="flex min-h-dvh flex-col">
            <Head title={t('For teachers · Prostuti')} />
            <SiteHeader />
            <main className="mx-auto w-full max-w-3xl flex-1 px-4 py-10 sm:py-14">
                <h1 className="font-display text-3xl font-bold">{t('For teachers')}</h1>
                <p className="mt-2 text-lg text-mute">{t('Give homework and see the marks at once. It is free.')}</p>

                <ul className="mt-6 grid gap-3 sm:grid-cols-2">
                    {gives.map((g) => (
                        <li key={g.title} className="card flex items-center gap-4 p-4 sm:last:odd:col-span-2">
                            <span className="grid size-13 shrink-0 place-items-center rounded-2xl bg-pri-soft text-pri">
                                <Icon name={g.icon} className="size-7" />
                            </span>
                            <span>
                                <span className="block font-semibold">{g.title}</span>
                                <span className="block text-sm text-mute">{g.text}</span>
                            </span>
                        </li>
                    ))}
                </ul>

                <section className="card mt-6 p-5 sm:p-6">
                    <h2 className="text-lg font-semibold">{t('Three steps')}</h2>
                    <ol className="mt-3 space-y-3">
                        {steps.map((step, i) => (
                            <li key={step} className="flex gap-3">
                                <span className="grid size-7 shrink-0 place-items-center rounded-full bg-pri-soft text-sm font-bold text-pri">
                                    {i + 1}
                                </span>
                                <span>{step}</span>
                            </li>
                        ))}
                    </ol>
                    <div className="mt-6 flex flex-wrap gap-3">
                        {user ? (
                            <Link href={can(user, 'classes.teach') ? '/teacher' : '/teach'} className="btn-pri">
                                {can(user, 'classes.teach') ? t('Open my teacher panel') : t('Apply as a teacher')}
                            </Link>
                        ) : (
                            <>
                                {registration && (
                                    <Link href="/register?as=teacher" className="btn-pri">
                                        {t('Create a teacher account')}
                                    </Link>
                                )}
                                <Link href="/teach" className="btn-soft">
                                    {t('I have an account')}
                                </Link>
                            </>
                        )}
                    </div>
                </section>
            </main>
            <SiteFooter />
            <Flash />
        </div>
    );
}
