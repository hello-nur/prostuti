---
version: 1
slug: "resources-js-pages-home-tsx"
primary_target: "resources/js/pages/Home.tsx"
related_targets: ["resources/js/pages/Auth/Login.tsx","resources/js/pages/Auth/Register.tsx"]
---

# Home and sign-in pages

Scope: public front page (resources/js/pages/Home.tsx) and the student sign-in family (Auth/Login, Register, ForgotPassword, ResetCode, ResetPassword, VerifyPhone, VerifyEmail, Code).
Mode: Persuade (home); Operate (sign-in forms) inside the same world.
Audience: Bangladeshi students from Class 1 to HSC, admission and job-exam candidates, mostly on phones; parents checking the site is free and trustworthy.
Job: understand in seconds that Prostuti is free and covers their class, try a real question, then create an account with a mobile number.
Proof on hand: live counts from the database (levels, subjects, chapters, published questions), real questions with explanations, the real feature list. No testimonials, results claims or named teachers exist: do not invent them. Photos are generated illustrations of students and a teacher, not real Prostuti users.
Constraints: existing app tokens (resources/css/app.css) and light/dark by system; Bangla and English side by side; works on a slow phone (lazy images, small WebP).
Open decisions: real photos from the owner to replace the generated ones; an Android download link once one exists.

## Direction contract

THESIS: The front page is an exam bench, not a brochure: in the first viewport the visitor answers a real Prostuti question by filling a ক খ গ ঘ bubble, the way they mark an OMR sheet in the board exam. It refuses the category default of a slogan hero over a grid of same-size feature cards.

OWN-WORLD: Board-exam bottle green (the app's primary) owns whole bands. OMR-sheet paper cards carry vermilion OMR-ink rules, vermilion bubble rings and the black timing marks that run down a real answer sheet's edge; a chosen answer fills with pencil graphite. Display type is Anek Bangla, heavy and condensed, for Bangla and English headlines; Inter and Hind Siliguri stay the reading voice. Labels read like an admit card: small ruled rows, not pills.

STORY: The visitor sees a student studying at home, answers a real question and gets the explanation; reads how much is covered, counted live; picks their class and sees its groups and subjects; meets the teacher who checks every question; sees what else is inside (mock tests, CQ, live exams and ranks, results, AI tutor, the offline Android app); learns it is free; creates an account with a mobile number.

FIRST VIEWPORT: Full-bleed green band. Desktop: left half holds a two-line bilingual headline (Bangla line first), one sentence, primary "Create free account" in vermilion-on-paper contrast and secondary "Sign in"; right half holds the student photo in a tall rounded frame with the OMR question sheet overlapping its lower-left corner, live and answerable. Phone: headline, actions, then the sheet over a cropped photo, all within the first two screens.

FORM: Exam bench: answerable OMR sheet hero, live coverage ledger, class explorer, teacher proof, varied feature plates, free close. List position: derived without a roll. seed: none (unavailable)

FINISH: "unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance"

Signature interaction: tapping an option draws a pencil fill into its bubble (clip-path sweep), then the correct bubble rings green and the explanation unrolls; "Next question" swaps the sheet with a page-turn slide.
Motion grammar: one orchestrated entrance on load (headline lines rise, sheet slides in over the photo), count-up of the ledger numbers when they enter view, nothing else animates on scroll. Reduced motion shows everything at rest.
