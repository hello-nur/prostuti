import type { IconName } from '@/components/Icon';
import { type AuthUser, can } from '@/types';

/** One admin page: who may open it (any of the permissions) and, in a few words, what it is for. */
export interface AdminPage {
    href: string;
    label: string;
    hint: string;
    icon: IconName;
    needs: string[];
}

export interface AdminCategory {
    key: string;
    label: string;
    labelBn: string;
    icon: IconName;
    items: AdminPage[];
}

// Every admin page is listed here once: the sidebar, its search and the All pages screen all read this list.
const categories: AdminCategory[] = [
    {
        key: 'content',
        label: 'Questions and syllabus',
        labelBn: 'প্রশ্ন ও সিলেবাস',
        icon: 'book',
        items: [
            {
                href: '/admin/questions',
                label: 'Questions',
                hint: 'Find, write and edit every question',
                icon: 'book',
                needs: ['questions.view', 'questions.edit'],
            },
            {
                href: '/admin/review',
                label: 'Review queue',
                hint: 'Check and publish questions waiting for review',
                icon: 'check',
                needs: ['questions.publish'],
            },
            {
                href: '/admin/reports',
                label: 'Question reports',
                hint: 'Mistakes students reported in a question',
                icon: 'chat',
                needs: ['reports.handle'],
            },
            {
                href: '/admin/ai',
                label: 'AI questions',
                hint: 'Have AI write new questions for a chapter',
                icon: 'sparkles',
                needs: ['ai.drafts'],
            },
            {
                href: '/admin/saved',
                label: 'Saved questions',
                hint: 'AI questions you kept for later',
                icon: 'bookmark',
                needs: ['ai.drafts'],
            },
            {
                href: '/admin/imports/new',
                label: 'Import from Excel',
                hint: 'Upload many questions from an Excel or CSV file',
                icon: 'upload',
                needs: ['questions.import'],
            },
            {
                href: '/admin/paper-imports/new',
                label: 'Past paper import',
                hint: 'Turn a past paper into questions',
                icon: 'upload',
                needs: ['questions.import'],
            },
            {
                href: '/admin/question-papers',
                label: 'Past papers',
                hint: 'Whole past papers, their questions and reuse rights',
                icon: 'book',
                needs: ['questions.import', 'questions.publish'],
            },
            {
                href: '/admin/syllabus',
                label: 'Syllabus',
                hint: 'Classes, groups, subjects, chapters, topics and videos',
                icon: 'book',
                needs: ['syllabus.edit'],
            },
            {
                href: '/admin/reading',
                label: 'Reading',
                hint: 'Write the chapters students read and see which are missing',
                icon: 'book',
                needs: ['syllabus.edit'],
            },
            {
                href: '/admin/coverage',
                label: 'Coverage',
                hint: 'Chapters short of questions; open or hide a group',
                icon: 'chart',
                needs: ['questions.view'],
            },
            {
                href: '/admin/quality',
                label: 'Quality check',
                hint: 'Second look at a sample of published questions',
                icon: 'award',
                needs: ['questions.publish'],
            },
            {
                href: '/admin/adaptive',
                label: 'Adaptive difficulty',
                hint: 'Questions that are too easy or hard, and the picking rules',
                icon: 'chart',
                needs: ['questions.publish', 'adaptive.manage'],
            },
            {
                href: '/admin/curriculum',
                label: 'Curriculum versions',
                hint: 'Move classes to a new NCTB curriculum',
                icon: 'calendar',
                needs: ['syllabus.edit'],
            },
        ],
    },
    {
        key: 'ai',
        label: 'AI, IELTS and written answers',
        labelBn: 'এআই, আইইএলটিএস ও লিখিত উত্তর',
        icon: 'sparkles',
        items: [
            {
                href: '/admin/ielts',
                label: 'IELTS practice',
                hint: 'Writing and Speaking questions, daily limits and the menu',
                icon: 'mic',
                needs: ['questions.view', 'ai.settings'],
            },
            {
                href: '/admin/board',
                label: 'Student questions',
                hint: 'What students asked, with the AI tutor’s answers to check',
                icon: 'chat',
                needs: ['support.handle', 'classes.teach'],
            },
            {
                href: '/admin/cq-answers',
                label: 'Written answers',
                hint: 'Students’ creative answers and their marks',
                icon: 'pen',
                needs: ['classes.teach'],
            },
            {
                href: '/admin/question-pools',
                label: 'Question pools',
                hint: 'AI keeps chapters stocked with new questions: subjects, targets and cost',
                icon: 'grid',
                needs: ['ai.settings'],
            },
            {
                href: '/admin/cq-marking',
                label: 'AI marking and snaps',
                hint: 'Rubric and daily limits for creative answers and photos',
                icon: 'pen',
                needs: ['ai.settings'],
            },
        ],
    },
    {
        key: 'exams',
        label: 'Exams and results',
        labelBn: 'পরীক্ষা ও ফলাফল',
        icon: 'calendar',
        items: [
            {
                href: '/admin/exams',
                label: 'Exams',
                hint: 'Live and model exams with their questions',
                icon: 'calendar',
                needs: ['exams.manage'],
            },
            {
                href: '/admin/routines',
                label: 'Exam routines',
                hint: 'Dates of public exams, with the countdown',
                icon: 'calendar',
                needs: ['exams.manage'],
            },
            {
                href: '/admin/mock-templates',
                label: 'Mock templates',
                hint: 'Ready-made mock test patterns',
                icon: 'timer',
                needs: ['syllabus.edit'],
            },
            {
                href: '/admin/current-affairs',
                label: 'Current affairs',
                hint: 'Monthly news and questions for job exams',
                icon: 'megaphone',
                needs: ['syllabus.edit'],
            },
            {
                href: '/admin/results',
                label: 'Results',
                hint: 'Result pages and rolls',
                icon: 'award',
                needs: ['results.manage'],
            },
        ],
    },
    {
        key: 'messages',
        label: 'Messages and help',
        labelBn: 'বার্তা ও সাহায্য',
        icon: 'megaphone',
        items: [
            {
                href: '/admin/notices',
                label: 'Notices',
                hint: 'Posts on the student notice board',
                icon: 'megaphone',
                needs: ['notices.manage'],
            },
            {
                href: '/admin/official',
                label: 'Board notices',
                hint: 'Notices, routines and question papers from official sites',
                icon: 'list',
                needs: ['notices.manage'],
            },
            {
                href: '/admin/campaigns',
                label: 'Campaigns',
                hint: 'Send a message to a chosen group of students',
                icon: 'megaphone',
                needs: ['notices.manage'],
            },
            {
                href: '/admin/notifications',
                label: 'Notifications',
                hint: 'Daily reminder text, quiet hours and push setup',
                icon: 'bell',
                needs: ['notices.manage'],
            },
            {
                href: '/admin/circulars',
                label: 'Circulars',
                hint: 'Admission and job circulars, deadlines and exam dates',
                icon: 'calendar',
                needs: ['circulars.manage'],
            },
            {
                href: '/admin/tickets',
                label: 'Problem reports',
                hint: 'Students’ problems with the site, and your replies',
                icon: 'chat',
                needs: ['support.handle'],
            },
            {
                href: '/admin/help-articles',
                label: 'Help articles',
                hint: 'The answers on the Help page',
                icon: 'book',
                needs: ['help.manage'],
            },
        ],
    },
    {
        key: 'people',
        label: 'Students, parents and staff',
        labelBn: 'শিক্ষার্থী, অভিভাবক ও স্টাফ',
        icon: 'user',
        items: [
            {
                href: '/admin/users',
                label: 'Users',
                hint: 'Every account: roles, passwords, block and unblock',
                icon: 'user',
                needs: ['students.view', 'staff.manage'],
            },
            {
                href: '/admin/student-profile-changes',
                label: 'Class change requests',
                hint: 'Students asking to change class or group',
                icon: 'book',
                needs: ['students.edit'],
            },
            {
                href: '/admin/parents',
                label: 'Parents',
                hint: 'How parents join, the weekly text and its wording',
                icon: 'user',
                needs: ['settings.edit'],
            },
            {
                href: '/admin/teachers',
                label: 'Teachers',
                hint: 'Approve people who asked to teach',
                icon: 'user',
                needs: ['teachers.approve'],
            },
            {
                href: '/admin/classes',
                label: 'Classes',
                hint: 'Teachers’ classes and homework',
                icon: 'book',
                needs: ['classes.teach', 'teachers.approve'],
            },
            {
                href: '/admin/schools',
                label: 'Schools',
                hint: 'The list of schools students pick from',
                icon: 'book',
                needs: ['schools.manage'],
            },
            {
                href: '/admin/study-groups',
                label: 'Community',
                hint: 'Study groups, reported users and blocked words',
                icon: 'user',
                needs: ['students.edit'],
            },
            {
                href: '/admin/roles',
                label: 'Roles',
                hint: 'What each kind of staff may do',
                icon: 'lock',
                needs: ['roles.manage'],
            },
        ],
    },
    {
        key: 'fun',
        label: 'Quests and leagues',
        labelBn: 'কোয়েস্ট ও লিগ',
        icon: 'award',
        items: [
            {
                href: '/admin/quests',
                label: 'Quests and badges',
                hint: 'Goals and badges students earn',
                icon: 'award',
                needs: ['quests.manage'],
            },
            {
                href: '/admin/leagues',
                label: 'Leagues',
                hint: 'Size of the weekly leagues and who moves up',
                icon: 'trophy',
                needs: ['settings.edit'],
            },
        ],
    },
    {
        key: 'reports',
        label: 'Numbers and costs',
        labelBn: 'হিসাব ও খরচ',
        icon: 'chart',
        items: [
            {
                href: '/admin/success',
                label: 'Success measures',
                hint: 'How many students study and how well',
                icon: 'chart',
                needs: ['analytics.view'],
            },
            {
                href: '/admin/costs',
                label: 'Costs and sponsors',
                hint: 'AI, SMS and server cost, and sponsors',
                icon: 'chart',
                needs: ['analytics.view'],
            },
        ],
    },
    {
        key: 'system',
        label: 'Site settings',
        labelBn: 'সাইট সেটিংস',
        icon: 'lock',
        items: [
            {
                href: '/admin/settings',
                label: 'Settings',
                hint: 'Sign-in, SMS, AI keys and limits, support contacts',
                icon: 'key',
                needs: ['settings.edit'],
            },
            {
                href: '/admin/student-portal',
                label: 'Student portal',
                hint: 'What students see in their menu, and the first-visit checklist',
                icon: 'home',
                needs: ['settings.edit'],
            },
            {
                href: '/admin/study-settings',
                label: 'Study settings',
                hint: 'Daily Dose, points, streak and mastery rules',
                icon: 'timer',
                needs: ['settings.edit'],
            },
            {
                href: '/admin/public-pages',
                label: 'Public pages',
                hint: 'Pages open to Google and visitors',
                icon: 'book',
                needs: ['settings.edit'],
            },
            {
                href: '/admin/app',
                label: 'Android app',
                hint: 'App version and update link',
                icon: 'phone',
                needs: ['settings.edit'],
            },
            {
                href: '/admin/audit',
                label: 'Audit log',
                hint: 'Who changed what, and when',
                icon: 'check',
                needs: ['audit.view'],
            },
        ],
    },
];

/** The categories with the pages this staff member may open, leaving out empty ones. */
export function adminMenu(user: AuthUser): AdminCategory[] {
    return categories
        .map((c) => ({ ...c, items: c.items.filter((i) => i.needs.some((p) => can(user, p))) }))
        .filter((c) => c.items.length > 0);
}

/** Pages whose name, purpose or category has every word typed. */
export function findPages(menu: AdminCategory[], text: string): AdminPage[] {
    const words = text.toLowerCase().split(/\s+/).filter(Boolean);
    if (words.length === 0) return [];

    return menu.flatMap((c) =>
        c.items.filter((i) => {
            const about = `${i.label} ${i.hint} ${c.label} ${c.labelBn}`.toLowerCase();
            return words.every((w) => about.includes(w));
        }),
    );
}
