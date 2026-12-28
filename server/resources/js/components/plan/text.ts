import { dateLocale, t } from '@/lib/lang';
import type { PayWay, PaymentStatus, PlanLength } from './types';

export const planName = { student: t('Prostuti Plus'), teacher: t('Teacher Pro') };

export const wayName: Record<PayWay['key'], string> = {
    bkash: t('bKash'),
    nagad: t('Nagad'),
    rocket: t('Rocket'),
    bank: t('Bank'),
    other: t('Other'),
};

export const lengthName: Record<PlanLength['key'], string> = {
    month: t('1 month'),
    quarter: t('3 months'),
    year: t('1 year'),
};

export const statusText: Record<PaymentStatus, string> = {
    waiting: t('Being checked'),
    approved: t('Approved'),
    refused: t('Not matched'),
    refunded: t('Returned'),
};

export const statusLook: Record<PaymentStatus, string> = {
    waiting: 'bg-warn-soft text-warn',
    approved: 'bg-ok-soft text-ok',
    refused: 'bg-bad-soft text-bad',
    refunded: 'bg-line text-mute',
};

export const featureName: Record<string, string> = {
    exam_plan: t('A plan for every day until the exam, with weak topics'),
    battles: t('Live battles to start in a day'),
    groups: t('Study groups to be in'),
    messages: t('Chat messages a day'),
    chat_files: t('Photos and files a day in chat'),
    group_files: t('Photos and files a day in groups'),
    file_mb: t('Largest file in groups, in MB'),
    ai: t('AI questions a day'),
    paper_sets: t('Sets A, B, C and D of one paper, each with its answers'),
    clean_papers: t('Papers without the Prostuti line'),
    lab: t('Science lab in 3D'),
    lab_tries: t('Science lab practices a day'),
    lab_chemistry: t('Chemistry lab practices a day'),
    lab_physics: t('Physics lab practices a day'),
    lab_biology: t('Biology lab practices a day'),
    'lab_higher-math': t('Higher math lab practices a day'),
    papers: t('New question papers in 30 days'),
};

export const taka = (amount: number) => t('Tk {0}', amount.toLocaleString('en-US'));

export const dayAndTime = (at: string) =>
    new Date(at).toLocaleString(dateLocale, {
        day: 'numeric',
        month: 'long',
        hour: 'numeric',
        minute: '2-digit',
        timeZone: 'Asia/Dhaka',
    });

export const fullDay = (at: string) =>
    new Date(at).toLocaleDateString(dateLocale, {
        day: 'numeric',
        month: 'long',
        year: 'numeric',
        timeZone: 'Asia/Dhaka',
    });
