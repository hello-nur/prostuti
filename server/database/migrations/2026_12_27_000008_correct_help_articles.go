package migrations

import (
	"context"

	"go.laravel.com/db"
)

// correctedHelp are sentences of the starter Help articles that were not true, each with what replaces it.
var correctedHelp = [][2]string{
	{"Teachers check every question before you see it. If you still find a mistake, tap Report a mistake under the question.", "Many questions are written by AI or come from open question collections, and teachers have not checked them all yet. A label shows which ones. If an answer looks wrong, compare it with your textbook and tap Report a mistake under the question."},
	{"প্রতিটি প্রশ্ন তোমার সামনে আসার আগে শিক্ষকরা যাচাই করেন। তবুও ভুল পেলে প্রশ্নের নিচে “ভুল জানাও” চাপো।", "অনেক প্রশ্ন AI-এর লেখা বা উন্মুক্ত প্রশ্নসংগ্রহ থেকে নেওয়া, আর শিক্ষকেরা এখনো সবগুলো যাচাই করেননি। কোনগুলো, তা চিহ্ন দেখে বুঝবে। উত্তর ভুল মনে হলে পাঠ্যবইয়ের সাথে মিলিয়ে দেখো আর প্রশ্নের নিচে “ভুল জানাও” চাপো।"},
	{"see the answer with an explanation right after you choose", "see the right answer as soon as you choose"},
	{"উত্তর বেছে নিলেই ব্যাখ্যাসহ সঠিক উত্তর দেখবে", "উত্তর বেছে নিলেই সঠিক উত্তর দেখবে"},
	{"On the sign-in page tap Forgot password and we will send a code to your mobile number.", "On the sign-in page tap Forgot password and follow the steps there. Add your email in Profile, under Password, so that we can send you a link."},
	{"সাইন ইন পাতায় “পাসওয়ার্ড ভুলে গেছেন?” চাপো, আমরা তোমার মোবাইল নম্বরে একটি কোড পাঠাব।", "সাইন ইন পাতায় “পাসওয়ার্ড ভুলে গেছেন?” চেপে সেখানকার ধাপগুলো অনুসরণ করো। প্রোফাইলের পাসওয়ার্ড অংশে তোমার ইমেইল যোগ করে রাখো, তাহলে আমরা একটি লিংক পাঠাতে পারব।"},
}

// correctHelpArticles corrects those sentences where staff left them as they were.
func correctHelpArticles(ctx context.Context) error {
	for _, fix := range correctedHelp {
		_, err := db.Exec(ctx, `update help_articles set body_en = replace(body_en, ?, ?), body_bn = replace(body_bn, ?, ?)
			where position(? in body_en) > 0 or position(? in body_bn) > 0`, fix[0], fix[1], fix[0], fix[1], fix[0], fix[0])
		if err != nil {
			return err
		}
	}

	return nil
}
