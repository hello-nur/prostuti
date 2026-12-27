# Paid plans and XP for helping

Prostuti earns from two optional plans. They only add extras: nothing that was free is taken away. Full reasons and research: https://claude.ai/artifact/ASi87SnTBjJX4HJ6dXSXND

## Who gets what

| Who | Free | Paid |
| --- | --- | --- |
| Class 1–5 students | Everything they had | Nothing is shown or sold to them |
| Class 6 and up, admission and job students | Everything they had | Prostuti Plus |
| Parents | Everything | Can pay for a child's Plus |
| Teachers whose only staff work is teaching | Everything they had | Teacher Pro |
| Admins and other staff | Everything, with the teacher tools | Nothing is sold to them |

`actions.PlanOf` is the one place that decides this.

## Where admins change it

Everything is in Admin → Settings → Plans and payments, behind the `payments.manage` permission.

- **Plans and prices** (`/admin/plans`): prices for 1 month, 3 months and 1 year (0 does not offer that length), who gets each feature (paid, everyone, off), battles and groups with Plus, papers in 30 days, payment numbers, reminders, refund days, and XP for helping.
- **Payments** (`/admin/payments`): approve, refuse or mark as returned, the month's income, and free days for one person.
- Chat, group file and AI limits for Plus stay on their own pages: Chat settings, Community and AI services. The plan page lists a limit only when Plus gives more than free.

Until bKash, Nagad or a bank account is on and has a number, the plan pages say that payment opens soon and take no money.

## How a payment works

1. The person sends the money themselves, then types the number it came from and the transaction ID.
2. Staff get a notification, find the transaction in their own statement, and approve or refuse it. A transaction ID counts once.
3. Approving adds the days after any that are left (`actions.AddPlanDays`, one row in `plan_days` for each change). Nothing renews by itself.
4. A reminder goes out before the end, and one message when it has ended.

Never ask for a PIN, password, code or API key in the panel or in chat.

## XP for helping

When a student picks the best answer to their own post in a study group, its writer earns XP, for the group's goal too. One post pays once, the same two students once a day, and a helper for a limited number of answers a day. Every Saturday the best helpers of the week get free Plus days and the “Top helper” badge. XP is never turned into cash.

## Tasks

- [x] P.1 Plans, prices, features and payment numbers in admin
- [x] P.2 Plan pages for students, parents and teachers, payments and approval
- [x] P.3 Exam plan, paper sets, and Plus limits for battles, groups, chat and AI
- [x] P.4 XP for best answers and weekly free Plus days
- [ ] P.5 The exam plan in the Android app (the app already gets the higher limits, and `/api/v1/me` sends `plus_until`)
- [ ] P.6 A payment gateway, once about 100 people pay
