# Search and AI assistants

**Goal:** students who ask Google, Bing, ChatGPT, Gemini, Claude or another assistant for free exam preparation in Bangladesh find the site. Everything the site says about itself there is written in the admin panel.

Nobody can promise first place. What we control: robots can read every public page, each page says clearly what it holds, and the content is useful and true. Never add invented numbers, reviews or claims.

## [x] G.1 Every public page readable, and its words in the admin panel

- Title, description and opening words of every public page, in Bangla and English, in Admin → Search and AI (`website.edit`). The starting words are in `server/seo/pages.json`. The `search_pages` seeder puts them in the database, and a deploy never changes words an admin edited.
- The pages React draws send their words in the first HTML too (`server/publicpage`), because the robots of most AI assistants do not run JavaScript.
- One main address for a subject that many groups share (`rel="canonical"`), and a sitemap with each chapter once and the day it last changed.
- A picture, title and description for shared links, and the site's name for search engines (JSON-LD).

## [x] G.2 Robots, results and special pages

- **Rules and robots:** free questions on each chapter page (10 at first), the fewest questions a chapter needs before search engines are sent to it (3 at first), allow or block each AI robot for search and for training separately (all allowed at first), and the verification codes of Google Search Console and Bing Webmaster Tools. The robots are listed in `server/seo/robots.go`.
- **One page:** a title and description for a single page, or hiding it from search.

## [ ] G.3 More pages open without an account

About the site, a guide for each exam (SSC, HSC, each admission unit, BCS, bank, primary teacher, NTRCA) with its marks and syllabus from official sources, the past papers we may publish (task P.3 in [past-papers-and-admission.md](past-papers-and-admission.md)), and the first part of the lessons we wrote.

## [ ] G.4 Tell search engines, and see what comes back

Tell Bing about new and changed pages at once (IndexNow). In the admin panel: how many visitors came from Google, Bing, ChatGPT, Gemini, Claude and others, and when each robot last visited.
