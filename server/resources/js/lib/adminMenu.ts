import type { IconName } from '@/components/Icon';
import { type AuthUser, can } from '@/types';

export type Tone = 'green' | 'amber' | 'red' | 'blue' | 'purple';

/** One admin page: who may open it (any of the permissions) and, in a few plain words, what it is for. */
export interface AdminPage {
    href: string;
    label: string;
    labelBn: string;
    hint: string;
    icon: IconName;
    tone: Tone;
    needs: string[];
    /** Other words staff may search for, such as the page's older name. */
    also: string;
}

export interface AdminPlace {
    key: string;
    /** The short name in the menu; title is the full one above its pages. */
    label: string;
    labelBn: string;
    title: string;
    titleBn: string;
    icon: IconName;
    items: AdminPage[];
}

// Every admin page is listed here once: the menu, the search, the page trail and the All pages screen all read this
// list. The pages staff open most come first in each place, because the menu draws the first four large.
const places: AdminPlace[] = [
    {
        key: 'questions',
        label: 'Questions',
        labelBn: 'প্রশ্ন',
        title: 'Questions',
        titleBn: 'প্রশ্ন',
        icon: 'pen',
        items: [
            {
                href: '/admin/questions',
                label: 'All questions',
                labelBn: 'সব প্রশ্ন',
                hint: 'Find, write and correct questions',
                icon: 'book',
                tone: 'green',
                needs: ['questions.view', 'questions.edit'],
                also: 'question bank mcq cq',
            },
            {
                href: '/admin/review',
                label: 'Review queue',
                labelBn: 'যাচাইয়ের সারি',
                hint: 'Check new questions, then publish them',
                icon: 'check',
                tone: 'blue',
                needs: ['questions.publish'],
                also: 'approve publish',
            },
            {
                href: '/admin/ai',
                label: 'Write with AI',
                labelBn: 'এআই দিয়ে প্রশ্ন',
                hint: 'AI writes new questions for one chapter',
                icon: 'sparkles',
                tone: 'purple',
                needs: ['ai.drafts'],
                also: 'ai questions',
            },
            {
                href: '/admin/reports',
                label: 'Question reports',
                labelBn: 'প্রশ্নের ভুল',
                hint: 'Mistakes that students found',
                icon: 'chat',
                tone: 'red',
                needs: ['reports.handle'],
                also: 'student reports wrong',
            },
            {
                href: '/admin/question-pools',
                label: 'Question pools',
                labelBn: 'প্রশ্নভান্ডার',
                hint: 'AI keeps every chapter full of questions',
                icon: 'grid',
                tone: 'purple',
                needs: ['ai.settings'],
                also: 'automatic cost',
            },
            {
                href: '/admin/asked-topics',
                label: 'What boards asked',
                labelBn: 'বোর্ডে যা এসেছে',
                hint: 'Topics of board papers the AI found on the web',
                icon: 'search',
                tone: 'blue',
                needs: ['questions.publish'],
                also: 'internet web past board year important topic',
            },
            {
                href: '/admin/imports/new',
                label: 'Upload from Excel',
                labelBn: 'এক্সেল থেকে আনো',
                hint: 'Add many questions from one file',
                icon: 'upload',
                tone: 'green',
                needs: ['questions.import'],
                also: 'import csv',
            },
            {
                href: '/admin/paper-imports/new',
                label: 'Upload a past paper',
                labelBn: 'পুরনো প্রশ্নপত্র আনো',
                hint: 'Turn a past paper into questions',
                icon: 'upload',
                tone: 'blue',
                needs: ['questions.import'],
                also: 'past paper import pdf',
            },
            {
                href: '/admin/saved',
                label: 'Saved questions',
                labelBn: 'রেখে দেওয়া প্রশ্ন',
                hint: 'AI questions you kept for later',
                icon: 'bookmark',
                tone: 'amber',
                needs: ['ai.drafts'],
                also: '',
            },
            {
                href: '/admin/quality',
                label: 'Second check',
                labelBn: 'দ্বিতীয় যাচাই',
                hint: 'Look again at some published questions each month',
                icon: 'award',
                tone: 'amber',
                needs: ['questions.publish'],
                also: 'quality check sample',
            },
            {
                href: '/admin/adaptive',
                label: 'Too easy or too hard',
                labelBn: 'খুব সহজ বা কঠিন',
                hint: 'Questions almost everyone gets right or wrong',
                icon: 'chart',
                tone: 'red',
                needs: ['questions.publish', 'adaptive.manage'],
                also: 'adaptive difficulty',
            },
        ],
    },
    {
        key: 'study',
        label: 'Study',
        labelBn: 'পড়াশোনা',
        title: 'Study and exams',
        titleBn: 'পড়াশোনা ও পরীক্ষা',
        icon: 'book',
        items: [
            {
                href: '/admin/syllabus',
                label: 'Syllabus',
                labelBn: 'সিলেবাস',
                hint: 'Classes, subjects, chapters and videos',
                icon: 'book',
                tone: 'green',
                needs: ['syllabus.edit'],
                also: 'group level topic',
            },
            {
                href: '/admin/exams',
                label: 'Exams',
                labelBn: 'পরীক্ষা',
                hint: 'Make live and model exams',
                icon: 'calendar',
                tone: 'red',
                needs: ['exams.manage'],
                also: '',
            },
            {
                href: '/admin/question-papers',
                label: 'Past papers',
                labelBn: 'বিগত প্রশ্নপত্র',
                hint: 'Whole board, admission and job papers',
                icon: 'book',
                tone: 'blue',
                needs: ['questions.import', 'questions.publish'],
                also: '',
            },
            {
                href: '/admin/coverage',
                label: 'Questions per chapter',
                labelBn: 'কোন অধ্যায়ে কত প্রশ্ন',
                hint: 'See which chapters need more questions',
                icon: 'chart',
                tone: 'amber',
                needs: ['questions.view'],
                also: 'coverage open hide group',
            },
            {
                href: '/admin/coming-soon',
                label: 'Coming soon subjects',
                labelBn: 'শিগগিরই আসছে',
                hint: 'Subjects that have no questions for students yet',
                icon: 'timer',
                tone: 'amber',
                needs: ['questions.view'],
                also: 'missing empty subjects no questions',
            },
            {
                href: '/admin/reading',
                label: 'Reading',
                labelBn: 'পড়ার অধ্যায়',
                hint: 'Textbook pages and chapter text',
                icon: 'book',
                tone: 'green',
                needs: ['syllabus.edit'],
                also: 'textbook pages',
            },
            {
                href: '/admin/textbooks',
                label: 'Textbook files',
                labelBn: 'পাঠ্যবইয়ের ফাইল',
                hint: 'Keep NCTB books on this server',
                icon: 'book',
                tone: 'purple',
                needs: ['syllabus.edit'],
                also: 'pdf upload google drive nctb copy',
            },
            {
                href: '/admin/routines',
                label: 'Exam routines',
                labelBn: 'পরীক্ষার রুটিন',
                hint: 'Dates of public exams, with a countdown',
                icon: 'calendar',
                tone: 'red',
                needs: ['exams.manage'],
                also: '',
            },
            {
                href: '/admin/mock-templates',
                label: 'Mock test patterns',
                labelBn: 'মডেল টেস্টের ছক',
                hint: 'Ready-made mock tests, such as BCS',
                icon: 'timer',
                tone: 'blue',
                needs: ['syllabus.edit'],
                also: 'mock templates',
            },
            {
                href: '/admin/results',
                label: 'Results',
                labelBn: 'ফলাফল',
                hint: 'Result pages students search by roll',
                icon: 'award',
                tone: 'amber',
                needs: ['results.manage'],
                also: '',
            },
            {
                href: '/admin/current-affairs',
                label: 'Current affairs',
                labelBn: 'সাম্প্রতিক বিষয়াবলি',
                hint: 'Monthly news questions for job exams',
                icon: 'megaphone',
                tone: 'red',
                needs: ['syllabus.edit'],
                also: '',
            },
            {
                href: '/admin/ielts',
                label: 'IELTS practice',
                labelBn: 'আইইএলটিএস অনুশীলন',
                hint: 'Writing and Speaking questions and limits',
                icon: 'mic',
                tone: 'purple',
                needs: ['questions.view', 'ai.settings'],
                also: '',
            },
            {
                href: '/admin/curriculum',
                label: 'New curriculum',
                labelBn: 'নতুন শিক্ষাক্রম',
                hint: 'Move classes to a new NCTB curriculum',
                icon: 'refresh',
                tone: 'purple',
                needs: ['syllabus.edit'],
                also: 'curriculum versions',
            },
        ],
    },
    {
        key: 'people',
        label: 'Students',
        labelBn: 'শিক্ষার্থী',
        title: 'Students and teachers',
        titleBn: 'শিক্ষার্থী ও শিক্ষক',
        icon: 'user',
        items: [
            {
                href: '/admin/users',
                label: 'Users',
                labelBn: 'ব্যবহারকারী',
                hint: 'Find anyone, reset a password, block or unblock',
                icon: 'user',
                tone: 'purple',
                needs: ['students.view', 'staff.manage'],
                also: 'accounts staff',
            },
            {
                href: '/admin/board',
                label: 'Student questions',
                labelBn: 'শিক্ষার্থীর প্রশ্ন',
                hint: 'Answer what students asked',
                icon: 'chat',
                tone: 'green',
                needs: ['support.handle', 'classes.teach'],
                also: 'ask board',
            },
            {
                href: '/admin/classes',
                label: 'Classes',
                labelBn: 'ক্লাস',
                hint: 'Every class teachers opened',
                icon: 'book',
                tone: 'amber',
                needs: ['teachers.approve'],
                also: 'assignment homework',
            },
            {
                href: '/teacher',
                label: 'Teacher panel',
                labelBn: 'শিক্ষক প্যানেল',
                hint: 'Your own classes, homework and marks',
                icon: 'pen',
                tone: 'blue',
                needs: ['classes.teach'],
                also: 'creative cq written answers assignment',
            },
            {
                href: '/admin/student-profile-changes',
                label: 'Class change requests',
                labelBn: 'ক্লাস বদলের অনুরোধ',
                hint: 'Students who want another class or group',
                icon: 'refresh',
                tone: 'red',
                needs: ['students.edit'],
                also: 'study change',
            },
            {
                href: '/admin/teachers',
                label: 'Teachers',
                labelBn: 'শিক্ষক',
                hint: 'Approve people who asked to teach',
                icon: 'check',
                tone: 'green',
                needs: ['teachers.approve'],
                also: '',
            },
            {
                href: '/admin/parents',
                label: 'Parents',
                labelBn: 'অভিভাবক',
                hint: 'How parents join, and their weekly text',
                icon: 'phone',
                tone: 'blue',
                needs: ['settings.edit'],
                also: 'guardian weekly text',
            },
            {
                href: '/admin/schools',
                label: 'Schools',
                labelBn: 'স্কুল',
                hint: 'The list students pick their school from',
                icon: 'home',
                tone: 'amber',
                needs: ['schools.manage'],
                also: '',
            },
            {
                href: '/admin/study-groups',
                label: 'Community',
                labelBn: 'কমিউনিটি',
                hint: 'Study groups, reported students, blocked words',
                icon: 'shield',
                tone: 'purple',
                needs: ['students.edit'],
                also: 'moderation',
            },
        ],
    },
    {
        key: 'messages',
        label: 'Messages',
        labelBn: 'বার্তা',
        title: 'Messages and help',
        titleBn: 'বার্তা ও সাহায্য',
        icon: 'megaphone',
        items: [
            {
                href: '/admin/notices',
                label: 'Notices',
                labelBn: 'নোটিশ',
                hint: 'Post on the student notice board',
                icon: 'megaphone',
                tone: 'red',
                needs: ['notices.manage'],
                also: '',
            },
            {
                href: '/admin/campaigns',
                label: 'Send a message',
                labelBn: 'বার্তা পাঠাও',
                hint: 'To a group of students you choose',
                icon: 'mail',
                tone: 'blue',
                needs: ['notices.manage'],
                also: 'campaigns',
            },
            {
                href: '/admin/tickets',
                label: 'Problem reports',
                labelBn: 'সমস্যার রিপোর্ট',
                hint: 'Reply to students who need help',
                icon: 'chat',
                tone: 'green',
                needs: ['support.handle'],
                also: 'support ticket',
            },
            {
                href: '/admin/official',
                label: 'Board notices',
                labelBn: 'বোর্ডের নোটিশ',
                hint: 'Notices and routines from official sites',
                icon: 'list',
                tone: 'amber',
                needs: ['notices.manage'],
                also: 'education board',
            },
            {
                href: '/admin/admission',
                label: 'Admission units',
                labelBn: 'ভর্তির ইউনিট',
                hint: 'University units, their subjects and past question links',
                icon: 'award',
                tone: 'green',
                needs: ['circulars.manage'],
                also: 'university hsc past questions',
            },
            {
                href: '/admin/circulars',
                label: 'Circulars',
                labelBn: 'বিজ্ঞপ্তি',
                hint: 'Admission and job dates and deadlines',
                icon: 'calendar',
                tone: 'purple',
                needs: ['circulars.manage'],
                also: 'exam dates',
            },
            {
                href: '/admin/notifications',
                label: 'Reminders',
                labelBn: 'রিমাইন্ডার',
                hint: 'Daily reminder words, quiet hours, phone alerts',
                icon: 'bell',
                tone: 'amber',
                needs: ['notices.manage'],
                also: 'notifications push',
            },
            {
                href: '/admin/help-articles',
                label: 'Help articles',
                labelBn: 'সাহায্যের লেখা',
                hint: 'The answers on the Help page',
                icon: 'book',
                tone: 'green',
                needs: ['help.manage'],
                also: '',
            },
        ],
    },
    {
        key: 'settings',
        label: 'Settings',
        labelBn: 'সেটিংস',
        title: 'Settings and numbers',
        titleBn: 'সেটিংস ও হিসাব',
        icon: 'gear',
        items: [
            {
                href: '/admin/settings',
                label: 'Settings',
                labelBn: 'সেটিংস',
                hint: 'Sign-in, SMS, AI keys and contacts',
                icon: 'key',
                tone: 'blue',
                needs: ['settings.edit'],
                also: 'google sms ai key limits security font',
            },
            {
                href: '/admin/student-portal',
                label: 'Student menu',
                labelBn: 'শিক্ষার্থীর মেনু',
                hint: 'What students see, and in which language',
                icon: 'home',
                tone: 'green',
                needs: ['settings.edit'],
                also: 'student portal',
            },
            {
                href: '/admin/success',
                label: 'Student numbers',
                labelBn: 'শিক্ষার্থীর হিসাব',
                hint: 'How many study, and how well',
                icon: 'chart',
                tone: 'amber',
                needs: ['analytics.view'],
                also: 'success measures analytics',
            },
            {
                href: '/admin/roles',
                label: 'Roles',
                labelBn: 'রোল',
                hint: 'What each kind of staff may do',
                icon: 'lock',
                tone: 'purple',
                needs: ['roles.manage'],
                also: 'permissions',
            },
            {
                href: '/admin/costs',
                label: 'Costs and sponsors',
                labelBn: 'খরচ ও স্পনসর',
                hint: 'What AI, SMS and the server cost',
                icon: 'chart',
                tone: 'red',
                needs: ['analytics.view'],
                also: '',
            },
            {
                href: '/admin/study-settings',
                label: 'Points and streaks',
                labelBn: 'পয়েন্ট ও স্ট্রিক',
                hint: 'Daily Dose, XP, streak and level rules',
                icon: 'timer',
                tone: 'amber',
                needs: ['settings.edit'],
                also: 'study settings mastery',
            },
            {
                href: '/admin/quests',
                label: 'Quests and badges',
                labelBn: 'কোয়েস্ট ও ব্যাজ',
                hint: 'Goals and badges students earn',
                icon: 'award',
                tone: 'purple',
                needs: ['quests.manage'],
                also: '',
            },
            {
                href: '/admin/leagues',
                label: 'Weekly leagues',
                labelBn: 'সাপ্তাহিক লিগ',
                hint: 'League size and who moves up',
                icon: 'trophy',
                tone: 'amber',
                needs: ['settings.edit'],
                also: '',
            },
            {
                href: '/admin/cq-marking',
                label: 'AI marking and photos',
                labelBn: 'এআই মূল্যায়ন ও ছবি',
                hint: 'How AI marks answers, and daily limits',
                icon: 'pen',
                tone: 'blue',
                needs: ['ai.settings'],
                also: 'snap rubric',
            },
            {
                href: '/admin/public-pages',
                label: 'Public pages',
                labelBn: 'পাবলিক পেজ',
                hint: 'Pages open to Google and visitors',
                icon: 'external',
                tone: 'green',
                needs: ['settings.edit'],
                also: 'seo',
            },
            {
                href: '/admin/app',
                label: 'Android app',
                labelBn: 'অ্যান্ড্রয়েড অ্যাপ',
                hint: 'App version and update link',
                icon: 'phone',
                tone: 'blue',
                needs: ['settings.edit'],
                also: '',
            },
            {
                href: '/admin/audit',
                label: 'Who changed what',
                labelBn: 'কে কী বদলেছে',
                hint: 'Every change staff made, with the time',
                icon: 'list',
                tone: 'red',
                needs: ['audit.view'],
                also: 'audit log history',
            },
        ],
    },
];

/** The places with the pages this staff member may open, leaving out empty ones. */
export function adminMenu(user: AuthUser): AdminPlace[] {
    return places
        .map((p) => ({ ...p, items: p.items.filter((i) => i.needs.some((need) => can(user, need))) }))
        .filter((p) => p.items.length > 0);
}

/** Pages whose name, purpose or place has every word typed, those named so first. */
export function findPages(menu: AdminPlace[], text: string): AdminPage[] {
    const words = text.toLowerCase().split(/\s+/).filter(Boolean);
    if (words.length === 0) return [];
    const has = (about: string) => words.every((w) => about.toLowerCase().includes(w));
    const named = (i: AdminPage) => has(`${i.label} ${i.labelBn} ${i.also}`);

    return menu
        .flatMap((p) => p.items.filter((i) => named(i) || has(`${i.label} ${i.hint} ${p.title} ${p.titleBn}`)))
        .sort((a, b) => Number(named(b)) - Number(named(a)));
}

export const isOpen = (path: string, href: string) => path === href || path.startsWith(href + '/');

// Pages that open from another page, which show that page as their place in the menu.
const within: Record<string, string> = {
    '/admin/students': '/admin/users',
    '/admin/staff': '/admin/users',
};

/** The place and page that an address belongs to, for the menu and the page trail. */
export function whereIs(menu: AdminPlace[], path: string) {
    const inside = Object.keys(within).find((href) => isOpen(path, href));
    for (const place of menu) {
        const page = place.items.find((i) => isOpen(inside ? within[inside] : path, i.href));
        if (page) return { place, page };
    }
    return undefined;
}
