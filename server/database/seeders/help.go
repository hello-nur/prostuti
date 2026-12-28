package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type helpArticle struct {
	slug, category   string
	titleEn, titleBn string
	bodyEn, bodyBn   string
}

// Categories hold both languages, "English · বাংলা"; the Help page shows the half in the student's language.
const (
	helpStart    = "Getting started · শুরু করা"
	helpPractice = "Practice and tests · অনুশীলন ও পরীক্ষা"
	helpStreaks  = "Streaks, XP and leagues · স্ট্রিক, XP ও লিগ"
	helpAccount  = "Your account · তোমার অ্যাকাউন্ট"
)

// helpArticles are the starter Help articles. Numbers that admins can change in settings, such as XP or the Daily Dose
// size, are not written here: the articles point to the page that shows the current ones.
var helpArticles = []helpArticle{
	{
		"what-is-prostuti", helpStart,
		"What is Prostuti?", "প্রস্তুতি কী?",
		"Prostuti is a free place to prepare for class tests, SSC, HSC, admission and job exams. " +
			"Practise any chapter and see the right answer as soon as you choose, take timed mock tests, " +
			"read past board questions and keep a Daily Dose going every day.\n\n" +
			"Many questions are written by AI or come from open question collections, and teachers have not checked them all yet. A label shows the ones AI wrote. If an answer looks wrong, compare it with your textbook and tap Report a mistake under the question.\n\n" +
			"Practising, reading and testing yourself are free, and there are no ads for children. Prostuti Plus is an extra plan from Class 6 up that nobody has to buy.",
		"প্রস্তুতি হলো ক্লাস টেস্ট, এসএসসি, এইচএসসি, ভর্তি ও চাকরির পরীক্ষার প্রস্তুতির একটি ফ্রি জায়গা। " +
			"যেকোনো অধ্যায় অনুশীলন করো, উত্তর বেছে নিলেই সঠিক উত্তর দেখবে, সময় ধরে মডেল টেস্ট দাও, " +
			"আগের বোর্ড প্রশ্ন পড়ো আর প্রতিদিন আজকের ডোজ চালিয়ে যাও।\n\n" +
			"অনেক প্রশ্ন AI-এর লেখা বা উন্মুক্ত প্রশ্নসংগ্রহ থেকে নেওয়া, আর শিক্ষকেরা এখনো সবগুলো যাচাই করেননি। কোনগুলো AI-এর লেখা, তা চিহ্ন দেখে বুঝবে। উত্তর ভুল মনে হলে পাঠ্যবইয়ের সাথে মিলিয়ে দেখো আর প্রশ্নের নিচে “ভুল জানাও” চাপো।\n\n" +
			"অনুশীলন, পড়া ও পরীক্ষা দেওয়া ফ্রি, শিশুদের কোনো বিজ্ঞাপন দেখানো হয় না। ৬ষ্ঠ শ্রেণি থেকে প্রস্তুতি প্লাস নামে বাড়তি একটি প্ল্যান আছে, যা কেনা জরুরি নয়।",
	},
	{
		"choosing-your-group", helpStart,
		"Choosing your class or group", "তোমার ক্লাস বা গ্রুপ বেছে নেওয়া",
		"Your group, such as SSC Science or HSC Humanities, decides which subjects, chapters and mock tests you see. " +
			"You pick it the first time you sign in.\n\n" +
			"To change it later, open Profile and choose the new group. Some changes are checked by our team first; " +
			"you will get a notice in your Inbox when the change is done.",
		"তোমার গ্রুপ, যেমন এসএসসি বিজ্ঞান বা এইচএসসি মানবিক, ঠিক করে তুমি কোন বিষয়, অধ্যায় আর মডেল টেস্ট দেখবে। " +
			"প্রথমবার সাইন ইন করার সময় তুমি এটি বেছে নাও।\n\n" +
			"পরে বদলাতে চাইলে প্রোফাইলে গিয়ে নতুন গ্রুপ বেছে নাও। কিছু পরিবর্তন আগে আমাদের টিম দেখে নেয়; " +
			"পরিবর্তন হয়ে গেলে ইনবক্সে জানিয়ে দেওয়া হবে।",
	},
	{
		"daily-dose", helpStreaks,
		"Daily Dose and your streak", "আজকের ডোজ ও তোমার স্ট্রিক",
		"The Daily Dose is a short set of questions picked for you each day: first questions you got wrong before, " +
			"then your next chapter, then a mixed one. Start it from Home.\n\n" +
			"Finish it and your streak grows by one day. Miss a day and the streak starts again from zero, " +
			"unless a streak freeze saves it. Days follow Bangladesh time.\n\n" +
			"Open How streaks and XP work on Home to see the current numbers.",
		"আজকের ডোজ হলো প্রতিদিন তোমার জন্য বাছাই করা ছোট একটি প্রশ্নের সেট: আগে যেগুলো ভুল করেছিলে, " +
			"তারপর তোমার পরের অধ্যায়, তারপর একটি মিশ্র প্রশ্ন। হোম থেকে শুরু করো।\n\n" +
			"শেষ করলে তোমার স্ট্রিক এক দিন বাড়ে। একদিন বাদ গেলে স্ট্রিক আবার শূন্য থেকে শুরু হয়, " +
			"যদি না স্ট্রিক ফ্রিজ সেটি বাঁচায়। দিন গোনা হয় বাংলাদেশ সময়ে।\n\n" +
			"এখনকার সংখ্যাগুলো দেখতে হোমে “স্ট্রিক ও XP কীভাবে বাড়ে” খোলো।",
	},
	{
		"streak-freezes", helpStreaks,
		"Streak freezes", "স্ট্রিক ফ্রিজ",
		"A streak freeze keeps your streak alive on a day you miss the Daily Dose. You earn one after a run of days in a row, " +
			"and it is used by itself; you do not need to do anything.\n\n" +
			"On Home, a day saved by a freeze shows a snowflake ❄ in your week.",
		"স্ট্রিক ফ্রিজ তোমার স্ট্রিক বাঁচিয়ে রাখে যেদিন আজকের ডোজ বাদ যায়। টানা কয়েক দিন শেষ করলে একটি পাও, " +
			"আর এটি নিজে থেকেই ব্যবহার হয়; তোমাকে কিছু করতে হয় না।\n\n" +
			"হোমে তোমার সপ্তাহে ফ্রিজ দিয়ে বাঁচানো দিনে একটি তুষারকণা ❄ দেখাবে।",
	},
	{
		"xp-and-leagues", helpStreaks,
		"XP and weekly leagues", "XP ও সাপ্তাহিক লিগ",
		"You earn XP for right answers, for finishing the Daily Dose and for finishing mock tests.\n\n" +
			"Each week you race students of your group in a small league. A new week starts every Saturday, Bangladesh time. " +
			"The top students move up to the next league, and everyone starts the new week at zero XP.\n\n" +
			"Your Leaderboard shows your league, your place and how many move up.",
		"সঠিক উত্তর, আজকের ডোজ শেষ করা আর মডেল টেস্ট শেষ করার জন্য তুমি XP পাও।\n\n" +
			"প্রতি সপ্তাহে তুমি নিজের গ্রুপের শিক্ষার্থীদের সাথে একটি ছোট লিগে প্রতিযোগিতা করো। বাংলাদেশ সময়ে প্রতি শনিবার নতুন সপ্তাহ শুরু হয়। " +
			"শীর্ষের শিক্ষার্থীরা পরের লিগে ওঠে, আর নতুন সপ্তাহে সবাই শূন্য XP থেকে শুরু করে।\n\n" +
			"লিডারবোর্ডে তোমার লিগ, তোমার অবস্থান আর কতজন উপরে উঠবে তা দেখা যায়।",
	},
	{
		"mock-tests", helpPractice,
		"Mock tests and negative marking", "মডেল টেস্ট ও নেগেটিভ মার্কিং",
		"Practice shows the answer right after you choose. A mock test is like the real exam: it is timed, " +
			"and you see the answers only after you submit.\n\n" +
			"With negative marking on, each wrong answer takes away part of a mark (the test page says how much), " +
			"so leaving a question blank can be better than guessing. Admission and BCS tests usually use it.\n\n" +
			"Start one from Mock test: pick subjects, open a subject to choose only some chapters, then set the number of questions and the time.",
		"অনুশীলনে উত্তর বেছে নিলেই সঠিক উত্তর দেখা যায়। মডেল টেস্ট আসল পরীক্ষার মতো: সময় বাঁধা থাকে, " +
			"আর জমা দেওয়ার পরেই উত্তর দেখা যায়।\n\n" +
			"নেগেটিভ মার্কিং চালু থাকলে প্রতিটি ভুল উত্তরে নম্বরের একটি অংশ কাটা যায় (কত কাটবে টেস্টের পাতায় লেখা থাকে), " +
			"তাই আন্দাজে উত্তর দেওয়ার চেয়ে খালি রাখা ভালো হতে পারে। ভর্তি ও বিসিএস পরীক্ষায় সাধারণত এটি থাকে।\n\n" +
			"মডেল টেস্ট থেকে শুরু করো: বিষয় বেছে নাও, কিছু অধ্যায় বাছতে বিষয়টি খোলো, তারপর প্রশ্নের সংখ্যা ও সময় ঠিক করো।",
	},
	{
		"saving-questions", helpPractice,
		"Saving and printing questions", "প্রশ্ন সংরক্ষণ ও প্রিন্ট করা",
		"Tap ☆ Save on any question in practice, a test, the board questions or the creative questions. " +
			"Saved questions wait for you under Saved questions, where you can add a note to remember why.\n\n" +
			"Use Print or save as PDF there to print them or keep them as a file for revision.",
		"অনুশীলন, টেস্ট, বোর্ড প্রশ্ন বা সৃজনশীল প্রশ্নের যেকোনো প্রশ্নে “☆ সংরক্ষণ” চাপো। " +
			"সংরক্ষিত প্রশ্নগুলো “সংরক্ষিত প্রশ্ন” পাতায় থাকবে, সেখানে কেন রাখলে তা মনে রাখতে একটি নোট লিখতে পারো।\n\n" +
			"সেখানে “প্রিন্ট করো বা PDF হিসেবে রাখো” দিয়ে প্রিন্ট করো বা রিভিশনের জন্য ফাইল হিসেবে রেখে দাও।",
	},
	{
		"report-a-mistake", helpPractice,
		"Reporting a wrong question", "ভুল প্রশ্ন জানানো",
		"If an answer, an option or an explanation looks wrong, tap Report a mistake under the question and say what is wrong. " +
			"A teacher checks it and fixes the question for everyone.\n\n" +
			"For a problem with the website itself, use Report a problem at the bottom of any page. We usually reply within a day.",
		"কোনো উত্তর, অপশন বা ব্যাখ্যা ভুল মনে হলে প্রশ্নের নিচে “ভুল জানাও” চাপো আর কী ভুল তা লেখো। " +
			"একজন শিক্ষক যাচাই করে সবার জন্য প্রশ্নটি ঠিক করে দেবেন।\n\n" +
			"ওয়েবসাইটের কোনো সমস্যার জন্য যেকোনো পাতার নিচে “সমস্যা জানাও” ব্যবহার করো। সাধারণত এক দিনের মধ্যে উত্তর দিই।",
	},
	{
		"practise-offline", helpPractice,
		"Practising without internet", "ইন্টারনেট ছাড়া অনুশীলন",
		"Open a subject and tap Download for offline. Its questions are kept on your phone, " +
			"and Practise offline works even when the internet is off.\n\n" +
			"The Prostuti Android app also works offline and sends your answers to your account the next time you are online.",
		"একটি বিষয় খুলে “অফলাইনে রাখো” চাপো। এর প্রশ্নগুলো তোমার ফোনে থেকে যাবে, " +
			"আর ইন্টারনেট বন্ধ থাকলেও “অফলাইনে অনুশীলন করো” কাজ করবে।\n\n" +
			"প্রস্তুতির অ্যান্ড্রয়েড অ্যাপও অফলাইনে চলে, আর পরের বার অনলাইনে এলে তোমার উত্তরগুলো অ্যাকাউন্টে পাঠিয়ে দেয়।",
	},
	{
		"your-account", helpAccount,
		"Changing your password or details", "পাসওয়ার্ড বা তথ্য বদলানো",
		"Open Profile from the menu to change your name, class, school or district. Use Change password there to set a new password.\n\n" +
			"Forgot your password? On the sign-in page tap Forgot password and follow the steps there. Add your email in Profile, under Password, so that we can send you a link.\n\n" +
			"Other students can see your name, class and school, never your phone number. To hide yourself, open Friends and turn off “Show me to other students”.",
		"নাম, ক্লাস, স্কুল বা জেলা বদলাতে মেনু থেকে প্রোফাইল খোলো। নতুন পাসওয়ার্ড দিতে সেখানে “পাসওয়ার্ড বদলাও” ব্যবহার করো।\n\n" +
			"পাসওয়ার্ড ভুলে গেছ? সাইন ইন পাতায় “পাসওয়ার্ড ভুলে গেছেন?” চেপে সেখানকার ধাপগুলো অনুসরণ করো। প্রোফাইলের পাসওয়ার্ড অংশে তোমার ইমেইল যোগ করে রাখো, তাহলে আমরা একটি লিংক পাঠাতে পারব।\n\n" +
			"অন্য শিক্ষার্থীরা তোমার নাম, শ্রেণি ও স্কুল দেখতে পারে, কখনো ফোন নম্বর নয়। নিজেকে লুকাতে বন্ধুরা পাতায় গিয়ে “অন্য শিক্ষার্থীদের আমাকে দেখাও” বন্ধ করো।",
	},
}

// Help adds the starter Help articles to an empty help centre. Once there is any article it does nothing, so an article
// an admin edited or deleted is never changed or brought back, and it is safe on every deploy.
func Help(ctx context.Context) error {
	seeded, err := db.Table("help_articles").Exists(ctx)
	if err != nil {
		return err
	}
	if seeded {
		return nil
	}
	for i, a := range helpArticles {
		article := models.HelpArticle{
			Slug: a.slug, Category: a.category, TitleEn: a.titleEn, TitleBn: a.titleBn,
			BodyEn: a.bodyEn, BodyBn: a.bodyBn, Published: true, Sort: i + 1,
		}
		if err := model.Create(ctx, &article); err != nil {
			return err
		}
	}

	return nil
}
