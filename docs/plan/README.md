# Prostuti build plan

This folder turns the Prostuti plan into build briefs, one per phase. Each brief is written so a Claude Code session (for example in VS Code) can build it task by task without other context.

Full plan with research, reasons and sources: https://claude.ai/artifact/6Lov514Xznxq671KhagToZ

## Phases

| Phase | File | Months | Opens when |
| --- | --- | --- | --- |
| 0. Foundation | [phase-0-foundation.md](phase-0-foundation.md) | 1 | Now |
| 1. Complete the basics | [phase-1-basics.md](phase-1-basics.md) | 2–5 | Gate 1 is met |
| 2. Make it fun, go wider | [phase-2-fun-and-wider.md](phase-2-fun-and-wider.md) | 6–9 | Gate 2 is met |
| 3. Extras | [phase-3-extras.md](phase-3-extras.md) | 10 onward | Gate 3 is met |

Alongside every phase: [student-experience.md](student-experience.md), the work that makes the student portal friendly and consistent. Do its tasks S.1–S.5 before inviting students at scale.

Then [past-papers-and-admission.md](past-papers-and-admission.md): the exam calendar, whole past papers, their public pages and NCTB book links.

Then [search-and-ai.md](search-and-ai.md): being found on Google and suggested by AI assistants.

[question-pools.md](question-pools.md) explains how practice and test sets are chosen and how AI keeps every chapter stocked.

[paid-plans.md](paid-plans.md) describes Prostuti Plus, Teacher Pro, payments and XP for helpful answers.

[science-lab.md](science-lab.md) describes the 3D science lab and what the admin controls in it.

- **Gate 1:** deploys, backups and roles work; every staff account uses two-factor sign-in.
- **Gate 2:** SSC and HSC chapters have 30 reviewed questions each; 25% of new students come back on day 7.
- **Gate 3:** 35% of new students come back on day 7; 20% of weekly students keep a 7-day streak.

## How to use a brief with Claude Code

1. Open the repository folder in VS Code and start Claude Code.
2. Give it one task at a time, for example:

   > Read `docs/plan/README.md` and `docs/plan/phase-0-foundation.md`. Build task 0.2 only. Follow `server/AGENTS.md` and the skills in `server/.agents/skills`. Work on a new branch, write the tests, run every check in "Definition of done", then summarise what you changed.

3. When the checks pass, push the branch and open a pull request.
4. Ask Claude in the claude.ai chat to review the pull request before you merge it.
5. After merging, tick the task's box in the phase file.

Do the tasks in the order listed unless a task says it can run in parallel.

## Rules for every task

- **Admin first:** everything a task adds is managed from the admin panel. Nothing that an admin might want to change is hard-coded (numbers, wording, limits, on/off switches).
- **Permission:** every new admin screen and action checks a named permission (see task 0.2), never a role name.
- **Audit:** every admin change is written to `audit_logs` (see `server/actions/audit.go`).
- **Two languages:** all student and admin text exists in Bangla and English.
- **App and web together:** a student feature works on the website and in the Android app (`web/` folder), through `/api/v1`. Never break an existing `/api/v1` response; add fields instead of renaming them, because old app versions are still in use.
- **Offline:** practice must keep working without internet in the Android app; changes sync later through `/api/v1/sync`.
- **Tests:** HTTP feature tests in `server/tests/feature/` for every route and rule; browser checks in `server/tests/browser/` for new student screens.
- **Migrations are forward-only:** add new migration files, never edit old ones.
- **No secrets in the repository:** keys live in server settings or `.env`, never in code.
- **Free to study:** what is free today stays free. Paid plans only add extras (see [paid-plans.md](paid-plans.md)), Class 1–5 students are never sold anything, and children see no ads.

## Definition of done (every task)

Run from `server/`:

- `go test ./...` passes
- `go vet ./...` and `gofmt -l .` are clean
- `npm run types:check`, `npm run check` and `npm run build` pass
- The admin screen, the permission and the audit entry exist
- Bangla and English text exist
- The change is described in the pull request with screenshots of new screens

For changes in `web/` (the Android app), also open `web/index.html` in a phone-sized browser window and check the screen works offline.
