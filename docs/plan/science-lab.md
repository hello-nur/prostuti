# The 3D science lab

Science students from SSC to university admission do experiments in 3D, on the website and offline in the app.

## What is in it

| Subject | Experiment | SSC | HSC | Admission |
| --- | --- | --- | --- | --- |
| Chemistry | Mix two of 13 substances (78 pairs) | 10 substances | all | guess first, for a score |
| Physics | Time a simple pendulum | yes | yes | questions |
| Biology | Look inside a plant cell | 9 parts | all 11 | questions |
| Higher math | Volume and surface of solids | yes | | |
| Higher math | Cut a cone | | yes | questions |

Every result comes from a fixed list in the database, never from AI. A pair without a result says so, and an equation that does not balance cannot be saved.

## What the admin controls, at `/admin/lab` (permission `lab.manage`)

- The whole lab: off, open to everyone, or only with Plus. It starts off.
- Practices a day for free and Plus students, for the whole lab and for each subject. 0 is no limit, and the smaller limit stops the student.
- Visitors without an account: on or off, and how many practices a day (3 at first). This works only while the lab is open to everyone. The front page, the public menu and `/try-lab` show the lab then, and after the limit it asks for an account. The website counts visitors in their session, and the app counts on the phone.
- Each subject: on or off, and the groups that see it.
- Each experiment: on or off, its name, and which of SSC, HSC and admission see it.
- Each substance, mixture and cell part: its texts, equation, on or off, and whether a teacher has checked it.

One practice is one finished try: one mix, one timed pendulum or one answered question. Looking around is free.

## How it is built

- `server/resources/js/lab/engine.js` and `engine.css` draw the lab with three.js. `web/lab/` holds the same two files for the app, and a test fails when they differ, so copy them after a change.
- `/api/v1/lab` gives the app the rules and experiments; `/api/v1/lab/tries` counts practices, also those done offline up to 7 days ago.
- A new experiment needs a scene in the engine and a migration that adds its row. Its key is the scene's name, and an app that does not know the scene leaves it out.

## Next

- [ ] A teacher checks every result in `/admin/lab`
- [ ] Compare the HSC chemistry list with the college practical books
- [ ] More experiments for each subject: titration, salt tests, lenses, Ohm's law, onion cells, vectors
