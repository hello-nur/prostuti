import { siteName } from '@/lib/brand';
import LegalPage from '@/components/LegalPage';

export default function Privacy() {
    return (
        <LegalPage title="Privacy policy" updated="28 December 2026">
            <p>
                {siteName} is a free exam-preparation service for students in Bangladesh, on the web and in the Android
                app. Many of our students are under 18, so we collect only what the service needs, and we never sell
                personal data or show advertising based on it.
            </p>

            <h2>What we collect</h2>
            <ul>
                <li>
                    <strong>Account:</strong> your name, and the email address or phone number you sign in with. With
                    Google sign-in we also receive your Google account ID and profile picture.
                </li>
                <li>
                    <strong>Study profile:</strong> your level, class or group, and, if you choose to give them, your
                    institution, district, target exam and a guardian's phone number.
                </li>
                <li>
                    <strong>Study activity:</strong> the tests you take, your answers and scores, bookmarks and notes,
                    question reports, and messages to the AI tutor.
                </li>
                <li>
                    <strong>Pages and area:</strong> which pages you open and when, and the district you are in, worked
                    out from your internet connection. We never record your exact place, and we do not keep your
                    internet address with it. Both are deleted after at most 90 days. We post a notice before we start
                    recording them.
                </li>
                <li>
                    <strong>Results:</strong> roll numbers you check on {siteName} and results you save to My results.
                </li>
                <li>
                    <strong>Contact form:</strong> the name, mobile number or email and message you send us, used only
                    to answer you.
                </li>
                <li>
                    <strong>Payments:</strong> for a paid plan, the number or account you paid from, the amount and the
                    transaction ID. We compare them with the money that reached us. If you delete your account, we keep
                    the amount and the transaction ID for our accounts, without your number.
                </li>
                <li>
                    <strong>Technical:</strong> a session cookie that keeps you signed in, the device name the app sends
                    when you sign in, and server logs used to keep the service secure.
                </li>
            </ul>

            <h2>How we use it</h2>
            <ul>
                <li>To run your account and show your progress, ranks and results across the web and the app.</li>
                <li>
                    To rank students on leaderboards. Leaderboards show your name and district to other students in your
                    group; nothing else.
                </li>
                <li>
                    To help students find classmates. Students from Class 6 up can see and search each other by name,
                    school or college, and see a name, class, school and who is online. You can hide yourself on the
                    Friends page. Students of Class 1 to 5 are never listed.
                </li>
                <li>To fix wrong questions that students report, and to improve questions using answer statistics.</li>
                <li>
                    To see how students study, so that we can improve {siteName} and help a student who is stuck. Staff
                    who are allowed to can see a student's activity day by day, and who looked is recorded.
                </li>
                <li>To send sign-in codes by SMS when you use phone sign-in.</li>
            </ul>

            <h2>AI features</h2>
            <p>
                AI practice and the AI tutor send your question or message, with the chapter it is about, to an AI
                provider (such as Groq, Google Gemini, Anthropic Claude or OpenAI) to write a reply. Photos of questions
                and answers, and your IELTS answers and recordings, are sent the same way when you ask AI to explain,
                mark or score them. We do not send your name, email or phone number with it. AI on your account runs on
                the keys you save on your profile, or on {siteName}’s own key when we share it with you. We keep your
                keys encrypted, send each one only to its own service, and use it only for your own requests; you can
                remove it at any time. On a free plan, a provider may use what is sent to improve its products, so do
                not write private things to the AI. Questions written for one student may be shown to others, without
                saying who asked for them.
            </p>

            <h2>Who can see your data</h2>
            <p>
                Only {siteName} staff who need it for their role, such as reviewers handling a report or an admin
                helping with your account. Every staff change is recorded in an audit log. We share data with service
                providers only to run {siteName} (hosting, SMS and AI providers), and with authorities only when the law
                requires it.
            </p>
            <p>
                To help with a problem or check that the site works, the site's main admin can open {siteName} the way
                you see it, including your private chats. When they test a feature or fix a problem that way, what they
                do shows on your account, also a chat they open or a message they send. They cannot change your password
                that way, and each time they open your account is recorded.
            </p>

            <h2>Private chats</h2>
            <p>
                Friends, teachers with the students of their classes, and staff can write to each other. To keep
                everyone safe, a few admins can read chats when the chat says so, and each time is recorded. Older
                messages between friends, sent before the chat said so, are read only when someone reports one or when
                it suggests that a student may be in danger, or when the main admin opens {siteName} the way you see it.
                You choose whether the people you chat with see when you are online and what you have read, and whether
                friends can write to you; admins always see it. A message you delete leaves the chat, but staff can
                still read it if the chat is checked. The same goes for the first words of a message you change. Photos
                and files in chats are deleted on their own, normally 24 hours after they are sent; the chat shows when.
                One that was reported can stay for up to 7 days more, only for the staff who check it.
            </p>

            <h2>Keeping it safe</h2>
            <p>
                Passwords are stored as one-way hashes, staff accounts can use two-factor sign-in, and the database is
                backed up and encrypted. Secrets such as AI keys never leave the server.
            </p>

            <h2>Your choices</h2>
            <ul>
                <li>You can change your profile at any time on the Profile page.</li>
                <li>You can remove saved results, bookmarks and your AI tutor history yourself.</li>
                <li>
                    You can download your data (profile, tests, answers, XP and pages opened) as a file from{' '}
                    <a href="/profile?section=data">Your data on the Profile page</a>.
                </li>
                <li>
                    You can delete your account there too. You have 7 days to change your mind and undo it; then your
                    account, tests, answers, XP and bookmarks are removed. Question reports you sent stay without your
                    name. Staff accounts are removed by the site owner instead.
                </li>
            </ul>

            <h2>Students under 18</h2>
            <p>
                If you are under 18, please use {siteName} with a parent or guardian's knowledge. A guardian can contact
                us to see or delete their child's data.
            </p>

            <h2>Changes</h2>
            <p>
                If we change this policy in a way that matters, we will post a notice in {siteName} before the change
                takes effect.
            </p>
        </LegalPage>
    );
}
