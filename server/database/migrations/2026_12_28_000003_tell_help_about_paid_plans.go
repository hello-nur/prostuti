package migrations

import (
	"context"

	"go.laravel.com/db"
)

// paidPlansHelp are the sentences of the starter Help article that said there is nothing to buy, each with its new words.
var paidPlansHelp = [][2]string{
	{"Everything is free for students. There are no paid plans and no ads for children.", "Practising, reading and testing yourself are free, and there are no ads for children. Prostuti Plus is an extra plan from Class 6 up that nobody has to buy."},
	{"শিক্ষার্থীদের জন্য সবকিছু ফ্রি। কোনো পেইড প্ল্যান নেই, শিশুদের কোনো বিজ্ঞাপন দেখানো হয় না।", "অনুশীলন, পড়া ও পরীক্ষা দেওয়া ফ্রি, শিশুদের কোনো বিজ্ঞাপন দেখানো হয় না। ৬ষ্ঠ শ্রেণি থেকে প্রস্তুতি প্লাস নামে বাড়তি একটি প্ল্যান আছে, যা কেনা জরুরি নয়।"},
}

// tellHelpAboutPaidPlans corrects those sentences where staff left them as they were.
func tellHelpAboutPaidPlans(ctx context.Context) error {
	for _, fix := range paidPlansHelp {
		_, err := db.Exec(ctx, `update help_articles set body_en = replace(body_en, ?, ?), body_bn = replace(body_bn, ?, ?)
			where position(? in body_en) > 0 or position(? in body_bn) > 0`, fix[0], fix[1], fix[0], fix[1], fix[0], fix[0])
		if err != nil {
			return err
		}
	}

	return nil
}
