# Paid plans and XP for helping

Prostuti earns from two optional plans. They only add extras: nothing that was free is taken away. Full reasons and research: https://claude.ai/artifact/ASi87SnTBjJX4HJ6dXSXND

## Who gets what

| Who | Free | Paid |
| --- | --- | --- |
| Class 1–5 students | Everything they had | Nothing is shown or sold to them |
| Class 6 and up, admission and job students | Everything they had | Prostuti Plus |
| Parents | Everything | Can pay for a child's Plus |
| Teachers whose only staff work is teaching | Everything they had, and the exam plan | Teacher Pro |
| Admins and other staff | Everything, with the teacher tools and the exam plan | Nothing is sold to them |

`actions.PlanOf` is the one place that decides this.

## Where admins change it

Everything is in Admin → Settings → Plans and payments, behind the `payments.manage` permission.

- **Plans and prices** (`/admin/plans`): prices for 1 month, 3 months and 1 year (0 does not offer that length), who gets each feature (paid, everyone, off), battles and groups with Plus, papers in 30 days, ways to pay, automatic approval, the hours a plan is on while a payment is looked for, reminders, refund days, and XP for helping.
- **Payments** (`/admin/payments`): the transaction history, filtered by status, method, days or a search; approve, refuse or mark as returned; free days for one person.
- **Money received** (`/admin/payments/received`): what really arrived, the phones that report it, and a box to paste messages or statement lines.
- Chat, group file and AI limits for Plus stay on their own pages: Chat settings, Community and AI services. The plan page lists a limit only when Plus gives more than free.

Until bKash, Nagad, Rocket, a bank account or another way is on and has a number, the plan pages say that payment opens soon and take no money.

## How a payment works

1. The person sends the money themselves, with Send Money or a bank transfer, then types the number it came from and the transaction ID.
2. The system looks for that ID in Money received. When the method, the ID, the amount and the sender's number match, it approves the payment. Each receipt pays once.
3. When the money is not there yet, the plan is on for 24 hours (changeable) while it is looked for. A person gets this once until a payment of theirs is approved. If the money arrives, the payment is approved by itself; if it does not, the plan pauses and staff get a notification.
4. Anything that does not match waits for staff, who see why. The system never refuses by itself.
5. Approving adds the days after any that are left (`actions.AddPlanDays`, one row in `plan_days` for each change). Nothing renews by itself.
6. A reminder goes out before the end, and one message when it has ended.

### How the site learns that money arrived

A personal bKash, Nagad or bank account has no way for a website to read its history. So one of two things tells the site:

- **A phone** with the payment SIM. A free app on it, [SMS to URL Forwarder](https://github.com/bogkonstantin/android_income_sms_gateway_webhook), passes on the messages of the payment services to `POST /api/v1/payment-phones/{phone}/messages`. Each one is signed with the phone's secret (HMAC-SHA-256, `X-Signature`), and only messages from the sender names set in Plans and prices are read. The message is not kept, only the ID, amount and sender. If the site or the phone is offline, the app tries again.
- **Staff paste** the messages, or lines with the ID, amount and sender.

`actions.ReadReceipt` reads bKash, Nagad and Rocket messages, and bank messages that name an amount and a transaction ID. The samples in the tests come from public examples, not from the owner's phone, so check one real message of each service first: the phone's row in Money received says when a message could not be read. A forged sender name on an SMS is possible, though rare; compare Money received with the real statement now and then.

Never ask for a PIN, password, code or API key in the panel or in chat.

## XP for helping

When a student picks the best answer to their own post in a study group, its writer earns XP, for the group's goal too. One post pays once, the same two students once a day, and a helper for a limited number of answers a day. Every Saturday the best helpers of the week get free Plus days and the “Top helper” badge. XP is never turned into cash.

## Tasks

- [x] P.1 Plans, prices, features and payment numbers in admin
- [x] P.2 Plan pages for students, parents and teachers, payments and approval
- [x] P.3 Exam plan, paper sets, and Plus limits for battles, groups, chat and AI
- [x] P.4 XP for best answers and weekly free Plus days
- [x] P.5 Automatic check of Send Money payments, by phone or pasted statement, and the transaction history
- [ ] P.6 The exam plan in the Android app (the app already gets the higher limits, and `/api/v1/me` sends `plus_until`)
- [ ] P.7 A payment gateway, once about 100 people pay
