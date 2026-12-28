import { siteName } from '@/lib/brand';
import LegalPage from '@/components/LegalPage';

export default function Terms() {
    return (
        <LegalPage title="Terms of use" updated="28 December 2026">
            <p>
                By using {siteName} on the web or in the app, you agree to these terms. They are written to be read, so
                please do.
            </p>

            <h2>The service</h2>
            <p>
                {siteName} is free practice for school, board, admission and job exams. We work hard to check every
                question, but mistakes can slip through. If you find one, report it with one tap, and a reviewer will
                fix it. {siteName} is a study aid and does not replace your textbooks or teachers.
            </p>

            <h2>Results</h2>
            <p>
                Results on {siteName} come from official sources: the education boards, the Public Service Commission,
                recruiting offices and universities. The official publication is always the final word. {siteName} never
                bypasses the captcha on any official site.
            </p>

            <h2>Your account</h2>
            <ul>
                <li>Use your real name and keep your sign-in details to yourself.</li>
                <li>One account per person. Do not sit live exams for someone else or with someone else's help.</li>
                <li>
                    We may block accounts that cheat in live exams, abuse the AI features, spam reports, or try to break
                    or overload the service.
                </li>
            </ul>

            <h2 id="paid-plans">Paid plans</h2>
            <p>
                Practising, reading and testing yourself on {siteName} is free. {siteName} Plus for students from Class
                6 up, and Teacher Pro for teachers, are extra plans that nobody has to buy. Each plan page lists what
                the plan adds, its price and how many days it lasts.
            </p>
            <ul>
                <li>
                    If you are under 18, ask your parent or guardian before you pay. They can also pay from their own
                    account.
                </li>
                <li>
                    You send the money yourself, and the plan is confirmed once our system or a person finds it. While
                    we look, the plan may already be on for a short time; it stops if the money never arrived. We never
                    ask for your bKash, Nagad or bank PIN, password or code.
                </li>
                <li>Nothing renews by itself. When the days end, you are on the free plan again and keep your work.</li>
                <li>
                    If the plan page promises money back, write to support within that time with your transaction ID. We
                    return the money to the account it came from, and the days of that payment end.
                </li>
                <li>
                    Free Plus days won by helping others, or given by us, have no cash value and cannot be passed on.
                </li>
            </ul>

            <h2>AI answers</h2>
            <p>
                AI practice questions and tutor replies are written by a computer and checked by a second AI, not yet by
                a teacher. They can be wrong. Questions labelled AI-written join our review queue before they become
                verified.
            </p>

            <h2>Content</h2>
            <p>
                Past board and admission questions are shown with their source. Explanations are written by {siteName}'s
                team or AI. Please do not copy {siteName}'s questions and explanations in bulk to republish them
                elsewhere.
            </p>
            <p>
                Some SSC Biology, Chemistry and Physics questions come from{' '}
                <a href="https://doi.org/10.17632/krn9bzypsn.2">SSC-BanglaTutor</a> by Eshraque Jabid Ifti, Fihab Ifty,
                Mehadi Hasan, Rahul Chandra Shil, Utshab Kumar Saha, Kazi Tanvir, Mahfujur Rahman and Dipta Gomes
                (Mendeley Data, 2025), shared under <a href="https://creativecommons.org/licenses/by/4.0/">CC BY 4.0</a>
                . We picked and corrected them, reworded many, and wrote the explanations.
            </p>
            <p>
                Many multiple-choice questions for SSC, HSC and job exams come from{' '}
                <a href="https://huggingface.co/datasets/samanjoy2/BnMMLU">BnMMLU</a> by Saman Sarker Joy and Swakkhar
                Shatabda (<a href="https://doi.org/10.18653/v1/2026.findings-acl.593">Findings of ACL 2026</a>), shared
                under <a href="https://creativecommons.org/licenses/by-sa/4.0/">CC BY-SA 4.0</a>. We left some out,
                sorted the rest into chapters and tidied their formulas. These questions stay under that licence, so you
                may share them with the same credit.
            </p>
            <p>
                Some science and mathematics questions for Class 8, SSC and HSC come from{' '}
                <a href="https://github.com/sheikhshafayat/BEnQA">BEnQA</a> by Sheikh Shafayat, H M Quamran Hasan,
                Minhajur Rahman Chowdhury Mahim, Rifki Afina Putri, James Thorne and Alice Oh (
                <a href="https://arxiv.org/abs/2403.10900">Findings of ACL 2024</a>), shared under{' '}
                <a href="https://creativecommons.org/licenses/by-sa/4.0/">CC BY-SA 4.0</a>. We left some out, sorted the
                rest into chapters and corrected mistakes. These questions stay under that licence too.
            </p>

            <h2>Changes and availability</h2>
            <p>
                We may change or pause features to keep {siteName} running well. We will announce important changes in
                Notices. {siteName} is provided as it is, without guarantees about results in any exam.
            </p>
        </LegalPage>
    );
}
