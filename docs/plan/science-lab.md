# The 3D science lab

Science students from SSC to university admission do experiments in 3D, on the website and offline in the app.

## What is in it

| Subject | Experiment | SSC | HSC | Admission |
| --- | --- | --- | --- | --- |
| Chemistry | Mix two of 13 substances (78 pairs) | 10 substances | all | guess first, for a score |
| Physics | Time a simple pendulum | yes | yes | questions |
| Biology | Look inside a plant cell | 9 parts | all 11 | questions |
| Physics | Slide callipers, screw gauge, Ohm's law, lens, spring, g with a stopwatch | yes | with zero error and more graphs | work out the result |
| Chemistry | Heat of dissolving | yes | yes | work out the result |
| Chemistry | Acid–base titration | | yes | work out the result |
| Biology | Measure a cell with a microscope, osmosis in potato | yes | yes | work out the result |
| Higher math | Height of a tree, building or tower | yes | yes | work out the result |
| Higher math | Volume and surface of solids | yes | | |
| Higher math | Cut a cone | | yes | questions |

Every result comes from a fixed list in the database, never from AI. A pair without a result says so, and an equation that does not balance cannot be saved.

## Measuring

In a measuring experiment nothing on the page says what an instrument shows. The student looks closer, reads the scale and types the reading. The lab accepts it within the least count of the instrument, says how to read it when it is wrong, and after three wrong tries says what it shows. After enough readings (3, or what the admin sets) it gives the table, the graph, the result and the error against the accepted value. In admission the student picks the result first, for a score.

The values are new each time and follow textbook formulas. The spread comes from real causes: how finely the scale reads, an uneven rod, heat lost through the cup, a whole drop in titration. In osmosis the change of mass follows a simple curve like typical school results, with its zero at 0.24 to 0.36 mol/dm³ of sugar. Heats of dissolving are the CRC Handbook values.

After a mix, the student changes how much of each substance there was. The masses before and after, the limiting reactant, the gas volume at 25 °C and the temperature follow from the equation. Mixtures whose product dissolves again, or that need a third substance, get no amounts.

The choice follows the practical lists of the HSC 2023 syllabus from the Jashore board and the usual SSC practicals.

## What the admin controls, at `/admin/lab` (permission `lab.manage`)

- The whole lab: off, open to everyone, or only with Plus. It starts off.
- Practices a day for free and Plus students, for the whole lab and for each subject. 0 is no limit, and the smaller limit stops the student.
- Visitors without an account: on or off, and how many practices a day (3 at first). This works only while the lab is open to everyone. The front page, the public menu and `/try-lab` show the lab then, and after the limit it asks for an account. The website counts visitors in their session, and the app counts on the phone.
- Each subject: on or off, and the groups that see it.
- Each experiment: on or off, its name, and which of SSC, HSC and admission see it.
- Each substance, mixture and cell part: its texts, equation, on or off, and whether a teacher has checked it.
- The number of readings that a measuring experiment needs, 3 to 10.
- The theory, steps, precautions and viva questions of each measuring experiment.

One practice is one finished try: one mix, one timed pendulum, one full table of readings or one answered question. Looking around is free.

## How it is built

- `server/resources/js/lab/engine.js` and `engine.css` draw the lab with three.js, and `measure.js` holds the measuring experiments. `web/lab/` holds the same three files for the app, and a test fails when they differ, so copy them after a change.
- `/api/v1/lab` gives the app the rules and experiments; `/api/v1/lab/tries` counts practices, also those done offline up to 7 days ago.
- A new experiment needs a scene in the engine and a migration that adds its row. Its key is the scene's name, and an app that does not know the scene leaves it out.

## Next

- [ ] A teacher checks every result in `/admin/lab`
- [ ] Compare the HSC chemistry list with the college practical books
- [ ] More experiments for each subject: salt tests, meter bridge, logic gates, redox titration, vectors
