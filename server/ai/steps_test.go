package ai

import "testing"

func TestLabelsStayInsideTheDrawing(t *testing.T) {
	draw := func(inside string) string {
		return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 400">` + inside + `</svg>`
	}
	for name, c := range map[string]struct{ from, to string }{
		"a label that fits is left alone": {
			`<text x="320" y="385" font-size="22" text-anchor="middle">বার্নারের তাপ</text>`,
			`<text x="320" y="385" font-size="22" text-anchor="middle">বার্নারের তাপ</text>`,
		},
		"a label cut off on the right gets smaller": {
			`<text x="500" y="250" font-size="22">লবণের কেলাস (NaCl)</text>`,
			`<text x="500" y="250" font-size="16">লবণের কেলাস (NaCl)</text>`,
		},
		"a label cut off on the left moves in": {
			`<text x="20" y="50" font-size="20" text-anchor="end">ABCDEFGHIJ</text>`,
			`<text x="120" y="50" font-size="16" text-anchor="end">ABCDEFGHIJ</text>`,
		},
		"a label after a moved group still gets smaller": {
			`<g transform="rotate(5)"><g/><g fill="red"></g></g><g fill="red"><text x="500" y="250" font-size="22">লবণের কেলাস (NaCl)</text></g>`,
			`<g transform="rotate(5)"><g/><g fill="red"></g></g><g fill="red"><text x="500" y="250" font-size="16">লবণের কেলাস (NaCl)</text></g>`,
		},
		"a moved group is left alone": {
			`<g transform="translate(-300 0)"><text x="600" y="50" font-size="20">ABCDEFGHIJ</text></g>`,
			`<g transform="translate(-300 0)"><text x="600" y="50" font-size="20">ABCDEFGHIJ</text></g>`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := cleanSVG(draw(c.from))
			if err != nil {
				t.Fatal(err)
			}
			if got != draw(c.to) {
				t.Errorf("got %s", got)
			}
		})
	}
}
