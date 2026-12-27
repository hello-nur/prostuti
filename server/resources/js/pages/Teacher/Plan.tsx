import PlanBody from '@/components/plan/PlanBody';
import type { PlanView } from '@/components/plan/types';
import TeacherLayout from '@/layouts/TeacherLayout';
import { t } from '@/lib/lang';

export default function TeacherPlan({ view }: { view: PlanView }) {
    return (
        <TeacherLayout title={t('Teacher Pro')}>
            <PlanBody
                view={view}
                title={t('One paper, four sets, ready to print')}
                text={t(
                    'Teacher Pro mixes the order of the questions for each set and prints the answers of every set. Everything that is free stays free.',
                )}
            />
        </TeacherLayout>
    );
}
