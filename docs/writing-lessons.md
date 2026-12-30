# Writing the lessons of a chapter

How to write or fix a chapter that students read in **Books**, at the level of SSC Chemistry chapter 12. It is written for a person with a coding agent, such as one in VS Code, and for the agent itself.

A chapter is two text files and its drawings, all in this repository. No database is needed, and never the live one.

| What | Where |
| --- | --- |
| Bangla text | `server/database/seeders/data/reading/<subject>/<chapter>.bn.md` |
| English text | `server/database/seeders/data/reading/<subject>/<chapter>.en.md` |
| Drawings | `server/public/images/reading/<subject>/<chapter>-<name>.svg` |

`<subject>` is the subject's short name, such as `ssc_phy`, and `<chapter>` is its number on the site.

## Steps

Run these in `server/`. They need Node 22.18 or newer, and `npm ci` once.

1. **Find the chapter.** `npm run lessons ssc_phy` lists the subject's chapters, their numbers, the textbook and its pages, and what is written already.
2. **Read the model.** Read all of `ssc_che/12.bn.md` and `ssc_che/12.en.md`, and open a few of its drawings in `public/images/reading/ssc_che/`. `ssc_che/3` shows more sliders and things to tap.
3. **Get the facts.** Use the chapter's pages of the NCTB textbook. If you cannot open the book, ask the person for the pages. If they want the chapter without the book, say clearly in your answer that nobody compared it with the book.
4. **Plan** 7 to 11 lessons in the textbook's order, and one activity for each. Show the plan to the person before you write everything.
5. **Write the Bangla file**, then the drawings, then the English file with the same lessons and activities.
6. **Check.** `npm run lessons ssc_phy/3` must end with "nothing to fix". Read the lines with `!` too.
7. **Look at it.** The same command writes a preview page and prints its address. Open it in a browser and look at every picture. Section [Look at every drawing](#look-at-every-drawing) says what to look for.
8. **Hand it over** as in [How it reaches students](#how-it-reaches-students).

Do one chapter at a time. To fix a chapter, change only what is wrong, in both versions, and do steps 6 to 8.

## Rules that are never broken

- **Our own words and drawings.** Follow the textbook's order of topics, but never copy its sentences, exercises or pictures. They belong to NCTB. The same goes for other websites and guide books.
- **No invented facts.** Every number, date, name, formula and equation is in the textbook or is certain. When you are not sure, leave it out and tell the person.
- **Do not change** `book_chapters.json`, `catalog.json`, `checkedReadings` or the code of the site for a chapter.
- **Do not commit** passwords, keys, `.env` files or pages of the textbook.

## The text

Before the first `## ` comes the opening: two to four sentences that start from daily life, a box with what the student will be able to do, and one line that says the pictures can be worked. Then each `## Name` is a lesson, which opens on a page of its own.

```markdown
Two to four sentences that start from something the student knows.

> **When you finish this chapter you will be able to**
> - explain …
> - find …

Every lesson has a picture that you can work yourself. Read first, then try it in the picture.

## Name of the first lesson

Say what the thing is, with the **key term** in bold. Then say why or how.

### A small heading

- a list, when things stand side by side
```

- A lesson has one topic, 150 to 350 words and at least one activity, right after the idea it explains. A whole chapter has about 2,000 to 3,500 words in English.
- Write short paragraphs of 2 to 4 short sentences, as a kind teacher speaks. In Bangla the student is **তুমি**, never আপনি or তুই.
- The first time a scientific term comes up in Bangla, add the English in brackets: **ত্বরণ** (Acceleration).
- Use Bangla digits in Bangla words (৫টি, ২৫ °C), and English digits in formulas, equations and units with letters (CO₂, `$v = u + at$`).
- End some lessons with a box: `> **Think about it**` with a question that needs thinking, or `> **Remember**` with one fact (`> **ভেবে দেখো**`, `> **মনে রেখো**`).
- When a drawing simplifies something, say so under it: "The picture only shows the idea."
- In mathematics and physics, show a solved example step by step in a numbered list, with units.
- Lesson names are short, are not numbered, and are not used twice.

| To write | Use |
| --- | --- |
| Lesson, small heading | `## Name`, `### Name` |
| Bold, italic | `**word**`, `*Oryza sativa*` |
| Lists | `- ` or `1. ` at the start of the line |
| Box | `> ` before every line |
| Table | `\| cell \| cell \|`, with `\| --- \| --- \|` under the first row |
| Picture | `![what it shows](/images/reading/ssc_phy/3-push.svg)`, alone on its line |
| Simple formulas | Unicode: H₂SO₄, x², Na⁺, →, ⇌, ×, °C |
| Mathematics | LaTeX between dollar signs: `$F = ma$`, `$\frac{1}{2}mv^2$`. Not in the names of parts |

Nothing else works: no HTML, links, code or videos. Leave an empty line between blocks.

## The activities

An activity opens with three backticks and its kind, and closes with three backticks. Both are at the very start of a line. Each `# Name` starts a part, followed by its text and its picture. The lines before the first part are the question and the first picture. Everything needs text, and names are 1 to 4 words, because they are buttons on a phone.

Choose the kind by what the student should understand:

| Kind | For | Parts |
| --- | --- | --- |
| `steps` | a process with an order: how salt is made, how a motor turns | 3 to 6, each with a picture |
| `try` | a choice and what comes of it: which powder lifts a cake | 2 to 5, no picture without a reason |
| `slider` | one quantity changes another: temperature, time, angle, force | 2 to 5 stretches |
| `tap` | the parts of one thing: a bottle, a cell, an instrument | 3 to 6 places |

Use at least three of the four kinds in a chapter, and more than steps alone.

````markdown
```steps
# 1. Dam
An earthen dam is built around the field.
![A field with an earthen dam](/images/reading/ssc_che/salt-1.svg)
# 2. Tide
Salty water flows in at high tide.
![Tide water entering the field](/images/reading/ssc_che/salt-2.svg)
```

```try
What will you mix into the cake batter?
![Cake batter](/images/reading/ssc_che/cake-0.svg)
# Nothing
No gas formed, so the cake stayed flat.
![A flat cake](/images/reading/ssc_che/cake-1.svg)
# Baking powder
Heat makes CO₂, and the bubbles lift the batter.
![A risen cake](/images/reading/ssc_che/cake-2.svg)
```

```slider
How far has the car gone?
range: 0 10 1 s
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 400"><rect width="640" height="400" fill="#f3f8f5"/><rect y="300" width="640" height="100" fill="#b9c8d0"/><rect x="{20..520}" y="250" width="100" height="50" rx="10" fill="#c2412a"/></svg>
# 0 | At rest
The car has not moved yet.
# 1 | Steady motion
It covers the same distance in every second.
```

```tap
What is happening in each part of the bottle?
![A closed bottle](/images/reading/ssc_che/drink-closed.svg)
# 50 12 | Cap
Opening the cap lowers the pressure, so CO₂ rushes out.
![Gas leaving an open bottle](/images/reading/ssc_che/drink-open.svg)
# 50 36 | The space on top
It is packed with CO₂ gas under pressure.
# 50 83 | The drink
It holds dissolved CO₂.
```
````

- **slider:** `range: from to step unit`. `# 4 | Name` is what the student reads from 4 on, and the first part starts at `from`. The drawing is written in the text itself, on one line. In it `{20..520}` becomes a number from 20 at the start of the slider to 520 at its end, and `{20..520@3..6}` moves only while the value goes from 3 to 6. For something that appears at 5, use `opacity="{0..1@4..5}"`. Show the value itself with `<text>{0..10} s</text>`. What the drawing shows must agree with the real formula: a number moves evenly, so cut a curve such as $s = \frac{1}{2}at^2$ into several short stretches or choose another quantity.
- **tap:** `# 50 12 | Name` is a place 50% from the left and 12% from the top. Places need about 15% between them from side to side, or 24% from top to bottom, or fingers miss them.
- The Bangla and the English file have the same activities, in the same order, with the same parts and the same drawings.

## The drawings

Each drawing is an SVG file that you write by hand or with a small script that you do not commit.

- Start with `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 400">`. Every drawing is 640 by 400, and starts with a background over all of it, such as `<rect width="640" height="400" fill="#f3f8f5"/>`.
- Draw the real thing, simply: clear shapes, rounded corners, lines 4 to 7 wide. One idea in one picture, large and in the middle. Look at `salt-1.svg`, `cake-2.svg` and `soap-3.svg`.
- Use these colours, so that all books look alike: green `#0b5d45`, red `#c2412a`, blue `#2f6fb5`, gold `#e0a32e`, grey `#5b6f7a`, ink `#1c2521`, water `#5fb3d9`, sky `#e8f4fb`, earth `#b98a5a`, leaf `#43a047`. The same thing has the same colour in every picture of the chapter.
- Let it move when the movement explains something, with `<animate>` or `<animateTransform>` and `repeatCount="indefinite"`, 2 to 6 seconds long. The picture must also make sense when it stands still.
- One file serves both versions, so write no Bangla or English words in it. Symbols, formulas, numbers and units are fine: `H₂O`, `F`, `25 °C`. Put the words in the text of the part.
- Text in a drawing is at least 20 high and at least 20 away from the edges, with `font-family="Noto Sans,sans-serif" font-weight="700" text-anchor="middle"`.
- No scripts, no links, no photos and no fonts from elsewhere: a drawing opens as a picture, and those do not load. Keep a file under 30 KB.

### Look at every drawing

The checker reads the text and cannot see. Open the preview page and ask of each picture:

- Can you tell what it is without reading the text?
- Is it right? Count the electrons, bonds and forces, and check the direction of arrows, currents and rays.
- Is anything cut off, on top of something else, or too small on a phone?
- Does each step differ from the one before in a way you can see?
- Do the marks of a `tap` picture sit on the things they name?
- Does the slider look right at its start, its end and at each stretch?

An agent that can take screenshots takes them of the preview page and looks at them. One that cannot must say so, and the person looks.

## How it reaches students

1. Commit the two text files and the drawings on a new branch, and open a pull request. GitHub runs `npm run lessons` over every chapter, and the site's tests.
2. Merge it when the checks are green, then run **Deploy server** from the repository's Actions tab.
3. A **new** chapter is now a draft in **Admin → Reading**, marked as written by the AI. Read it there, tick **Students can read it** and save, once for Bangla and once for English. A chapter needs a person who knows the subject to compare it with the textbook first.
4. A **fix** to a chapter replaces its text on the site at the deploy. If the chapter is published, students see the fix at once, so check it before you merge.

If someone changed the text in **Admin → Reading**, an update never replaces it. The page then says that the two differ, and has a button that puts the project's text in the box. To bring the site's text here instead, press **Download as a file** and put the file in the subject's folder, before you change anything.

## A prompt to start with

> Read docs/writing-lessons.md and follow it. Write SSC Physics (ssc_phy) chapter 3 at the level of ssc_che chapter 12. First show me the list of lessons with the activity of each one, and wait for my yes. Then write the Bangla file, the drawings and the English file, run the check, and give me the address of the preview page. Tell me every fact that you are not sure of.
