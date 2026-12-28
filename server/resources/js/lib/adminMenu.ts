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
    /** The sub-menu it is in, in a place that has them. */
    group?: string;
}

/** A sub-menu inside a place. */
export interface AdminGroup {
    key: string;
    label: string;
    labelBn: string;
    icon: IconName;
}

export interface AdminPlace {
    key: string;
    /** The short name in the menu; title is the full one above its pages. */
    label: string;
    labelBn: string;
    title: string;
    titleBn: string;
    icon: IconName;
    /** Sub-menus, for a place with too many pages for one list. */
    groups?: AdminGroup[];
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
                href: '/admin/question-packs',
                label: 'Question packs',
                labelBn: 'প্রশ্নের প্যাকেট',
                hint: 'Add a large open collection, or hide it all at once',
                icon: 'upload',
                tone: 'purple',
                needs: ['questions.import'],
                also: 'BnMMLU import dataset',
            },
            {
                href: '/admin/answer-checks',
                label: 'Fix wrong answers',
                labelBn: 'ভুল উত্তর ঠিক করো',
                hint: 'Send 50 or 100 questions to the AI, which corrects wrong answers',
                icon: 'check',
                tone: 'green',
                needs: ['questions.import'],
                also: 'answer check key correct queue',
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
                href: '/admin/lab',
                label: 'Science lab',
                labelBn: 'বিজ্ঞান ল্যাব',
                hint: '3D experiments, daily limits, subjects on or off',
                icon: 'flask',
                tone: 'purple',
                needs: ['lab.manage'],
                also: '3d experiment practical practice limit chemistry physics biology math',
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
                href: '/admin/student-activity',
                label: 'Student activity',
                labelBn: 'শিক্ষার্থীর কার্যক্রম',
                hint: 'What each student did, day by day',
                icon: 'chart',
                tone: 'blue',
                needs: ['students.activity'],
                also: 'log graph history location area time',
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
            {
                href: '/admin/chat-checks',
                label: 'Chat checks',
                labelBn: 'চ্যাট যাচাই',
                hint: 'Reported messages, and chats with teachers',
                icon: 'chat',
                tone: 'red',
                needs: ['chats.check'],
                also: 'message report teacher student',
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
                href: '/admin/chats',
                label: 'Private chat',
                labelBn: 'ব্যক্তিগত চ্যাট',
                hint: 'Write to staff, and as an admin to any student',
                icon: 'chat',
                tone: 'blue',
                needs: ['dashboard.view'],
                also: 'staff chat message talk student',
            },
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
        groups: [
            { key: 'site', label: 'Site and support', labelBn: 'সাইট ও সাপোর্ট', icon: 'home' },
            { key: 'accounts', label: 'Accounts and staff', labelBn: 'অ্যাকাউন্ট ও স্টাফ', icon: 'lock' },
            { key: 'plans', label: 'Plans and payments', labelBn: 'প্ল্যান ও পেমেন্ট', icon: 'award' },
            { key: 'chat', label: 'Chat', labelBn: 'চ্যাট', icon: 'chat' },
            { key: 'ai', label: 'AI', labelBn: 'এআই', icon: 'sparkles' },
            { key: 'study', label: 'Study, points and games', labelBn: 'পড়া, পয়েন্ট ও খেলা', icon: 'trophy' },
            { key: 'numbers', label: 'Numbers and history', labelBn: 'হিসাব ও ইতিহাস', icon: 'chart' },
        ],
        items: [
            {
                group: 'site',
                href: '/admin/website',
                label: 'Name and logo',
                labelBn: 'নাম ও লোগো',
                hint: 'The website’s name, logo, tab icon and address',
                icon: 'flag',
                tone: 'amber',
                needs: ['website.edit'],
                also: 'settings website app name favicon icon brand facebook youtube',
            },
            {
                group: 'accounts',
                href: '/admin/account',
                label: 'My account',
                labelBn: 'আমার অ্যাকাউন্ট',
                hint: 'Your own name, picture, email, number and password',
                icon: 'user',
                tone: 'green',
                needs: ['dashboard.view'],
                also: 'profile details phone password two-factor',
            },
            {
                group: 'site',
                href: '/admin/settings?section=site',
                label: 'Notice and contacts',
                labelBn: 'নোটিশ ও যোগাযোগ',
                hint: 'The message on every page, the support form, email and phone',
                icon: 'megaphone',
                tone: 'red',
                needs: ['settings.edit'],
                also: 'settings support help number email banner',
            },
            {
                group: 'site',
                href: '/admin/settings?section=look',
                label: 'Font',
                labelBn: 'ফন্ট',
                hint: 'The letters of the whole website, for everyone',
                icon: 'pen',
                tone: 'purple',
                needs: ['settings.edit'],
                also: 'settings look typeface letters',
            },
            {
                group: 'site',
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
                group: 'site',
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
                group: 'site',
                href: '/admin/legal',
                label: 'Privacy policy and terms',
                labelBn: 'গোপনীয়তা নীতি ও শর্তাবলি',
                hint: 'What the two pages say, in English and Bangla',
                icon: 'shield',
                tone: 'purple',
                needs: ['settings.edit'],
                also: 'legal rules conditions policy',
            },
            {
                group: 'site',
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
                group: 'site',
                href: '/admin/settings?section=alerts',
                label: 'Error alerts',
                labelBn: 'সমস্যার সতর্কতা',
                hint: 'Who hears about it when the site breaks',
                icon: 'bell',
                tone: 'amber',
                needs: ['settings.edit'],
                also: 'settings monitoring',
            },
            {
                group: 'accounts',
                href: '/admin/settings?section=signin',
                label: 'Sign-in',
                labelBn: 'সাইন-ইন',
                hint: 'How students create an account and sign in',
                icon: 'user',
                tone: 'blue',
                needs: ['settings.edit'],
                also: 'settings google login register password',
            },
            {
                group: 'accounts',
                href: '/admin/settings?section=sms',
                label: 'SMS codes',
                labelBn: 'এসএমএস কোড',
                hint: 'The SMS company and the code message',
                icon: 'phone',
                tone: 'green',
                needs: ['settings.edit'],
                also: 'settings otp gateway',
            },
            {
                group: 'accounts',
                href: '/admin/settings?section=changes',
                label: 'Class changes',
                labelBn: 'ক্লাস বদল',
                hint: 'How often a student may change class',
                icon: 'refresh',
                tone: 'amber',
                needs: ['settings.edit'],
                also: 'settings study change',
            },
            {
                group: 'accounts',
                href: '/admin/settings?section=security',
                label: 'Staff safety',
                labelBn: 'স্টাফের নিরাপত্তা',
                hint: 'Two-factor, sign-out time, deleted accounts',
                icon: 'shield',
                tone: 'red',
                needs: ['settings.edit'],
                also: 'settings security session',
            },
            {
                group: 'accounts',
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
                group: 'plans',
                href: '/admin/payments',
                label: 'Payments',
                labelBn: 'পেমেন্ট',
                hint: 'All payments by method, day and status; free days',
                icon: 'check',
                tone: 'green',
                needs: ['payments.manage'],
                also: 'bkash nagad rocket bank money transaction history trxid refund approve income',
            },
            {
                group: 'plans',
                href: '/admin/payments/received',
                label: 'Money received',
                labelBn: 'পাওয়া টাকা',
                hint: 'What arrived, the phone that reports it, paste a statement',
                icon: 'phone',
                tone: 'blue',
                needs: ['payments.manage'],
                also: 'sms forward phone statement automatic check bkash nagad rocket bank transaction trxid',
            },
            {
                group: 'plans',
                href: '/admin/plans',
                label: 'Plans and prices',
                labelBn: 'প্ল্যান ও দাম',
                hint: 'Plus and Teacher Pro: prices, features, payment numbers, XP for helping',
                icon: 'award',
                tone: 'amber',
                needs: ['payments.manage'],
                also: 'premium free paid subscription price taka bkash nagad helper xp month year',
            },
            {
                group: 'chat',
                href: '/admin/chat-settings',
                label: 'Chat settings',
                labelBn: 'চ্যাটের সেটিংস',
                hint: 'Who can chat, files, chosen people, limits, safety',
                icon: 'chat',
                tone: 'blue',
                needs: ['chats.check'],
                also: 'message photo file hours days duration premium free turn on off typing',
            },
            {
                group: 'ai',
                href: '/admin/ai-services',
                label: 'AI services',
                labelBn: 'এআই সার্ভিস',
                hint: 'Groq, Gemini and Claude: who uses them, keys and limits',
                icon: 'sparkles',
                tone: 'purple',
                needs: ['ai.settings'],
                also: 'settings groq gemini claude key tutor limits free paid students teachers',
            },
            {
                group: 'ai',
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
                group: 'study',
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
                group: 'study',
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
                group: 'study',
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
                group: 'study',
                href: '/admin/settings?section=content',
                label: 'Question targets',
                labelBn: 'প্রশ্নের লক্ষ্য',
                hint: 'Targets and curriculum years',
                icon: 'book',
                tone: 'green',
                needs: ['settings.edit'],
                also: 'settings coverage quality curriculum',
            },
            {
                group: 'numbers',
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
                group: 'numbers',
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
                group: 'numbers',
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

/** The address the menu knows a page by. The parts of Settings share one address and differ in their section. */
export function menuPath(url: string): string {
    const [path, query] = url.split('#')[0].split('?');
    return path === '/admin/settings'
        ? `${path}?section=${new URLSearchParams(query ?? '').get('section') ?? 'site'}`
        : path;
}

/** The sub-menus of a place that hold pages this staff member may open. */
export const groupsOf = (place: AdminPlace) =>
    (place.groups ?? [])
        .map((g) => ({ ...g, items: place.items.filter((i) => i.group === g.key) }))
        .filter((g) => g.items.length > 0);

/** The places with the pages this staff member may open, leaving out empty ones. */
/** Private chats, which stay closed to a Super admin who only looks around as someone else. */
const fullOnly = ['/admin/chats', '/admin/chat-checks'];

export function adminMenu(user: AuthUser, looksOnly = false): AdminPlace[] {
    return places
        .map((p) => ({
            ...p,
            items: p.items.filter(
                (i) => i.needs.some((need) => can(user, need)) && !(looksOnly && fullOnly.includes(i.href)),
            ),
        }))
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
    const at = inside ? within[inside] : path;
    // The longest address wins, so a page below another one is itself and not its parent.
    return menu
        .flatMap((place) => place.items.filter((i) => isOpen(at, i.href)).map((page) => ({ place, page })))
        .sort((a, b) => b.page.href.length - a.page.href.length)[0] as
        | { place: AdminPlace; page: AdminPage }
        | undefined;
}
