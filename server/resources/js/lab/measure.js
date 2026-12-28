/* The experiments of the 3D lab where students measure: they set the apparatus, read the instrument themselves and write
   the reading in a notebook, which makes the table, the graph and the result. engine.js calls this with its own helpers
   and gets the scenes back. The app runs the same file as web/lab/measure.js, so the rules at the top of engine.js count
   here too.

   No panel ever says what an instrument shows. The student reads it from the 3D picture. */
window.ProstutiLabMeasure = (kit) => {
    const { THREE, N, V, Stage, Mat, mesh, cyl, lathe, ball, picture, paint, tag, bench, shadow, free, lerp } = kit;
    const { hsc, adm, need, family, fixed, title, show, hint, each, on, $, slider, slide } = kit;
    const { tried, mark, mayTry, used, choices, answer, verdict, shuffle } = kit;
    // Every number in a text follows the student's choice of digits.
    const L = (en, bn) => N(kit.L(en, bn));
    const G = 9.8,
        scenes = {};
    const rnd = (a, b) => a + (b - a) * Math.random(),
        step = (x, by) => Math.round(x / by) * by,
        pick = (list) => list[Math.floor(Math.random() * list.length)],
        mean = (list) => list.reduce((a, b) => a + b, 0) / list.length,
        clamp = (x, a, b) => Math.min(b, Math.max(a, x));
    const say = (text) => '<p class="plab-warn" role="alert">' + text + '</p>';
    const button = (id, cls, text, off) =>
        '<button type="button" class="' +
        cls +
        '" id="lab-' +
        id +
        '"' +
        (off ? ' disabled' : '') +
        '>' +
        text +
        '</button>';
    const row = (...buttons) => '<div class="plab-row">' + buttons.join('') + '</div>';
    // A slider without its number, because reading the instrument is the student's work.
    const knob = (id, label, value, min, max, by, off) =>
        slider(id, label, value, min, max, by, '', off).replace('<output ', '<output hidden ');
    const chips = (name, list, now, off) =>
        '<div class="plab-chips">' +
        list
            .map(
                (x) =>
                    '<button type="button" data-' +
                    name +
                    '="' +
                    x[0] +
                    '" aria-pressed="' +
                    (x[0] === now) +
                    '"' +
                    (off ? ' disabled' : '') +
                    '>' +
                    x[1] +
                    '</button>',
            )
            .join('') +
        '</div>';
    const chosen = (name, f) =>
        each('[data-' + name + ']', (b) => {
            b.onclick = () => f(b.getAttribute('data-' + name));
        });
    const part = (head, body) => '<div class="plab-part"><h3>' + head + '</h3>' + body + '</div>';

    // Students type with English or Bangla digits, and some with a comma.
    function number(text) {
        const s = String(text === undefined ? '' : text)
            .replace(/[০-৯]/g, (d) => '০১২৩৪৫৬৭৮৯'.indexOf(d))
            .replace(/[−–]/g, '-')
            .replace(',', '.')
            .trim();
        return /^-?(\d+\.?\d*|\.\d+)$/.test(s) ? Number(s) : NaN;
    }

    /* ---------- Closer looks at an instrument ---------- */
    function looks(self, list) {
        let now = Object.keys(list)[0];
        const go = (k) => {
            now = k;
            const v = list[k][1];
            Stage.look(
                Object.assign(
                    { th: 0, ph: 1.45, tz: 0, wide: 1, hi: 1.56, lo: 0.3 },
                    typeof v === 'function' ? v() : v,
                ),
            );
        };
        return {
            go,
            now: () => now,
            // Follows an instrument that moves, and keeps the student's own turn and zoom.
            follow: () => {
                const v = list[now][1];
                if (typeof v === 'function') Stage.aim(v());
            },
            html: () =>
                part(
                    L('Look closer', 'কাছ থেকে দেখো'),
                    chips(
                        'look',
                        Object.keys(list).map((k) => [k, list[k][0]]),
                        now,
                    ),
                ),
            wire: () =>
                chosen('look', (k) => {
                    go(k);
                    self.panel(true);
                }),
        };
    }

    /* ---------- The notebook ----------
       spec: fields() [{ key, label, unit, read(), near, how, keep }]; wait() says why it is too early to read;
       setting() gives what the student set, for the row; same(a, b) when two rows measure the same setting;
       heads and cells(row) make the table; result(rows) gives { name, symbol, value, truth, unit, digits, rule, working,
       wrong, graph, note }; again() starts with something new to measure; wrote(row) prepares the next reading. */
    function notebook(self, spec) {
        const count = Math.max(need, spec.least || 0);
        let rows = [],
            typed = {},
            misses = 0,
            note = '',
            good = false,
            out = null,
            quiz = null;
        const field = (key) => spec.fields().filter((f) => f.key === key)[0];
        // Gives the typed number when it is what the instrument shows; otherwise it says what to look at.
        function check(f) {
            const v = number(typed[f.key]);
            good = false;
            if (isNaN(v)) {
                note = L('Write a number for: ', 'এখানে সংখ্যা লেখো: ') + f.label;
                return null;
            }
            const right = f.read();
            if (Math.abs(v - right) <= f.near + 1e-9) return v;
            misses++;
            note =
                L('Look again: ', 'আবার দেখো: ') +
                f.label +
                '. ' +
                f.how +
                (misses > 2
                    ? ' ' +
                      L('It shows about ', 'এখানে প্রায় ') +
                      '<b>' +
                      N(f.say ? f.say(right) : Number(right.toFixed(2))) +
                      '</b>' +
                      L('.', ' দেখাচ্ছে।')
                    : '');
            return null;
        }
        function write() {
            const wait = spec.wait && spec.wait();
            good = false;
            if (wait) {
                note = wait;
                return self.panel(true);
            }
            const r = spec.setting ? spec.setting() : {};
            for (const f of spec.fields()) {
                r[f.key] = check(f);
                if (r[f.key] === null) return self.panel(true);
            }
            if (spec.same && rows.some((x) => spec.same(x, r))) {
                note = spec.change;
                return self.panel(true);
            }
            const kept = {};
            spec.fields().forEach((f) => {
                if (f.keep) kept[f.key] = typed[f.key];
            });
            rows.push(r);
            typed = kept;
            misses = 0;
            good = true;
            note = L('Written down.', 'লেখা হয়েছে।');
            if (spec.wrote) spec.wrote(r);
            finish();
            self.panel(true);
        }
        function finish() {
            if (rows.length < count) return;
            const lack = spec.lacks && spec.lacks(rows);
            if (lack) {
                note = lack;
                good = false;
                return;
            }
            out = spec.result(rows);
            note = '';
            if (adm) {
                const right = out.value,
                    near = Math.abs(right) * 0.08;
                const wrong = out.wrong
                    .concat([right * 1.5, right * 2, right / 2, right / 3])
                    .filter(
                        (v, i, a) => Math.abs(v - right) > near && a.findIndex((w) => Math.abs(w - v) <= near) === i,
                    )
                    .slice(0, 3);
                quiz = { right, list: shuffle([right].concat(wrong)), told: null };
            }
            tried();
        }
        const book = {
            get rows() {
                return rows;
            },
            get done() {
                return !!out;
            },
            // The first reading must be in the notebook before the experiment changes it.
            first(key) {
                const ok = check(field(key)) !== null;
                if (ok) note = '';
                self.panel(true);
                return ok;
            },
            say(text) {
                note = text;
                good = false;
                self.panel(true);
            },
            clear() {
                rows = [];
                typed = {};
                misses = 0;
                note = '';
                out = quiz = null;
            },
            html() {
                let html = '';
                if (!out) {
                    html =
                        spec
                            .fields()
                            .map(
                                (f) =>
                                    '<label class="plab-field" for="lab-in-' +
                                    f.key +
                                    '"><span>' +
                                    f.label +
                                    '</span><span><input type="text" inputmode="' +
                                    (f.signed ? 'text' : 'decimal') +
                                    '" autocomplete="off" maxlength="8" id="lab-in-' +
                                    f.key +
                                    '" value="' +
                                    kit.esc(typed[f.key] === undefined ? '' : typed[f.key]) +
                                    '">' +
                                    f.unit +
                                    '</span></label>',
                            )
                            .join('') +
                        (note ? (good ? '<p class="mute" role="status">' + note + '</p>' : say(note)) : '') +
                        row(button('write', 'go', L('Write it down', 'খাতায় লেখো'), !rows.length && !mayTry())) +
                        (rows.length ? '' : used());
                    html = part(
                        L('Your readings', 'তোমার পাঠ') +
                            ' <span class="mute">' +
                            N(rows.length) +
                            ' / ' +
                            N(count) +
                            '</span>',
                        '<div class="plab-book">' + html + '</div>',
                    );
                }
                if (rows.length) html += table();
                if (out) html += finding();
                return html;
            },
            wire() {
                each('.plab-field input', (x) => {
                    x.oninput = () => {
                        typed[x.id.slice(7)] = x.value;
                    };
                    x.onkeydown = (e) => {
                        if (e.key === 'Enter' && mayTry()) write();
                    };
                });
                on('write', write);
                on('fresh', () => {
                    book.clear();
                    spec.again();
                    self.panel();
                });
                chosen('drop', (i) => {
                    rows.splice(Number(i), 1);
                    note = '';
                    self.panel(true);
                });
                answer((i) => {
                    quiz.told = quiz.list[i] === quiz.right;
                    mark(quiz.told);
                    self.panel(true);
                });
            },
            // For the tests: writes a reading as a student would.
            type(values) {
                Object.assign(typed, values);
                write();
            },
            fields: () => spec.fields(),
            get note() {
                return note;
            },
            get out() {
                return out;
            },
        };
        function table() {
            return (
                '<div class="plab-table"><table><thead><tr>' +
                spec.heads.map((h) => '<th>' + N(h) + '</th>').join('') +
                (out ? '' : '<th></th>') +
                '</tr></thead><tbody>' +
                rows
                    .map(
                        (r, i) =>
                            '<tr>' +
                            spec
                                .cells(r, i, rows)
                                .map((c) => '<td>' + c + '</td>')
                                .join('') +
                            (out
                                ? ''
                                : '<td><button type="button" class="plab-x" data-drop="' +
                                  i +
                                  '" aria-label="' +
                                  L('Remove this row', 'সারিটি বাদ দাও') +
                                  '">×</button></td>') +
                            '</tr>',
                    )
                    .join('') +
                '</tbody></table></div>'
            );
        }
        const value = (v) => fixed(v, out.digits) + ' ' + out.unit;
        function finding() {
            const again = button('fresh', 'go', L('Measure another one', 'আরেকটি মাপো'), !mayTry()) + used();
            if (quiz && quiz.told === null)
                return (
                    (out.graph ? graph(out.graph) : '') +
                    part(
                        L('Work it out from your table', 'তোমার ছক থেকে হিসাব করো'),
                        '<p>' + out.name + ': ' + out.symbol + ' = ?</p><p class="mute">' + N(out.rule) + '</p>',
                    ) +
                    choices(quiz.list.map(value))
                );
            const off = Math.abs((out.value - out.truth) / out.truth) * 100;
            return (
                (quiz ? verdict(quiz.told) : '') +
                (out.graph ? graph(out.graph) : '') +
                '<div class="plab-res"><span>' +
                out.name +
                '</span><b class="big">' +
                out.symbol +
                ' = ' +
                value(out.value) +
                '</b><p>' +
                N(out.rule) +
                '</p>' +
                (out.working ? '<p>' + N(out.working) + '</p>' : '') +
                '<p>' +
                L('Accepted value', 'প্রকৃত মান') +
                ': <b>' +
                value(out.truth) +
                '</b>. ' +
                L('Error', 'ত্রুটি') +
                ': <b>' +
                fixed(off, 1) +
                '%</b></p>' +
                (out.note ? '<p class="mute">' + out.note + '</p>' : '') +
                '</div>' +
                again
            );
        }
        return book;
    }

    // The points a student measured, with the straight line that fits them best. x and y are [label, values].
    function graph(g) {
        const W = 320,
            H = 210,
            left = 46,
            low = 176,
            high = 28,
            nice = (m) => {
                const p = Math.pow(10, Math.floor(Math.log10(m || 1)));
                return [1, 2, 2.5, 5, 10].map((k) => k * p).filter((k) => k >= m)[0];
            };
        const span = (list) => {
            const hi = Math.max(0, ...list),
                lo = Math.min(0, ...list),
                by = nice((hi - lo) / 4) || 1;
            return { lo: Math.floor(lo / by) * by, hi: Math.ceil(hi / by) * by, by };
        };
        const x = span(g.x[1]),
            y = span(g.y[1]),
            X = (v) => left + ((v - x.lo) / (x.hi - x.lo)) * (W - left - 12),
            Y = (v) => low - ((v - y.lo) / (y.hi - y.lo)) * (low - high);
        const digits = (by) =>
            by >= 1 && by % 1 === 0 ? 0 : by >= 0.1 && (by * 10) % 1 < 1e-9 ? 1 : by >= 0.01 ? 2 : 3;
        let s = '';
        for (let v = x.lo; v <= x.hi + x.by / 9; v += x.by)
            s +=
                '<path d="M' +
                X(v) +
                ' ' +
                high +
                'V' +
                low +
                '"/><text x="' +
                X(v) +
                '" y="' +
                (low + 16) +
                '" text-anchor="middle">' +
                fixed(v, digits(x.by)) +
                '</text>';
        for (let v = y.lo; v <= y.hi + y.by / 9; v += y.by)
            s +=
                '<path d="M' +
                left +
                ' ' +
                Y(v) +
                'H' +
                (W - 12) +
                '"/><text x="' +
                (left - 6) +
                '" y="' +
                (Y(v) + 4) +
                '" text-anchor="end">' +
                fixed(v, digits(y.by)) +
                '</text>';
        const a = clamp(g.line[0] ? (y.lo - g.line[1]) / g.line[0] : x.lo, x.lo, x.hi),
            b = clamp(g.line[0] ? (y.hi - g.line[1]) / g.line[0] : x.hi, x.lo, x.hi),
            at = (v) => X(v) + ' ' + Y(clamp(g.line[0] * v + g.line[1], y.lo, y.hi));
        return part(
            L('Your graph', 'তোমার লেখচিত্র'),
            '<svg class="plab-graph" viewBox="0 0 ' +
                W +
                ' ' +
                H +
                '" role="img" aria-label="' +
                g.y[0] +
                ' – ' +
                g.x[0] +
                '">' +
                s +
                '<path class="fit" d="M' +
                at(Math.min(a, b)) +
                'L' +
                at(Math.max(a, b)) +
                '"/>' +
                g.x[1].map((v, i) => '<circle cx="' + X(v) + '" cy="' + Y(g.y[1][i]) + '" r="4.5"/>').join('') +
                '<text x="' +
                (W - 12) +
                '" y="' +
                (H - 3) +
                '" text-anchor="end" class="name">' +
                g.x[0] +
                '</text><text x="4" y="10" class="name">' +
                g.y[0] +
                '</text></svg>',
        );
    }
    // Slope and height of the straight line that fits best.
    function fit(x, y) {
        const mx = mean(x),
            my = mean(y),
            up = x.reduce((n, v, i) => n + (v - mx) * (y[i] - my), 0),
            down = x.reduce((n, v) => n + (v - mx) * (v - mx), 0);
        const m = down ? up / down : 0;
        return [m, my - m * mx];
    }

    /* ---------- Shapes that several experiments share ---------- */
    const steel = () => Mat.solid('#a9b4b8', 0.28, 0.85),
        dark = () => Mat.solid('#20302a', 0.5);
    // A ruler painted on a plane, w by h. draw(q, at) gets the canvas and at(value), the pixel of a value.
    function scale(w, h, pw, ph, bg, draw) {
        const map = picture(pw, ph, (q) => {
            if (bg) {
                q.fillStyle = bg;
                q.fillRect(0, 0, pw, ph);
            }
            q.fillStyle = q.strokeStyle = '#14201a';
            draw(q);
        });
        return new THREE.Mesh(
            new THREE.PlaneGeometry(w, h),
            new THREE.MeshBasicMaterial({ map, transparent: !bg, depthWrite: !!bg, toneMapped: false }),
        );
    }
    const write = (q, px, text, x, y, align) => {
        q.font = '700 ' + px + 'px ' + family;
        q.textAlign = align || 'center';
        q.textBaseline = 'middle';
        q.fillText(text, x, y);
    };
    const wire = (points, color, r) =>
        new THREE.Mesh(
            new THREE.TubeGeometry(
                new THREE.CatmullRomCurve3(points.map((p) => V(p[0], p[1], p[2]))),
                26,
                r || 0.028,
                7,
            ),
            Mat.solid(color, 0.45),
        );
    // The pages of an experiment share these steps: its looks, its own controls, then the notebook.
    function page(self, look, book, head, controls, keep) {
        show(title(head[0], head[1]) + look.html() + controls + book.html(), keep === true);
        look.wire();
        book.wire();
    }
    const READ = L(
        'Read the instrument in the picture. Nothing else tells you the value.',
        'ছবির যন্ত্র দেখে পাঠ নাও। মান অন্য কোথাও লেখা নেই।',
    );

    /* ---------- Physics: Ohm's law ---------- */
    scenes.ohm = (() => {
        const self = { group: new THREE.Group() },
            EMF = 6;
        let R, rheo, closed, volt, amp, slider3d, lever, bulb;
        const look = looks(self, {
            all: [L('Whole circuit', 'পুরো বর্তনী'), { th: 0.1, ph: 1.12, r: 9.4, tx: 0, ty: 0.8, wide: 1.3 }],
            volt: [L('Voltmeter', 'ভোল্টমিটার'), { r: 2.9, tx: -1.35, ty: 1.02, tz: -0.9 }],
            amp: [L('Ammeter', 'অ্যামিটার'), { r: 2.9, tx: 1.35, ty: 1.02, tz: -0.9 }],
        });
        const current = () => (closed ? EMF / (R + rheo + 0.4) : 0);
        const book = notebook(self, {
            fields: () => [
                {
                    key: 'v',
                    label: L('Voltmeter', 'ভোল্টমিটার'),
                    unit: 'V',
                    read: () => current() * R,
                    near: 0.13,
                    how: L(
                        'The numbers are volts, and each small line is 0.1 V.',
                        'সংখ্যাগুলো ভোল্ট, প্রতিটি ছোট দাগ 0.1 V।',
                    ),
                },
                {
                    key: 'i',
                    label: L('Ammeter', 'অ্যামিটার'),
                    unit: 'A',
                    read: current,
                    near: 0.021,
                    how: L('Each small line is 0.02 A.', 'প্রতিটি ছোট দাগ 0.02 A।'),
                },
            ],
            wait: () =>
                closed
                    ? ''
                    : L('No current flows. Close the switch first.', 'বর্তনীতে প্রবাহ নেই। আগে চাবি বন্ধ (সংযোগ) করো।'),
            same: (a, b) => Math.abs(a.v - b.v) < 0.2,
            change: L(
                'You have this reading. Move the rheostat, then read both meters again.',
                'এই পাঠ নেওয়া হয়ে গেছে। রিওস্টেট সরিয়ে আবার দুই মিটারের পাঠ নাও।',
            ),
            heads: ['V (V)', 'I (A)', 'V / I (Ω)'].concat(hsc ? ['P (W)'] : []),
            cells: (r) => [fixed(r.v, 1), fixed(r.i, 2), fixed(r.v / r.i, 1)].concat(hsc ? [fixed(r.v * r.i, 2)] : []),
            result: (rows) => {
                const v = rows.map((r) => r.v),
                    i = rows.map((r) => r.i),
                    k = i.reduce((n, x, j) => n + x * v[j], 0) / i.reduce((n, x) => n + x * x, 0);
                return {
                    name: L('Resistance of the wire', 'তারের রোধ'),
                    symbol: 'R',
                    value: k,
                    truth: R,
                    unit: 'Ω',
                    digits: 1,
                    rule: L('R = V ÷ I, which is the slope of the V–I graph.', 'R = V ÷ I, যা V–I লেখের ঢাল।'),
                    wrong: [1 / k, k * k, mean(v) * mean(i)],
                    graph: { x: ['I (A)', i], y: ['V (V)', v], line: [k, 0] },
                    note: L(
                        'The line is straight and passes through zero, so V is proportional to I. That is Ohm’s law.',
                        'রেখাটি সরল ও মূলবিন্দুগামী, তাই V ∝ I। এটিই ও’মের সূত্র।',
                    ),
                };
            },
            again: fresh,
        });
        function fresh() {
            R = step(rnd(6, 16), 0.1);
            rheo = 25;
            closed = false;
            pose();
        }
        // A dial whose needle turns 100 degrees from zero to max.
        function meter(name, max, small, big, digits) {
            const g = new THREE.Group(),
                turn = (v) => ((50 - (100 * v) / max) * Math.PI) / 180;
            const face = scale(1.9, 1.35, 760, 540, '#fffdf6', (q) => {
                const n = Math.round(max / small);
                for (let i = 0; i <= n; i++) {
                    const a = turn(i * small),
                        long = i % big === 0,
                        r = long ? 352 : i % (big / 2) === 0 ? 366 : 376;
                    q.lineWidth = long ? 5 : 3;
                    q.beginPath();
                    q.moveTo(380 - Math.sin(a) * r, 452 - Math.cos(a) * r);
                    q.lineTo(380 - Math.sin(a) * 396, 452 - Math.cos(a) * 396);
                    q.stroke();
                    if (long)
                        write(q, 34, N((i * small).toFixed(digits)), 380 - Math.sin(a) * 318, 452 - Math.cos(a) * 318);
                }
                write(q, 76, name, 380, 345);
            });
            face.position.z = 0.17;
            g.add(mesh(new THREE.BoxGeometry(2.05, 1.5, 0.3), dark()), face);
            const needle = new THREE.Group();
            needle.position.set(0, -0.455, 0.19);
            needle.add(
                mesh(
                    new THREE.BoxGeometry(0.014, 0.97, 0.006),
                    new THREE.MeshBasicMaterial({ color: '#d21f1f' }),
                    0,
                    0.485,
                    0,
                ),
                mesh(cyl(0.05, 0.05, 0.03, 18).rotateX(Math.PI / 2), dark()),
            );
            g.add(needle);
            g.set = (v) => {
                needle.rotation.z = turn(clamp(v, 0, max * 1.03));
            };
            g.add(
                mesh(cyl(0.06, 0.06, 0.1, 14), Mat.solid('#d0342c'), -0.6, -0.8, 0.1),
                mesh(cyl(0.06, 0.06, 0.1, 14), dark(), 0.6, -0.8, 0.1),
            );
            return g;
        }
        self.enter = () => {
            const g = self.group;
            bench(g);
            volt = meter('V', 6, 0.1, 10, 0);
            volt.position.set(-1.35, 0.95, -0.9);
            amp = meter('A', 1, 0.02, 5, 1);
            amp.position.set(1.35, 0.95, -0.9);
            g.add(volt, amp, shadow(1.3, -1.35, -0.9), shadow(1.3, 1.35, -0.9));
            // Battery, switch, the wire to be measured and the rheostat.
            g.add(mesh(new THREE.BoxGeometry(0.9, 0.55, 0.5), Mat.solid('#1f5fc4', 0.5), -3.1, 0.28, 0.9));
            const sign = paint('6 V', { size: 60, ink: '#fff', bg: '#1f5fc4' });
            g.add(
                mesh(
                    new THREE.PlaneGeometry(0.3 * sign.ratio, 0.3),
                    new THREE.MeshBasicMaterial({ map: sign.map }),
                    -3.1,
                    0.28,
                    1.16,
                ),
            );
            g.add(mesh(new THREE.BoxGeometry(0.7, 0.08, 0.4), dark(), -1.75, 0.04, 1.3));
            lever = new THREE.Group();
            lever.position.set(-2, 0.13, 1.3);
            lever.add(mesh(new THREE.BoxGeometry(0.56, 0.04, 0.08), Mat.solid('#d99a3d', 0.3, 0.8), 0.27, 0, 0));
            g.add(lever);
            const coil = [];
            for (let i = 0; i <= 130; i++)
                coil.push(V(-0.55 + i * 0.0085, 0.26 + 0.14 * Math.sin(i * 0.62), 1.3 + 0.14 * Math.cos(i * 0.62)));
            bulb = new THREE.Mesh(
                new THREE.TubeGeometry(new THREE.CatmullRomCurve3(coil), 260, 0.02, 6),
                Mat.solid('#b8683c', 0.35, 0.7),
            );
            const under = tag(L('Unknown wire R', 'অজানা রোধের তার R'), 0.24);
            under.position.set(0, 0.75, 1.3);
            g.add(bulb, under);
            g.add(mesh(cyl(0.2, 0.2, 1.7, 22).rotateZ(Math.PI / 2), Mat.solid('#8a5a3a', 0.6), 2.4, 0.3, 1.1));
            for (let i = 0; i < 22; i++)
                g.add(
                    mesh(
                        new THREE.TorusGeometry(0.205, 0.014, 6, 20).rotateY(Math.PI / 2),
                        steel(),
                        1.62 + i * 0.075,
                        0.3,
                        1.1,
                    ),
                );
            g.add(mesh(cyl(0.03, 0.03, 1.9, 10).rotateZ(Math.PI / 2), steel(), 2.4, 0.66, 1.1));
            slider3d = mesh(new THREE.BoxGeometry(0.16, 0.34, 0.2), Mat.solid('#ffc542', 0.45), 2.4, 0.6, 1.1);
            const name = tag(L('Rheostat', 'রিওস্টেট'), 0.24);
            name.position.set(2.4, 1.02, 1.1);
            g.add(slider3d, name);
            const red = '#d0342c',
                blue = '#1a2f66';
            g.add(
                wire(
                    [
                        [-2.75, 0.45, 1.15],
                        [-2.4, 0.2, 1.5],
                        [-2.02, 0.12, 1.3],
                    ],
                    red,
                ),
                wire(
                    [
                        [-1.45, 0.12, 1.3],
                        [-1, 0.06, 1.5],
                        [-0.58, 0.24, 1.35],
                    ],
                    red,
                ),
                wire(
                    [
                        [0.56, 0.24, 1.35],
                        [1, 0.05, 1.7],
                        [1.5, 0.3, 1.25],
                    ],
                    red,
                ),
                wire(
                    [
                        [3.3, 0.66, 1.1],
                        [3.6, 0.1, 0.2],
                        [2.6, 0.05, -0.2],
                        [1.95, 0.12, -0.75],
                    ],
                    red,
                ),
                wire(
                    [
                        [0.75, 0.12, -0.75],
                        [0.2, 0.05, 0.1],
                        [-1.8, 0.05, 0.3],
                        [-3.4, 0.45, 0.8],
                    ],
                    red,
                ),
                wire(
                    [
                        [-0.55, 0.26, 1.2],
                        [-1, 0.05, 0.5],
                        [-1.95, 0.12, -0.75],
                    ],
                    blue,
                ),
                wire(
                    [
                        [0.55, 0.26, 1.2],
                        [0.1, 0.05, 0.6],
                        [-0.75, 0.12, -0.75],
                    ],
                    blue,
                ),
            );
            fresh();
            book.clear();
            look.go('all');
            self.panel();
        };
        function pose() {
            const i = current();
            volt.set(i * R);
            amp.set(i);
            slider3d.position.x = 1.7 + (rheo / 40) * 1.4;
            lever.rotation.z = closed ? 0 : 0.6;
            bulb.material.emissive.set('#ff4a10');
            bulb.material.emissiveIntensity = i * i * 0.5;
            Stage.draw();
        }
        self.panel = (keep) => {
            hint(closed ? READ : L('Close the switch to start the current', 'প্রবাহ চালাতে চাবি লাগাও'));
            page(
                self,
                look,
                book,
                [
                    L('Ohm’s law: find the resistance', 'ও’মের সূত্র: রোধ নির্ণয়'),
                    L(
                        'Change the current with the rheostat and read both meters each time.',
                        'রিওস্টেট দিয়ে প্রবাহ বদলাও, প্রতিবার দুই মিটারের পাঠ নাও।',
                    ),
                ],
                row(
                    button(
                        'switch',
                        closed ? 'ghost' : 'sun',
                        closed ? L('Open the switch', 'চাবি খোলো') : L('Close the switch', 'চাবি লাগাও'),
                    ),
                ) + knob('rheo', L('Rheostat: less ↔ more resistance', 'রিওস্টেট: কম ↔ বেশি রোধ'), rheo, 0, 40, 1),
                keep,
            );
            on('switch', () => {
                closed = !closed;
                pose();
                self.panel(true);
            });
            slide('rheo', '', (v) => {
                rheo = v;
                pose();
            });
        };
        self.book = book;
        self.set = (v) => {
            closed = true;
            rheo = [2, 7, 14, 24, 38, 0, 10, 18, 30, 34][v % 10];
            pose();
        };
        self.state = () => ({ R, rheo, closed });
        return self;
    })();

    /* ---------- Physics: slide callipers ---------- */
    scenes.callipers = (() => {
        const self = { group: new THREE.Group() },
            S = 0.08,
            X0 = -2.6,
            BAR = 2.05;
        const THING = {
            rod: [L('Steel rod', 'লোহার দণ্ড'), 12, 24, L('Diameter of the rod', 'দণ্ডের ব্যাস')],
            marble: [L('Marble', 'মার্বেল'), 14, 22, L('Diameter of the marble', 'মার্বেলের ব্যাস')],
            block: [L('Wooden block', 'কাঠের ব্লক'), 25, 42, L('Length of the block', 'ব্লকের দৈর্ঘ্য')],
        };
        let thing = 'rod',
            truth,
            turned,
            zero,
            jaw,
            inside,
            moving,
            vernier,
            object;
        const look = looks(self, {
            all: [L('Whole instrument', 'পুরো যন্ত্র'), { r: 7.4, tx: 0.1, ty: 1.35, wide: 1.3 }],
            scale: [L('Vernier scale', 'ভার্নিয়ার স্কেল'), () => ({ r: 2, tx: X0 + gap() * S + 0.42, ty: BAR - 0.16 })],
        });
        const gap = () => (inside ? Math.max(jaw, turned) : jaw),
            reading = () => gap() + zero;
        const book = notebook(self, {
            fields: () =>
                (hsc
                    ? [
                          {
                              key: 'e',
                              label: L('Zero error', 'যান্ত্রিক (শূন্য) ত্রুটি'),
                              unit: 'mm',
                              read: () => zero,
                              near: 0.101,
                              signed: true,
                              keep: true,
                              how: L(
                                  'Take the object out and close the jaws. If the vernier zero is right of the main zero, the error is +(matching line × 0.1). If it is left, the error is −(10 − matching line) × 0.1.',
                                  'বস্তুটি সরিয়ে চোয়াল দুটি মেলাও। ভার্নিয়ারের শূন্য প্রধান স্কেলের শূন্যের ডানে থাকলে ত্রুটি +(মিলে যাওয়া দাগ × 0.1), বামে থাকলে −(10 − মিলে যাওয়া দাগ) × 0.1।',
                              ),
                          },
                      ]
                    : []
                ).concat([
                    {
                        key: 'm',
                        label: L('Main scale', 'প্রধান স্কেল পাঠ'),
                        unit: 'mm',
                        read: () => Math.floor(reading() + 0.001),
                        near: 0.01,
                        how: L(
                            'Take the last millimetre line before the vernier zero.',
                            'ভার্নিয়ারের শূন্য দাগের ঠিক আগের মিলিমিটার দাগটি নাও।',
                        ),
                    },
                    {
                        key: 'v',
                        label: L('Vernier line that matches', 'ভার্নিয়ারের মিলে যাওয়া দাগ'),
                        unit: '',
                        read: () => Math.round((reading() - Math.floor(reading() + 0.001)) * 10),
                        near: 1,
                        how: L(
                            'Find the vernier line, 0 to 10, that stands straight in line with a line above it.',
                            'ভার্নিয়ারের 0 থেকে 10-এর কোন দাগটি উপরের কোনো দাগের সঙ্গে এক সরলরেখায় আছে, খুঁজে দেখো।',
                        ),
                    },
                ]),
            wait: () =>
                !inside
                    ? L('Put the object between the jaws first.', 'আগে বস্তুটি চোয়ালের মাঝে রাখো।')
                    : gap() > turned + 0.04
                      ? L(
                            'The jaws do not touch the object yet. Close them more.',
                            'চোয়াল এখনো বস্তুকে স্পর্শ করেনি। আরও মেলাও।',
                        )
                      : '',
            heads: [L('Main M (mm)', 'প্রধান M (mm)'), L('Vernier V', 'ভার্নিয়ার V'), 'M + V × 0.1'].concat(
                hsc ? [L('Corrected', 'সংশোধিত')] : [],
            ),
            cells: (r) => [N(r.m), N(r.v), fixed(r.m + r.v * 0.1, 1)].concat(hsc ? [fixed(size(r), 1)] : []),
            result: (rows) => {
                const d = mean(rows.map(size));
                return {
                    name: THING[thing][3],
                    symbol: thing === 'block' ? 'l' : 'd',
                    value: d,
                    truth,
                    unit: 'mm',
                    digits: 2,
                    rule:
                        L(
                            'Reading = M + V × vernier constant, and the vernier constant is 0.1 mm.',
                            'পাঠ = M + V × ভার্নিয়ার ধ্রুবক; ভার্নিয়ার ধ্রুবক 0.1 mm।',
                        ) + (hsc ? ' ' + L('Then take away the zero error.', 'এরপর শূন্য ত্রুটি বাদ দাও।') : ''),
                    working:
                        thing === 'rod'
                            ? L('Area of its cross-section', 'প্রস্থচ্ছেদের ক্ষেত্রফল') +
                              ': πd² ÷ 4 = ' +
                              fixed((Math.PI * d * d) / 4, 0) +
                              ' mm²'
                            : thing === 'marble'
                              ? L('Its volume', 'আয়তন') +
                                ': πd³ ÷ 6 = ' +
                                fixed((Math.PI * d * d * d) / 6000, 2) +
                                ' cm³'
                              : '',
                    wrong: [d + 1, d - 0.9, mean(rows.map((r) => r.m + r.v))],
                    note: L(
                        'Nothing is perfectly round, so you measure at several places and take the mean.',
                        'কোনো বস্তুই নিখুঁত গোল বা সমান নয়, তাই কয়েক জায়গায় মেপে গড় নিতে হয়।',
                    ),
                };
            },
            wrote: () => {
                turned = step(truth + pick([-0.1, 0, 0, 0.1]), 0.1);
                jaw = 52;
                build();
            },
            again: fresh,
        });
        const size = (r) => r.m + r.v * 0.1 - (r.e || 0);
        function fresh() {
            truth = turned = step(rnd(THING[thing][1], THING[thing][2]), 0.1);
            zero = hsc ? pick([-0.3, -0.2, 0.2, 0.3, 0.4]) : 0;
            jaw = 52;
            inside = true;
            build();
        }
        self.enter = () => {
            const g = self.group,
                metal = Mat.solid('#c3cdd0', 0.42, 0.3);
            bench(g);
            g.add(mesh(new THREE.BoxGeometry(6.6, 0.42, 0.12), metal, X0 + 2.9, BAR + 0.21, -0.07));
            const main = scale(5.76, 0.4, 2016, 140, '#eef2f2', (q) => {
                // 72 mm on 2016 pixels, which is 28 a millimetre, from 1 mm left of zero.
                for (let i = 0; i <= 70; i++) {
                    const x = (i + 1) * 28;
                    q.fillRect(x - 1.5, 140 - (i % 10 ? (i % 5 ? 42 : 58) : 74), 3, 80);
                    if (i % 10 === 0) write(q, 40, N(i), x, 40);
                }
            });
            main.position.set(X0 - S + 2.88, BAR + 0.2, 0.001);
            g.add(main);
            g.add(
                mesh(new THREE.BoxGeometry(0.42, 2, 0.16), metal, X0 - 0.21, BAR - 0.62, -0.07),
                mesh(new THREE.BoxGeometry(0.2, 0.34, 0.16), metal, X0 - 0.1, BAR + 0.55, -0.07),
            );
            moving = new THREE.Group();
            moving.position.set(X0, 0, 0);
            moving.add(
                mesh(new THREE.BoxGeometry(0.42, 1.45, 0.16), metal, 0.21, BAR - 1.085, -0.07),
                mesh(new THREE.BoxGeometry(1.24, 0.34, 0.1), metal, 0.5, BAR - 0.19, -0.06),
                mesh(new THREE.BoxGeometry(1.24, 0.1, 0.22), metal, 0.5, BAR + 0.47, -0.07),
                mesh(cyl(0.09, 0.09, 0.16, 18), dark(), 0.7, BAR + 0.6, -0.07),
            );
            vernier = scale(0.96, 0.32, 1008, 336, '#fff4d2', (q) => {
                // 12 mm on 1008 pixels, which is 84 a millimetre. Ten divisions are 9 mm.
                for (let i = 0; i <= 10; i++) {
                    const x = (1 + i * 0.9) * 84;
                    q.fillRect(x - 4, 0, 8, i % 5 ? 120 : 165);
                    write(q, 74, N(i), x, 230);
                }
            });
            moving.add(vernier);
            g.add(moving);
            object = new THREE.Group();
            g.add(object, shadow(2.4, 0, 0));
            fresh();
            book.clear();
            look.go('all');
            self.panel();
        };
        function build() {
            free(object);
            const w = turned * S;
            if (inside) {
                const c = X0 + w / 2;
                if (thing === 'rod')
                    object.add(
                        mesh(
                            cyl(w / 2, w / 2, 0.7, 40).rotateX(Math.PI / 2),
                            Mat.solid('#6f7d84', 0.3, 0.8),
                            c,
                            1.05,
                            -0.05,
                        ),
                    );
                else if (thing === 'marble')
                    object.add(mesh(ball(w / 2, 34), Mat.solid('#2f7fd0', 0.08), c, 1.05, -0.05));
                else object.add(mesh(new THREE.BoxGeometry(w, 0.8, 0.6), Mat.solid('#c08a4e', 0.65), c, 1.05, -0.05));
            }
            pose();
        }
        function pose() {
            moving.position.x = X0 + gap() * S;
            vernier.position.set(zero * S - S + 0.48, BAR - 0.16, 0.002);
            look.follow();
            Stage.draw();
        }
        self.panel = (keep) => {
            hint(READ);
            page(
                self,
                look,
                book,
                [
                    L('Slide callipers', 'স্লাইড ক্যালিপার্স'),
                    L(
                        'Close the jaws on the object, then read the main scale and the vernier.',
                        'চোয়াল মিলিয়ে বস্তুটি ধরো, তারপর প্রধান স্কেল ও ভার্নিয়ারের পাঠ নাও।',
                    ),
                ],
                chips(
                    'thing',
                    Object.keys(THING).map((k) => [k, THING[k][0]]),
                    thing,
                ) +
                    knob('jaw', L('Jaws: closed ↔ open', 'চোয়াল: বন্ধ ↔ খোলা'), jaw, 0, 52, 0.1) +
                    (hsc
                        ? row(
                              button(
                                  'inside',
                                  'ghost',
                                  inside ? L('Take the object out', 'বস্তুটি সরাও') : L('Put the object in', 'বস্তুটি রাখো'),
                              ),
                          )
                        : ''),
                keep,
            );
            chosen('thing', (k) => {
                thing = k;
                book.clear();
                fresh();
                self.panel(true);
            });
            slide('jaw', '', (v) => {
                jaw = v;
                pose();
            });
            on('inside', () => {
                inside = !inside;
                jaw = 52;
                build();
                self.panel(true);
            });
        };
        self.book = book;
        self.set = () => {
            jaw = 0;
            pose();
        };
        self.state = () => ({ truth, zero, thing, reading: reading() });
        return self;
    })();

    /* ---------- Physics: screw gauge ---------- */
    scenes['screw-gauge'] = (() => {
        const self = { group: new THREE.Group() },
            S = 0.2,
            Y = 1.6,
            FACE = -1.9,
            SLEEVE = 0.35;
        const THING = {
            wire: [L('Copper wire', 'তামার তার'), 0.6, 1.9, L('Diameter of the wire', 'তারের ব্যাস'), 'd'],
            glass: [L('Glass slide', 'কাচের স্লাইড'), 1.05, 2.4, L('Thickness of the glass', 'কাচের পুরুত্ব'), 't'],
        };
        let thing = 'wire',
            truth,
            turned,
            zero,
            open,
            inside,
            spindle,
            thimble,
            object;
        const look = looks(self, {
            all: [L('Whole instrument', 'পুরো যন্ত্র'), { th: 0.12, r: 6.6, tx: 0, ty: 1.4, wide: 1.5 }],
            scale: [L('Both scales', 'দুই স্কেল'), () => ({ r: 1.75, tx: SLEEVE + (gap() + zero) * S + 0.08, ty: Y })],
        });
        const gap = () => (inside ? Math.max(open, turned) : open),
            reading = () => gap() + zero,
            line = () => ((Math.round(reading() * 100) % 100) + 100) % 100;
        const size = (r) => r.m + r.c * 0.01 - (r.e || 0);
        const book = notebook(self, {
            fields: () =>
                (hsc
                    ? [
                          {
                              key: 'e',
                              label: L('Zero error', 'যান্ত্রিক (শূন্য) ত্রুটি'),
                              unit: 'mm',
                              read: () => zero,
                              near: 0.0101,
                              signed: true,
                              keep: true,
                              how: L(
                                  'Take the object out and turn until the ends meet. If line 3 is at the reading line, the error is +0.03 mm. If line 97 is there, it is −0.03 mm.',
                                  'বস্তুটি সরিয়ে দুই প্রান্ত মেলাও। রেখায় 3 নম্বর দাগ থাকলে ত্রুটি +0.03 mm, আর 97 নম্বর দাগ থাকলে −0.03 mm।',
                              ),
                          },
                      ]
                    : []
                ).concat([
                    {
                        key: 'm',
                        label: L('Linear scale', 'রৈখিক স্কেল পাঠ'),
                        unit: 'mm',
                        read: () => Math.floor(reading() + 0.0001),
                        near: 0.01,
                        how: L(
                            'Count the millimetre lines that you can see before the edge of the thimble. The first is 0.',
                            'থিম্বলের কিনারার আগে যে মিলিমিটার দাগগুলো দেখা যায়, গোনো। প্রথমটি 0।',
                        ),
                    },
                    {
                        key: 'c',
                        label: L('Circular scale line', 'বৃত্তাকার স্কেলের দাগ'),
                        unit: '',
                        read: line,
                        near: 1,
                        how: L(
                            'Read the thimble line, 0 to 99, that meets the long line.',
                            'লম্বা রেখার সঙ্গে থিম্বলের 0 থেকে 99-এর যে দাগটি মিলেছে, সেটি পড়ো।',
                        ),
                    },
                ]),
            wait: () =>
                !inside
                    ? L('Put the object in the gap first.', 'আগে বস্তুটি ফাঁকে রাখো।')
                    : gap() > turned + 0.004
                      ? L(
                            'The screw does not touch the object yet. Turn it more.',
                            'স্ক্রু এখনো বস্তুকে স্পর্শ করেনি। আরও ঘোরাও।',
                        )
                      : '',
            heads: [L('Linear L (mm)', 'রৈখিক L (mm)'), L('Circular C', 'বৃত্তাকার C'), 'L + C × 0.01'].concat(
                hsc ? [L('Corrected', 'সংশোধিত')] : [],
            ),
            cells: (r) => [N(r.m), N(r.c), fixed(r.m + r.c * 0.01, 2)].concat(hsc ? [fixed(size(r), 2)] : []),
            result: (rows) => {
                const d = mean(rows.map(size));
                return {
                    name: THING[thing][3],
                    symbol: THING[thing][4],
                    value: d,
                    truth,
                    unit: 'mm',
                    digits: 3,
                    rule:
                        L(
                            'Reading = L + C × least count. The pitch is 1 mm and there are 100 lines, so the least count is 0.01 mm.',
                            'পাঠ = L + C × লঘিষ্ঠ গণন। পিচ 1 mm, দাগ 100টি, তাই লঘিষ্ঠ গণন 0.01 mm।',
                        ) + (hsc ? ' ' + L('Then take away the zero error.', 'এরপর শূন্য ত্রুটি বাদ দাও।') : ''),
                    working:
                        thing === 'wire'
                            ? L('Area of its cross-section', 'প্রস্থচ্ছেদের ক্ষেত্রফল') +
                              ': πd² ÷ 4 = ' +
                              fixed((Math.PI * d * d) / 4, 2) +
                              ' mm²'
                            : '',
                    wrong: [d + 0.5, d / 10, mean(rows.map((r) => r.m + r.c * 0.1))],
                    note: L(
                        'Always finish with the ratchet, so that the screw does not press the object flat.',
                        'শেষে সবসময় র‍্যাচেট ঘোরাবে, যেন স্ক্রুর চাপে বস্তু চ্যাপ্টা না হয়।',
                    ),
                };
            },
            wrote: () => {
                turned = step(truth + pick([-0.01, 0, 0, 0.01]), 0.01);
                open = 3;
                build();
            },
            again: fresh,
        });
        function fresh() {
            // Never next to a whole millimetre, where it is not clear which line shows.
            do truth = step(rnd(THING[thing][1], THING[thing][2]), 0.01);
            while (truth % 1 < 0.1 || truth % 1 > 0.9);
            turned = truth;
            zero = hsc ? pick([-0.04, -0.03, 0.03, 0.04, 0.05]) : 0;
            open = 3;
            inside = true;
            build();
        }
        self.enter = () => {
            const g = self.group,
                metal = steel();
            bench(g);
            g.add(shadow(2.2, 0, 0));
            const frame = new THREE.Mesh(
                new THREE.TorusGeometry(1.05, 0.13, 12, 40, Math.PI),
                Mat.solid('#2f5f8a', 0.4, 0.5),
            );
            frame.rotation.z = Math.PI;
            frame.scale.set(1.08, 1.1, 1.3);
            frame.position.set(-0.97, Y, 0);
            g.add(frame);
            const along = (r, a, b, m) => mesh(cyl(r, r, b - a, 36).rotateZ(Math.PI / 2), m, (a + b) / 2, Y, 0);
            g.add(along(0.13, FACE - 0.3, FACE, metal), along(0.3, 0, 2.2, Mat.solid('#dfe5e6', 0.35, 0.5)));
            const sleeve = scale(1.1, 0.3, 1100, 300, '#eef2f2', (q) => {
                // 0.2 a millimetre is 200 pixels; zero is 150 from the left. Half millimetres are not marked.
                q.fillRect(0, 147, 1100, 6);
                for (let i = 0; i <= 4; i++) {
                    q.fillRect(150 + i * 200 - 4, 70, 8, 80);
                    write(q, 58, N(i), 150 + i * 200, 38);
                }
            });
            sleeve.position.set(SLEEVE - 0.15 + 0.55, Y, 0.301);
            g.add(sleeve);
            spindle = new THREE.Group();
            spindle.add(mesh(cyl(0.12, 0.12, 2.2, 30).rotateZ(Math.PI / 2), metal, 1.1, 0, 0));
            spindle.position.set(FACE, Y, 0);
            g.add(spindle);
            const map = picture(2048, 256, (q) => {
                q.fillStyle = '#fffdf6';
                q.fillRect(0, 0, 2048, 256);
                q.fillStyle = '#14201a';
                for (let i = 0; i < 100; i++) {
                    q.fillRect(i * 20.48 - 2, 0, 4, i % 5 ? 40 : i % 10 ? 60 : 78);
                    if (!i) q.fillRect(2046, 0, 2, 78);
                    if (i % 5) continue;
                    // The canvas is wrapped round the thimble, so its writing lies on its side.
                    // Zero lies on the seam, so each end of the canvas gets half of it.
                    for (const x of i ? [i * 20.48] : [0, 2048]) {
                        q.save();
                        q.translate(x, 128);
                        q.rotate(Math.PI / 2);
                        write(q, 46, N(i), 0, 0);
                        q.restore();
                    }
                }
            });
            thimble = new THREE.Group();
            thimble.add(
                new THREE.Mesh(
                    new THREE.CylinderGeometry(0.36, 0.36, 0.42, 72, 1, true)
                        .rotateZ(Math.PI / 2)
                        .translate(0.21, 0, 0),
                    new THREE.MeshBasicMaterial({ map, toneMapped: false }),
                ),
                mesh(cyl(0.37, 0.37, 1.1, 40).rotateZ(Math.PI / 2), Mat.solid('#8d989d', 0.4, 0.7), 0.97, 0, 0),
                mesh(cyl(0.17, 0.17, 0.4, 24).rotateZ(Math.PI / 2), Mat.solid('#ffc542', 0.4), 1.7, 0, 0),
            );
            g.add(thimble);
            object = new THREE.Group();
            g.add(object);
            fresh();
            book.clear();
            look.go('all');
            self.panel();
        };
        function build() {
            free(object);
            const w = turned * S,
                x = FACE + w / 2;
            if (inside)
                object.add(
                    thing === 'wire'
                        ? mesh(cyl(w / 2, w / 2, 1.5, 24), Mat.solid('#c4703a', 0.3, 0.8), x, Y, 0)
                        : mesh(new THREE.BoxGeometry(w, 1.3, 0.7), Mat.glass('#bfe6e0', 0.6), x, Y + 0.3, 0),
                );
            pose();
        }
        function pose() {
            const r = reading();
            spindle.position.x = FACE + gap() * S;
            thimble.position.set(SLEEVE + r * S, Y, 0);
            thimble.rotation.x = 2 * Math.PI * r;
            look.follow();
            Stage.draw();
        }
        self.panel = (keep) => {
            hint(READ);
            page(
                self,
                look,
                book,
                [
                    L('Screw gauge', 'স্ক্রু গজ'),
                    L(
                        'Turn the screw until it touches, then read both scales.',
                        'স্ক্রু ঘুরিয়ে বস্তু স্পর্শ করাও, তারপর দুই স্কেলের পাঠ নাও।',
                    ),
                ],
                chips(
                    'thing',
                    Object.keys(THING).map((k) => [k, THING[k][0]]),
                    thing,
                ) +
                    knob('open', L('Screw: closed ↔ open', 'স্ক্রু: বন্ধ ↔ খোলা'), open, 0, 3, 0.01) +
                    (hsc
                        ? row(
                              button(
                                  'inside',
                                  'ghost',
                                  inside ? L('Take the object out', 'বস্তুটি সরাও') : L('Put the object in', 'বস্তুটি রাখো'),
                              ),
                          )
                        : ''),
                keep,
            );
            chosen('thing', (k) => {
                thing = k;
                book.clear();
                fresh();
                self.panel(true);
            });
            slide('open', '', (v) => {
                open = v;
                pose();
            });
            on('inside', () => {
                inside = !inside;
                open = 3;
                build();
                self.panel(true);
            });
        };
        self.book = book;
        self.set = () => {
            open = 0;
            pose();
        };
        self.state = () => ({ truth, zero, thing, reading: reading(), line: line() });
        return self;
    })();

    /* ---------- Physics: focal length of a convex lens ---------- */
    scenes.lens = (() => {
        const self = { group: new THREE.Group() },
            S = 0.062,
            X0 = -3.7,
            AX = 1.45;
        let f, at, wall, glass, screen, view, image;
        const look = looks(self, {
            all: [L('Whole bench', 'পুরো বেঞ্চ'), { th: -0.25, ph: 1.2, r: 9, tx: -0.3, ty: 0.8, wide: 1.55 }],
            image: [L('The screen', 'পর্দা'), () => ({ th: -1.05, ph: 1.38, r: 2.7, tx: X0 + wall * S, ty: AX })],
            lens: [
                L('Scale at the lens', 'লেন্সের কাছে স্কেল'),
                () => ({ r: 1.9, ph: 1.3, tx: X0 + at * S, ty: 0.3, tz: 0.5 }),
            ],
            wall: [
                L('Scale at the screen', 'পর্দার কাছে স্কেল'),
                () => ({ r: 1.9, ph: 1.3, tx: X0 + wall * S, ty: 0.3, tz: 0.5 }),
            ],
        });
        // Where the image is sharp, and how wide each point is spread on the screen, for a lens 4 cm across.
        const sharp = () => (at > f + 0.01 ? (at * f) / (at - f) : Infinity),
            spread = () => (sharp() === Infinity ? 6 : (4 * Math.abs(wall - at - sharp())) / sharp());
        const book = notebook(self, {
            fields: () => [
                {
                    key: 'u',
                    label: L('Object to lens, u', 'বস্তু থেকে লেন্স, u'),
                    unit: 'cm',
                    read: () => at,
                    near: 0.5,
                    how: L(
                        'The flame stands at 0, so the pointer under the lens gives u.',
                        'মোমবাতি 0 দাগে আছে, তাই লেন্সের নিচের কাঁটাই u-এর পাঠ দেয়।',
                    ),
                },
                {
                    key: 'v',
                    label: L('Lens to screen, v', 'লেন্স থেকে পর্দা, v'),
                    unit: 'cm',
                    read: () => wall - at,
                    near: 1,
                    how: L(
                        'Take the pointer at the screen minus the pointer at the lens.',
                        'পর্দার কাঁটার পাঠ থেকে লেন্সের কাঁটার পাঠ বিয়োগ করো।',
                    ),
                },
            ],
            wait: () =>
                sharp() === Infinity
                    ? L(
                          'The lens is closer than its focal length, so no image can form on a screen. Move it away from the flame.',
                          'লেন্সটি ফোকাস দূরত্বের চেয়ে কাছে, তাই পর্দায় প্রতিবিম্ব হবে না। লেন্স মোমবাতি থেকে দূরে সরাও।',
                      )
                    : spread() > 0.16
                      ? L(
                            'The image is not sharp yet. Look at the screen and move it until the flame is clear.',
                            'প্রতিবিম্ব এখনো স্পষ্ট নয়। পর্দার দিকে তাকিয়ে সেটি সরাও, যতক্ষণ না শিখা স্পষ্ট হয়।',
                        )
                      : '',
            same: (a, b) => Math.abs(a.u - b.u) < 2,
            change: L(
                'You have this reading. Move the lens at least 2 cm and find the sharp image again.',
                'এই পাঠ নেওয়া হয়ে গেছে। লেন্স অন্তত 2 cm সরিয়ে আবার স্পষ্ট প্রতিবিম্ব খোঁজো।',
            ),
            heads: ['u (cm)', 'v (cm)', 'f (cm)'].concat(hsc ? ['1/u', '1/v'] : []),
            cells: (r) =>
                [fixed(r.u, 1), fixed(r.v, 1), fixed(focal(r), 1)].concat(
                    hsc ? [fixed(1 / r.u, 3), fixed(1 / r.v, 3)] : [],
                ),
            result: (rows) => {
                const k = mean(rows.map(focal)),
                    x = rows.map((r) => 1 / r.u),
                    y = rows.map((r) => 1 / r.v);
                return {
                    name: L('Focal length of the lens', 'লেন্সের ফোকাস দূরত্ব'),
                    symbol: 'f',
                    value: k,
                    truth: f,
                    unit: 'cm',
                    digits: 1,
                    rule: '1/f = 1/u + 1/v, f = uv ÷ (u + v)',
                    working: L('Power of the lens', 'লেন্সের ক্ষমতা') + ': P = 100 ÷ f = +' + fixed(100 / k, 1) + ' D',
                    wrong: [
                        mean(rows.map((r) => (r.u + r.v) / 2)),
                        mean(rows.map((r) => Math.abs((r.u * r.v) / (r.u - r.v || 1)))),
                        k * 2,
                    ],
                    graph: hsc ? { x: ['1/u (cm⁻¹)', x], y: ['1/v (cm⁻¹)', y], line: [-1, 1 / k] } : null,
                    note: hsc
                        ? L('The line cuts both axes at 1/f.', 'রেখাটি দুই অক্ষকেই 1/f বিন্দুতে ছেদ করে।')
                        : L('The image is upside down, so it is real.', 'প্রতিবিম্ব উল্টো, তাই এটি বাস্তব।'),
                };
            },
            again: fresh,
        });
        const focal = (r) => (r.u * r.v) / (r.u + r.v);
        function fresh() {
            f = step(rnd(10, 18), 0.5);
            at = 45;
            wall = 100;
            pose();
        }
        function flame(q, x, y, h) {
            q.beginPath();
            q.moveTo(x, y - h);
            q.bezierCurveTo(x + h * 0.55, y - h * 0.35, x + h * 0.38, y, x, y);
            q.bezierCurveTo(x - h * 0.3, y, x - h * 0.42, y - h * 0.3, x, y - h);
            q.fill();
        }
        self.enter = () => {
            const g = self.group;
            bench(g);
            g.add(mesh(new THREE.BoxGeometry(7.8, 0.12, 0.36), steel(), X0 + 3.72, 0.1, 0.1));
            const ruler = scale(7.6, 0.4, 2048, 108, '#ffe9a8', (q) => {
                // 122.58 cm on 2048 pixels, from 1.29 cm left of zero.
                const x = (v) => ((v + 1.29) / 122.58) * 2048;
                for (let i = 0; i <= 120; i++) {
                    q.fillRect(x(i) - 1, 0, 2.4, i % 10 ? (i % 5 ? 26 : 38) : 50);
                    if (i % 10 === 0) write(q, 34, N(i), x(i), 78);
                }
            });
            ruler.position.set(X0 - 1.29 * S + 3.8, 0.24, 0.44);
            ruler.rotation.x = -0.6;
            g.add(ruler);
            // The candle stands on 0.
            g.add(
                mesh(cyl(0.09, 0.09, 1.15, 20), Mat.solid('#fff6e6', 0.6), X0, 0.72, 0.1),
                mesh(cyl(0.2, 0.22, 0.12, 20), dark(), X0, 0.16, 0.1),
            );
            const fire = scale(0.5, 0.5, 128, 128, null, (q) => {
                q.fillStyle = '#ff9d1e';
                flame(q, 64, 120, 110);
                q.fillStyle = '#fff3b0';
                flame(q, 64, 118, 56);
            });
            fire.material.side = THREE.DoubleSide;
            fire.position.set(X0, 1.52, 0.1);
            g.add(fire);
            const pointer = () =>
                mesh(
                    new THREE.ConeGeometry(0.045, 0.16, 4).rotateX(Math.PI),
                    new THREE.MeshBasicMaterial({ color: '#d21f1f' }),
                    0,
                    0.42,
                    0.42,
                );
            glass = new THREE.Group();
            glass.add(
                mesh(ball(0.5, 40).scale(0.16, 1, 1), Mat.glass('#cfeefa', 0.5), 0, AX, 0.1),
                mesh(new THREE.TorusGeometry(0.5, 0.045, 10, 40).rotateY(Math.PI / 2), dark(), 0, AX, 0.1),
                mesh(cyl(0.05, 0.05, 0.82, 12), steel(), 0, 0.52, 0.1),
                pointer(),
            );
            screen = new THREE.Group();
            view = document.createElement('canvas');
            view.width = view.height = 256;
            image = new THREE.CanvasTexture(view);
            image.colorSpace = THREE.SRGBColorSpace;
            const cloth = new THREE.Mesh(
                new THREE.PlaneGeometry(1.5, 1.5),
                new THREE.MeshBasicMaterial({ map: image, side: THREE.DoubleSide, toneMapped: false }),
            );
            cloth.rotation.y = -Math.PI / 2;
            cloth.position.set(0, AX, 0.1);
            screen.add(
                cloth,
                mesh(new THREE.BoxGeometry(0.03, 1.62, 1.62), dark(), 0.025, AX, 0.1),
                mesh(cyl(0.05, 0.05, 0.56, 12), steel(), 0, 0.38, 0.1),
                pointer(),
            );
            g.add(glass, screen);
            fresh();
            book.clear();
            look.go('all');
            self.panel();
        };
        function pose() {
            glass.position.x = X0 + at * S;
            screen.position.x = X0 + wall * S;
            const q = view.getContext('2d'),
                v = sharp(),
                big = v === Infinity ? 40 : clamp((v / at) * 48, 8, 400),
                blur = Math.min(90, spread() * 17),
                n = blur < 1.5 ? 1 : 28;
            q.globalAlpha = 1;
            q.globalCompositeOperation = 'source-over';
            q.fillStyle = '#1b2a24';
            q.fillRect(0, 0, 256, 256);
            // Each point of the flame lands as a disc: many faint copies, added up.
            q.globalCompositeOperation = 'lighter';
            for (let i = 0; i < n; i++) {
                const r = n === 1 ? 0 : blur * Math.sqrt((i + 0.5) / n),
                    a = i * 2.4;
                q.globalAlpha = n === 1 ? 1 : 0.075;
                q.save();
                q.translate(128 + r * Math.cos(a), 128 + r * Math.sin(a));
                q.rotate(Math.PI);
                q.fillStyle = '#ff9d1e';
                flame(q, 0, big / 2, big);
                q.fillStyle = '#5a5648';
                flame(q, 0, big / 2 - 1, big * 0.5);
                q.restore();
            }
            image.needsUpdate = true;
            look.follow();
            Stage.draw();
        }
        self.panel = (keep) => {
            hint(L('Move the screen until the flame is sharp', 'শিখা স্পষ্ট না হওয়া পর্যন্ত পর্দা সরাও'));
            page(
                self,
                look,
                book,
                [
                    L('Focal length of a convex lens', 'উত্তল লেন্সের ফোকাস দূরত্ব'),
                    L(
                        'Place the lens, find the sharp image, then read u and v on the scale.',
                        'লেন্স বসাও, স্পষ্ট প্রতিবিম্ব খোঁজো, তারপর স্কেল থেকে u ও v-এর পাঠ নাও।',
                    ),
                ],
                knob('at', L('Lens: near ↔ far from the flame', 'লেন্স: মোমবাতির কাছে ↔ দূরে'), at, 6, 80, 0.5) +
                    knob('wall', L('Screen: near ↔ far from the flame', 'পর্দা: মোমবাতির কাছে ↔ দূরে'), wall, 20, 120, 0.25),
                keep,
            );
            slide('at', '', (v) => {
                at = v;
                if (wall < at + 3) wall = at + 3;
                $('wall').value = wall;
                pose();
            });
            slide('wall', '', (v) => {
                wall = Math.max(v, at + 3);
                pose();
            });
        };
        self.book = book;
        self.set = (i) => {
            at = f * 2 - 5 + i * 3;
            wall = at + sharp();
            pose();
        };
        self.state = () => ({ f, at, wall, spread: spread() });
        return self;
    })();

    /* ---------- Physics: force constant of a spring ---------- */
    scenes.spring = (() => {
        const self = { group: new THREE.Group() },
            S = 0.06,
            TOP = 3.75;
        let k, natural, mass, y, time, still, coil, hanger, plates;
        const pointer = () => natural + ((mass / 1000) * G * 100) / k,
            look = looks(self, {
                all: [L('Whole stand', 'পুরো স্ট্যান্ড'), { th: 0.15, ph: 1.4, r: 8.4, tx: 0.1, ty: 1.9, wide: 1 }],
                scale: [
                    L('Pointer and scale', 'কাঁটা ও স্কেল'),
                    () => ({ r: 2, tx: 0.32, ty: TOP - pointer() * S, tz: 0 }),
                ],
            });
        const book = notebook(self, {
            fields: () => [
                {
                    key: 'x',
                    label: L('Pointer on the scale', 'স্কেলে কাঁটার পাঠ'),
                    unit: 'cm',
                    read: pointer,
                    near: 0.21,
                    how: L(
                        'The numbers are centimetres, and each small line is 0.2 cm.',
                        'সংখ্যাগুলো সেন্টিমিটার, প্রতিটি ছোট দাগ 0.2 cm।',
                    ),
                },
            ],
            wait: () => (still ? '' : L('Wait until the spring is still.', 'স্প্রিং স্থির হওয়া পর্যন্ত অপেক্ষা করো।')),
            setting: () => ({ m: mass }),
            same: (a, b) => a.m === b.m,
            change: L(
                'You have the reading for this mass. Add or remove a mass.',
                'এই ভরের পাঠ নেওয়া হয়ে গেছে। ভর বাড়াও বা কমাও।',
            ),
            heads: ['m (g)', 'F = mg (N)', L('Pointer (cm)', 'কাঁটা (cm)')],
            cells: (r) => [N(r.m), fixed((r.m / 1000) * G, 2), fixed(r.x, 1)],
            result: (rows) => {
                const F = rows.map((r) => (r.m / 1000) * G),
                    x = rows.map((r) => r.x / 100),
                    base = fit(F, x),
                    slope = 1 / base[0],
                    ext = x.map((v) => (v - base[1]) * 100);
                return {
                    name: L('Force constant of the spring', 'স্প্রিং ধ্রুবক'),
                    symbol: 'k',
                    value: slope,
                    truth: k,
                    unit: 'N/m',
                    digits: 1,
                    rule: L(
                        'F = kx, so k is the slope of the graph of load against extension.',
                        'F = kx, তাই ভার–প্রসারণ লেখের ঢালই k।',
                    ),
                    working:
                        L('Length without a load, from the graph', 'লেখ থেকে ভার ছাড়া পাঠ') +
                        ': ' +
                        fixed(base[1] * 100, 1) +
                        ' cm' +
                        (hsc
                            ? '. ' +
                              L('Energy stored at the largest load', 'সর্বোচ্চ ভারে সঞ্চিত শক্তি') +
                              ': ½kx² = ' +
                              fixed((slope * Math.pow(Math.max(...ext) / 100, 2)) / 2, 3) +
                              ' J'
                            : ''),
                    wrong: [slope / G, slope * G, F[0] / x[0]],
                    graph: { x: [L('Extension x (cm)', 'প্রসারণ x (cm)'), ext], y: ['F (N)', F], line: [slope / 100, 0] },
                    note: L(
                        'Equal loads give equal extensions. That is Hooke’s law, and it holds until the elastic limit.',
                        'সমান ভারে সমান প্রসারণ হয়। এটিই হুকের সূত্র, স্থিতিস্থাপক সীমা পর্যন্ত খাটে।',
                    ),
                };
            },
            again: fresh,
        });
        function fresh() {
            k = step(rnd(16, 32), 0.5);
            natural = step(rnd(10, 14), 0.1);
            mass = 0;
            y = pointer();
            still = true;
            load();
            pose();
        }
        self.enter = () => {
            const g = self.group,
                metal = steel();
            bench(g);
            g.add(
                mesh(new THREE.BoxGeometry(1.7, 0.12, 1), dark(), -0.9, 0.06, 0),
                mesh(cyl(0.05, 0.05, 4, 16), metal, -1.3, 2.05, 0),
                mesh(cyl(0.04, 0.04, 1.7, 14).rotateZ(1.5708), metal, -0.6, TOP + 0.06, 0),
                shadow(1.2, -0.7, 0),
            );
            const ruler = scale(0.62, 3.12, 406, 2048, '#ffd77a', (q) => {
                // 52 cm on 2048 pixels, from 1 cm above zero.
                const px = 2048 / 52;
                for (let i = 0; i <= 250; i++) {
                    const at = (1 + i / 5) * px,
                        big = i % 25 === 0;
                    q.fillRect(0, at - 1.5, big ? 150 : i % 5 ? 60 : 100, 3);
                    if (i % 25 === 0) write(q, 88, N(i / 5), 250, clamp(at, 44, 2004));
                }
            });
            ruler.position.set(0.62, TOP + S - 1.56, -0.02);
            g.add(
                ruler,
                mesh(new THREE.BoxGeometry(0.66, 3.16, 0.05), Mat.solid('#a8742c', 0.6), 0.62, TOP + S - 1.56, -0.06),
                mesh(cyl(0.04, 0.04, 0.6, 10), metal, 0.62, 0.3, -0.06),
            );
            const turns = [];
            for (let i = 0; i <= 360; i++) {
                const u = i / 360,
                    a = u * 16 * 2 * Math.PI;
                turns.push(V(0.15 * Math.cos(a), -u, 0.15 * Math.sin(a)));
            }
            coil = new THREE.Mesh(
                new THREE.TubeGeometry(new THREE.CatmullRomCurve3(turns), 480, 0.02, 6),
                Mat.solid('#cdd6d9', 0.25, 0.9),
            );
            coil.position.set(0, TOP, 0);
            hanger = new THREE.Group();
            hanger.add(
                mesh(
                    new THREE.BoxGeometry(0.36, 0.022, 0.03),
                    new THREE.MeshBasicMaterial({ color: '#d21f1f' }),
                    0.18,
                    0,
                    0.03,
                ),
                mesh(cyl(0.018, 0.018, 0.62, 8), metal, 0, -0.31, 0),
                mesh(cyl(0.2, 0.2, 0.03, 24), metal, 0, -0.62, 0),
            );
            plates = new THREE.Group();
            hanger.add(plates);
            g.add(coil, hanger);
            fresh();
            book.clear();
            look.go('all');
            self.panel();
        };
        function load() {
            free(plates);
            for (let i = 0; i < mass / 50; i++)
                plates.add(
                    mesh(
                        cyl(0.19, 0.19, 0.045, 26),
                        Mat.solid(i % 2 ? '#c99a3a' : '#e0b356', 0.3, 0.7),
                        0,
                        -0.58 + i * 0.05,
                        0,
                    ),
                );
        }
        function pose() {
            // The wire keeps its thickness, because only the length of the spring changes.
            coil.scale.y = y * S;
            hanger.position.set(0, TOP - y * S, 0);
            Stage.draw();
        }
        self.tick = (dt) => {
            if (still) return false;
            time += dt;
            const w = Math.sqrt(k / (mass / 1000 + 0.05));
            y = pointer() + self.from * Math.exp(-2.2 * time) * Math.cos(Math.min(w, 14) * time);
            if (time > 2.4) {
                still = true;
                y = pointer();
            }
            pose();
            return !still;
        };
        function put(by) {
            const before = y;
            mass = clamp(mass + by, 0, 500);
            load();
            self.from = before - pointer();
            time = 0;
            still = false;
            look.follow();
            pose();
            self.panel(true);
        }
        self.panel = (keep) => {
            hint(READ);
            page(
                self,
                look,
                book,
                [
                    L('Force constant of a spring', 'স্প্রিং ধ্রুবক নির্ণয়'),
                    L('Hang masses one by one and read the pointer each time.', 'একে একে ভর ঝোলাও, প্রতিবার কাঁটার পাঠ নাও।'),
                ],
                part(
                    L('Mass on the hanger', 'ঝোলানো ভর') + ': ' + N(mass) + ' g',
                    row(
                        button('less', 'ghost', L('− 50 g', '− 50 g'), mass <= 0),
                        button('more-mass', 'sun', '+ ' + N(50) + ' g', mass >= 500),
                    ),
                ),
                keep,
            );
            on('less', () => put(-50));
            on('more-mass', () => put(50));
        };
        self.book = book;
        self.set = (i) => {
            mass = 100 + i * 50;
            still = true;
            y = pointer();
            load();
            pose();
        };
        self.state = () => ({ k, natural, mass, still });
        return self;
    })();

    /* ---------- Physics: g with a ruler and a stopwatch ---------- */
    scenes.gravity = (() => {
        const self = { group: new THREE.Group() },
            S = 0.027,
            TOP = 3.4;
        let length, swinging, clock, running, watched, arm, cord, bob, face;
        const look = looks(self, {
            all: [L('Whole stand', 'পুরো স্ট্যান্ড'), { th: 0.12, ph: 1.4, r: 8.2, tx: 0.3, ty: 1.75, wide: 1.2 }],
            ruler: [L('Ball and ruler', 'বল ও স্কেল'), () => ({ r: 2.3, tx: 0.35, ty: TOP - length * S })],
        });
        const period = () => 2 * Math.PI * Math.sqrt(length / 100 / G),
            turn = () => 0.085 * Math.cos((2 * Math.PI * clock) / period());
        const book = notebook(self, {
            fields: () => [
                {
                    key: 'l',
                    label: L('Length to the middle of the ball', 'বলের মাঝ পর্যন্ত দৈর্ঘ্য'),
                    unit: 'cm',
                    read: () => length,
                    near: 1,
                    how: L(
                        'Read the ruler at the middle of the ball. Each small line is 1 cm.',
                        'বলের ঠিক মাঝ বরাবর স্কেল পড়ো। প্রতিটি ছোট দাগ 1 cm।',
                    ),
                },
                {
                    key: 'n',
                    label: L('Full swings you counted', 'কয়টি পূর্ণ দোলন গুনেছ'),
                    unit: '',
                    read: () => watched / period(),
                    say: (v) => Math.round(v),
                    near: 0.45,
                    how: L(
                        'One full swing is there and back again. Count from 0 when you start the stopwatch.',
                        'একবার গিয়ে আবার ফিরে এলে একটি পূর্ণ দোলন। ঘড়ি চালুর সময় 0 থেকে গোনা শুরু করো।',
                    ),
                },
            ],
            wait: () =>
                running
                    ? L('Stop the stopwatch first.', 'আগে থামাঘড়ি বন্ধ করো।')
                    : watched < 4.5 * period()
                      ? L(
                            'Time at least 5 full swings, because a longer time makes your reaction time matter less.',
                            'অন্তত 5টি পূর্ণ দোলনের সময় মাপো। বেশি সময় মাপলে ঘড়ি চাপার দেরির প্রভাব কমে।',
                        )
                      : '',
            setting: () => ({ t: watched }),
            same: (a, b) => Math.abs(a.l - b.l) < 4,
            change: L('You have this length. Change it at least 5 cm.', 'এই দৈর্ঘ্যের পাঠ নেওয়া হয়ে গেছে। অন্তত 5 cm বদলাও।'),
            heads: ['L (cm)', 'n', 't (s)', 'T = t/n (s)', 'T² (s²)'],
            cells: (r) => [N(r.l), N(r.n), fixed(r.t, 2), fixed(r.t / r.n, 2), fixed(Math.pow(r.t / r.n, 2), 2)],
            wrote: () => {
                watched = 0;
            },
            result: (rows) => {
                const x = rows.map((r) => r.l / 100),
                    y = rows.map((r) => Math.pow(r.t / r.n, 2)),
                    slope = x.reduce((n, v, i) => n + v * y[i], 0) / x.reduce((n, v) => n + v * v, 0),
                    g = (4 * Math.PI * Math.PI) / slope;
                return {
                    name: L('Acceleration due to gravity', 'অভিকর্ষজ ত্বরণ'),
                    symbol: 'g',
                    value: g,
                    truth: G,
                    unit: 'm/s²',
                    digits: 2,
                    rule: L(
                        'g = 4π²L ÷ T², which is 4π² ÷ the slope of the graph.',
                        'g = 4π²L ÷ T², অর্থাৎ 4π² ÷ লেখের ঢাল।',
                    ),
                    wrong: [g / 4, 4 * Math.PI * Math.PI * slope, g / Math.PI],
                    graph: { x: ['L (m)', x], y: ['T² (s²)', y], line: [slope, 0] },
                    note: L(
                        'The angle is kept under 5°, because the formula holds only for small swings.',
                        'কোণ 5°-এর কম রাখা হয়েছে, কারণ সূত্রটি শুধু ছোট দোলনের জন্য খাটে।',
                    ),
                };
            },
            again: fresh,
        });
        function fresh() {
            length = Math.round(rnd(55, 95));
            swinging = running = false;
            clock = watched = 0;
            pose();
        }
        self.enter = () => {
            const g = self.group,
                metal = steel();
            bench(g);
            g.add(
                mesh(new THREE.BoxGeometry(1.5, 0.12, 0.9), dark(), -1.1, 0.06, 0),
                mesh(cyl(0.05, 0.05, 3.65, 16), metal, -1.1, 1.87, 0),
                mesh(cyl(0.04, 0.04, 1.5, 14).rotateZ(1.5708), metal, -0.5, TOP + 0.05, 0),
                shadow(1.1, -1.1, 0),
            );
            const ruler = scale(0.42, 2.808, 306, 2048, '#ffd77a', (q) => {
                // 104 cm on 2048 pixels, from the point of support.
                for (let i = 0; i <= 103; i++) {
                    const at = (i * 2048) / 104;
                    q.fillRect(0, at - 1.5, i % 10 ? (i % 5 ? 60 : 90) : 125, 3);
                    if (i % 10 === 0 && i) write(q, 66, N(i), 210, at);
                }
            });
            ruler.position.set(0.55, TOP - 1.404, -0.12);
            g.add(ruler);
            arm = new THREE.Group();
            arm.position.set(0, TOP, 0);
            cord = mesh(cyl(0.01, 0.01, 1, 8).translate(0, -0.5, 0), Mat.solid('#fffdf6', 0.8));
            bob = new THREE.Group();
            // A line round the middle of the ball, level with the ruler, makes the reading fair.
            bob.add(
                mesh(ball(0.12, 30), Mat.solid('#e0483a', 0.2, 0.5)),
                mesh(
                    new THREE.BoxGeometry(0.62, 0.008, 0.008),
                    new THREE.MeshBasicMaterial({ color: '#d21f1f' }),
                    0.31,
                    0,
                    0,
                ),
            );
            arm.add(cord, bob);
            g.add(arm);
            face = new THREE.Group();
            face.position.set(2.1, 1.1, 0.3);
            face.add(mesh(cyl(0.72, 0.72, 0.16, 44).rotateX(Math.PI / 2), dark()));
            const dial = scale(1.3, 1.3, 512, 512, null, (q) => {
                q.fillStyle = '#fffdf6';
                q.beginPath();
                q.arc(256, 256, 254, 0, 7);
                q.fill();
                q.fillStyle = '#14201a';
                for (let i = 0; i < 60; i++) {
                    const a = (i / 30) * Math.PI;
                    q.save();
                    q.translate(256 + Math.sin(a) * 235, 256 - Math.cos(a) * 235);
                    q.rotate(a);
                    q.fillRect(-2, -10, 4, i % 5 ? 14 : 30);
                    q.restore();
                    if (i % 10 === 0) write(q, 50, N(i || 60), 256 + Math.sin(a) * 172, 256 - Math.cos(a) * 172);
                }
            });
            dial.position.z = 0.085;
            self.hand = mesh(
                new THREE.BoxGeometry(0.02, 0.55, 0.01).translate(0, 0.24, 0),
                new THREE.MeshBasicMaterial({ color: '#d21f1f' }),
                0,
                0,
                0.1,
            );
            face.add(dial, self.hand, mesh(cyl(0.08, 0.08, 0.16, 14), steel(), 0, 0.8, 0));
            g.add(face, shadow(0.8, 2.1, 0.3));
            fresh();
            book.clear();
            look.go('all');
            self.panel();
        };
        self.leave = () => {
            swinging = running = false;
        };
        function pose() {
            arm.rotation.z = swinging ? turn() : 0;
            cord.scale.y = length * S;
            bob.position.y = -length * S;
            self.hand.rotation.z = (-watched / 30) * Math.PI;
            look.follow();
            Stage.draw();
        }
        self.tick = (dt) => {
            if (!swinging) return false;
            clock += dt;
            if (running) {
                watched += dt;
                if ($('watch')) $('watch').textContent = fixed(watched, 2) + ' s';
            }
            pose();
            return true;
        };
        self.panel = (keep) => {
            hint(
                running
                    ? L('Count the full swings', 'পূর্ণ দোলন গোনো')
                    : swinging
                      ? L('Start the stopwatch when the ball is at one end', 'বল এক প্রান্তে এলে থামাঘড়ি চালু করো')
                      : READ,
            );
            page(
                self,
                look,
                book,
                [
                    L('Measure g yourself', 'নিজে মেপে g নির্ণয়'),
                    L(
                        'Read the length, let the ball swing, count the swings and time them yourself.',
                        'দৈর্ঘ্য পড়ো, বল দোলাও, দোলন গোনো আর নিজেই সময় মাপো।',
                    ),
                ],
                knob('length', L('String: short ↔ long', 'সুতা: ছোট ↔ বড়'), length, 30, 100, 1, running) +
                    row(
                        button(
                            'swing',
                            swinging ? 'ghost' : 'sun',
                            swinging ? L('Hold the ball', 'বল থামাও') : L('Let it swing', 'দোলাও'),
                            running,
                        ),
                        button(
                            'time',
                            running ? 'fire' : 'go',
                            running ? L('Stop', 'থামাও') : L('Start the stopwatch', 'থামাঘড়ি চালু'),
                            !swinging,
                        ),
                    ) +
                    '<div class="plab-nums"><div><b id="lab-watch">' +
                    fixed(watched, 2) +
                    ' s</b><span class="mute">' +
                    L('Stopwatch', 'থামাঘড়ি') +
                    '</span></div></div>',
                keep,
            );
            slide('length', '', (v) => {
                length = v;
                watched = 0;
                clock = 0;
                $('watch').textContent = fixed(0, 2) + ' s';
                pose();
            });
            on('swing', () => {
                swinging = !swinging;
                clock = 0;
                pose();
                self.panel(true);
            });
            on('time', () => {
                running = !running;
                if (running) watched = 0;
                self.panel(true);
            });
        };
        self.book = book;
        self.set = (i) => {
            length = 40 + i * 8;
            running = false;
            watched = 10 * period() + rnd(-0.1, 0.1);
            pose();
        };
        self.state = () => ({ length, watched, swinging, running, period: period() });
        return self;
    })();

    /* ---------- Chemistry: acid–base titration ---------- */
    scenes.titration = (() => {
        const self = { group: new THREE.Group() },
            S = 0.118,
            ZERO = 4.55,
            BASE = 0.1,
            TAKEN = 10;
        const DYE = {
            phenol: [L('Phenolphthalein', 'ফেনলফথ্যালিন'), 9.3, '#f4f8f8', '#e0188f', 8.2, 10.6],
            methyl: [L('Methyl orange', 'মিথাইল অরেঞ্জ'), 3.7, '#e2442f', '#f2b51d', 3.7, 10.6],
        };
        let acid, start, level, flowing, dye, column, meniscus, soup, drop, falling, tapKey;
        const look = looks(self, {
            all: [L('Whole set-up', 'পুরো সেট'), { th: 0.1, ph: 1.42, r: 9.4, tx: 0.2, ty: 2.35, wide: 1 }],
            level: [L('Liquid level', 'তরলের তল'), () => ({ r: 1.5, ph: 1.55, tx: 0.08, ty: ZERO - level * S })],
            flask: [L('Flask', 'কনিক্যাল ফ্লাস্ক'), { ph: 1.3, r: 3.2, tx: 0, ty: 0.75 }],
        });
        const added = () => level - start,
            end = () => (acid * TAKEN) / BASE;
        // Strong acid with strong base; water's own ions matter only at the end point.
        function pH() {
            const x = (acid * TAKEN - BASE * added()) / (TAKEN + 15 + added()),
                h = x / 2 + Math.sqrt((x * x) / 4 + 1e-14);
            return -Math.log10(h);
        }
        const book = notebook(self, {
            fields: () => [
                {
                    key: 'a',
                    label: L('First burette reading', 'ব্যুরেটের প্রথম পাঠ'),
                    unit: 'cm³',
                    read: () => start,
                    near: 0.101,
                    how: L(
                        '0 is at the top. Each small line is 0.1 cm³. Read the bottom of the curve.',
                        '0 উপরে। প্রতিটি ছোট দাগ 0.1 cm³। তরলের বাঁকা তলের নিচের বিন্দু পড়ো।',
                    ),
                },
                {
                    key: 'b',
                    label: L('Last burette reading', 'ব্যুরেটের শেষ পাঠ'),
                    unit: 'cm³',
                    read: () => level,
                    near: 0.101,
                    how: L(
                        'Each small line is 0.1 cm³. Read the bottom of the curve.',
                        'প্রতিটি ছোট দাগ 0.1 cm³। তরলের বাঁকা তলের নিচের বিন্দু পড়ো।',
                    ),
                },
            ],
            wait: () => {
                const p = pH(),
                    d = DYE[dye];
                if (flowing) return L('Close the tap first.', 'আগে স্টপকক বন্ধ করো।');
                if (p < d[4])
                    return L(
                        'The colour has not changed for good yet. Add more, drop by drop.',
                        'রং এখনো স্থায়ীভাবে বদলায়নি। ফোঁটায় ফোঁটায় আরও দাও।',
                    );
                if (added() > end() + 0.2)
                    return L(
                        'You went past the end point, so this one does not count. Take a new flask.',
                        'শেষবিন্দু পেরিয়ে গেছে, তাই এটি ধরা যাবে না। নতুন ফ্লাস্ক নাও।',
                    );
                return '';
            },
            heads: [L('First (cm³)', 'প্রথম (cm³)'), L('Last (cm³)', 'শেষ (cm³)'), L('Used (cm³)', 'ব্যবহৃত (cm³)')],
            cells: (r) => [fixed(r.a, 2), fixed(r.b, 2), fixed(r.b - r.a, 2)],
            wrote: () => flask(),
            result: (rows) => {
                const v = mean(rows.map((r) => r.b - r.a)),
                    c = (BASE * v) / TAKEN;
                return {
                    name: L('Concentration of the hydrochloric acid', 'হাইড্রোক্লোরিক এসিডের ঘনমাত্রা'),
                    symbol: 'C',
                    value: c,
                    truth: acid,
                    unit: 'mol/dm³',
                    digits: 4,
                    rule: 'HCl + NaOH → NaCl + H₂O, C₁V₁ = C₂V₂',
                    working:
                        L('Mean volume of base', 'ক্ষারের গড় আয়তন') +
                        ': ' +
                        fixed(v, 2) +
                        ' cm³. C = ' +
                        fixed(BASE, 1) +
                        ' × ' +
                        fixed(v, 2) +
                        ' ÷ ' +
                        fixed(TAKEN, 1) +
                        '. ' +
                        L('That is ', 'অর্থাৎ প্রতি dm³-এ ') +
                        fixed(c * 36.46, 2) +
                        L(' g of HCl in each dm³.', ' g HCl।'),
                    wrong: [(BASE * TAKEN) / v, c / 2, BASE * v],
                    note: L('Good results agree within 0.1 cm³.', 'ভালো পাঠগুলোর পার্থক্য 0.1 cm³-এর মধ্যে থাকে।'),
                };
            },
            again: () => {
                fresh();
            },
        });
        function fresh() {
            acid = step(rnd(0.07, 0.13), 0.001);
            flask();
        }
        // A new 10 cm³ of the acid. The burette is filled again, but never exactly to zero.
        function flask() {
            start = level = step(rnd(0.2, 3), 0.05);
            flowing = false;
            pose();
        }
        self.enter = () => {
            const g = self.group,
                metal = steel();
            dye = dye || 'phenol';
            bench(g);
            g.add(
                mesh(new THREE.BoxGeometry(2.4, 0.1, 1.2), Mat.solid('#f4f6f5', 0.4), 0.4, 0.05, 0),
                mesh(cyl(0.05, 0.05, 5, 16), metal, 1.25, 2.55, -0.3),
                mesh(cyl(0.035, 0.035, 1.3, 12).rotateZ(1.5708), metal, 0.65, 3.6, -0.3),
                mesh(cyl(0.035, 0.035, 1.3, 12).rotateZ(1.5708), metal, 0.65, 2.3, -0.3),
                mesh(new THREE.BoxGeometry(0.4, 0.16, 0.4), dark(), 0, 3.6, -0.42),
                mesh(new THREE.BoxGeometry(0.4, 0.16, 0.4), dark(), 0, 2.3, -0.42),
                shadow(1.2, 0.4, 0),
            );
            const low = ZERO - 25 * S;
            // A white card behind the burette makes the level easy to see.
            g.add(
                mesh(
                    new THREE.PlaneGeometry(0.56, 26.4 * S),
                    new THREE.MeshBasicMaterial({ color: '#f7faf9' }),
                    0,
                    ZERO + 0.6 * S - 13.2 * S,
                    -0.17,
                ),
            );
            column = mesh(cyl(0.12, 0.12, 1, 24).translate(0, -0.5, 0), Mat.liquid('#bfe0ee', 0.75), 0, ZERO, 0);
            meniscus = mesh(
                new THREE.TorusGeometry(0.118, 0.012, 6, 30).rotateX(Math.PI / 2),
                new THREE.MeshBasicMaterial({ color: '#155a78' }),
            );
            const glass = mesh(
                cyl(0.145, 0.145, 26.6 * S, 28, true),
                Mat.glass('#dcecf0', 0.22),
                0,
                ZERO + 0.8 * S - 13.3 * S + 0.08,
                0,
            );
            const marks = scale(0.29, 26 * S, 192, 2028, null, (q) => {
                // 78 pixels a cm³, from half a cm³ above zero.
                for (let i = 0; i <= 250; i++) {
                    const y = 39 + i * 7.8;
                    q.fillRect(0, y - 1.2, i % 10 ? (i % 5 ? 42 : 62) : 84, 2.4);
                    if (i % 10 === 0) write(q, 46, N(i / 10), 138, y);
                }
            });
            marks.position.set(0, ZERO + 0.5 * S - 13 * S, 0.15);
            g.add(
                column,
                meniscus,
                glass,
                marks,
                mesh(cyl(0.05, 0.03, 0.42, 14), Mat.glass('#dcecf0', 0.5), 0, low - 0.24, 0),
            );
            tapKey = mesh(new THREE.BoxGeometry(0.42, 0.1, 0.1), Mat.solid('#1f5fc4', 0.4), 0, low - 0.14, 0.06);
            drop = mesh(ball(0.035, 12), Mat.liquid('#bfe0ee', 0.9));
            drop.visible = false;
            falling = 0;
            g.add(tapKey, drop);
            g.add(
                mesh(
                    lathe(
                        [
                            [0, 0.11],
                            [0.62, 0.11],
                            [0.64, 0.18],
                            [0.2, 0.98],
                            [0.2, 1.22],
                            [0.24, 1.24],
                        ],
                        40,
                    ),
                    Mat.glass('#dcecf0', 0.26),
                ),
            );
            soup = mesh(
                lathe(
                    [
                        [0, 0.13],
                        [0.6, 0.13],
                        [0.61, 0.18],
                        [0.42, 0.56],
                        [0, 0.56],
                    ],
                    40,
                ),
                Mat.liquid('#f4f8f8', 0.7),
            );
            soup.material.side = THREE.DoubleSide;
            g.add(soup);
            fresh();
            book.clear();
            look.go('all');
            self.panel();
        };
        self.leave = () => {
            flowing = false;
        };
        function pose() {
            column.position.y = meniscus.position.y = ZERO - level * S;
            column.scale.y = (25.6 - level) * S;
            tapKey.rotation.z = flowing ? Math.PI / 2 : 0;
            const d = DYE[dye],
                // One drop too much is pale; more of it makes the colour deep.
                k =
                    (1 / (1 + Math.pow(10, d[1] - pH()))) *
                    (dye === 'phenol' ? clamp(0.35 + (added() - end()) / 0.8, 0.35, 1) : 1);
            soup.material.color.set(d[2]).lerp(new THREE.Color(d[3]), k);
            soup.material.opacity = dye === 'phenol' ? 0.45 + 0.4 * k : 0.75;
            soup.scale.y = 1 + added() * 0.012;
            look.follow();
            Stage.draw();
        }
        self.tick = (dt) => {
            if (flowing) {
                level = Math.min(25, level + dt * 0.7);
                if (level >= 25) {
                    flowing = false;
                    self.panel(true);
                }
                falling = 0.2;
                pose();
            }
            if (falling > 0) {
                falling -= dt;
                drop.visible = falling > 0;
                const top = ZERO - 25 * S - 0.48;
                drop.position.y = lerp(0.56, top, flowing ? (Date.now() % 200) / 200 : Math.max(0, falling / 0.3));
                Stage.draw();
            }
            return flowing || falling > 0;
        };
        self.panel = (keep) => {
            hint(flowing ? L('Watch the colour in the flask', 'ফ্লাস্কের রঙের দিকে খেয়াল রাখো') : READ);
            page(
                self,
                look,
                book,
                [
                    L('Titrate an acid with a base', 'এসিড–ক্ষার টাইট্রেশন'),
                    L(
                        'The flask holds 10.0 cm³ of HCl and a little water. The burette holds 0.1 mol/dm³ NaOH. Stop when the colour just changes.',
                        'ফ্লাস্কে 10.0 cm³ HCl ও সামান্য পানি আছে। ব্যুরেটে 0.1 mol/dm³ NaOH। রং বদলানো মাত্র থামো।',
                    ),
                ],
                (hsc
                    ? chips(
                          'dye',
                          Object.keys(DYE).map((k) => [k, DYE[k][0]]),
                          dye,
                          added() > 0,
                      )
                    : '') +
                    row(
                        button(
                            'tap',
                            flowing ? 'fire' : 'sun',
                            flowing ? L('Close the tap', 'স্টপকক বন্ধ') : L('Open the tap', 'স্টপকক খোলো'),
                        ),
                        button('one', 'ghost', L('One drop', 'এক ফোঁটা'), flowing),
                    ) +
                    (added() > 0 && !flowing
                        ? row(button('flask', 'ghost', L('Take a new flask', 'নতুন ফ্লাস্ক নাও')))
                        : ''),
                keep,
            );
            chosen('dye', (k) => {
                dye = k;
                pose();
                self.panel(true);
            });
            // The first reading is gone once the tap has been open, so it is written before.
            const ready = () => added() > 0 || book.done || book.first('a');
            on('tap', () => {
                if (!flowing && !ready()) return;
                flowing = !flowing && level < 25;
                pose();
                self.panel(true);
            });
            on('one', () => {
                if (!ready()) return;
                level = Math.min(25, level + 0.05);
                falling = 0.3;
                pose();
                self.panel(true);
            });
            on('flask', () => {
                flask();
                self.panel(true);
            });
        };
        self.book = book;
        self.set = () => {
            level = start + Math.ceil(end() / 0.05 + 0.01) * 0.05;
            pose();
        };
        self.state = () => ({ acid, start, level, pH: pH(), dye, flowing });
        return self;
    })();

    /* ---------- Chemistry: heat of dissolving ---------- */
    scenes['heat-of-solution'] = (() => {
        const self = { group: new THREE.Group() },
            S = 0.058,
            LOW = 0.55;
        // Molar mass, and the heat of dissolving in much water in kJ/mol (CRC Handbook of Chemistry and Physics).
        const SALT = {
            naoh: ['NaOH', L('Sodium hydroxide', 'সোডিয়াম হাইড্রোক্সাইড'), 40, -44.5],
            cacl2: ['CaCl₂', L('Calcium chloride', 'ক্যালসিয়াম ক্লোরাইড'), 111, -81.3],
            nh4cl: ['NH₄Cl', L('Ammonium chloride', 'অ্যামোনিয়াম ক্লোরাইড'), 53.5, 14.8],
            nh4no3: ['NH₄NO₃', L('Ammonium nitrate', 'অ্যামোনিয়াম নাইট্রেট'), 80, 25.7],
            kno3: ['KNO₃', L('Potassium nitrate', 'পটাশিয়াম নাইট্রেট'), 101.1, 34.9],
        };
        let salt = 'nh4cl',
            grams = 8,
            water = 100,
            room,
            now,
            goal,
            stage,
            time,
            mercury,
            rod,
            soup,
            heap,
            crystals;
        const look = looks(self, {
            all: [L('Whole set-up', 'পুরো সেট'), { th: 0.1, ph: 1.35, r: 8, tx: 0, ty: 1.85, wide: 1.05 }],
            level: [L('Thermometer', 'থার্মোমিটার'), () => ({ r: 1.7, ph: 1.55, tx: 0.42, ty: LOW + now * S, tz: 0.2 })],
        });
        const heat = (r) => (-(r.w + r.m) * 4.18 * (r.b - r.a)) / (r.m / SALT[salt][2]) / 1000;
        const degree = (key, label, read) => ({
            key,
            label,
            unit: '°C',
            read,
            near: 0.31,
            how: L(
                'Each small line is 0.5 °C. Read the top of the red liquid.',
                'প্রতিটি ছোট দাগ 0.5 °C। লাল তরলের উপরের প্রান্ত পড়ো।',
            ),
        });
        const book = notebook(self, {
            fields: () => [
                degree('a', L('Temperature of the water', 'পানির তাপমাত্রা'), () => room),
                degree('b', L('Temperature after dissolving', 'দ্রবীভূত হওয়ার পর তাপমাত্রা'), () => goal),
            ],
            wait: () =>
                stage === 'done'
                    ? ''
                    : stage === 'stir'
                      ? L('Wait until it has all dissolved.', 'সবটুকু দ্রবীভূত হওয়া পর্যন্ত অপেক্ষা করো।')
                      : L('Add the solid first.', 'আগে কঠিন পদার্থটি মেশাও।'),
            setting: () => ({ m: grams, w: water }),
            heads: [L('Solid (g)', 'কঠিন (g)'), L('Water (g)', 'পানি (g)'), 'T₁ (°C)', 'T₂ (°C)', 'ΔH (kJ/mol)'],
            cells: (r) => [N(r.m), N(r.w), fixed(r.a, 1), fixed(r.b, 1), fixed(heat(r), 1)],
            wrote: () => cup(),
            result: (rows) => {
                const h = mean(rows.map(heat)),
                    s = SALT[salt];
                return {
                    name: L('Heat of dissolving of ', 'দ্রবণ তাপ, ') + s[0],
                    symbol: 'ΔH',
                    value: h,
                    truth: s[3],
                    unit: 'kJ/mol',
                    digits: 1,
                    rule: L(
                        'q = m × 4.18 × ΔT, with m the mass of the whole solution. ΔH = −q ÷ moles.',
                        'q = m × 4.18 × ΔT, এখানে m পুরো দ্রবণের ভর। ΔH = −q ÷ মোল।',
                    ),
                    working:
                        h < 0
                            ? L(
                                  'It gives out heat, so the solution warms up: exothermic.',
                                  'তাপ বের হয়, তাই দ্রবণ গরম হয়: তাপোৎপাদী।',
                              )
                            : L(
                                  'It takes in heat, so the solution cools down: endothermic.',
                                  'তাপ শোষিত হয়, তাই দ্রবণ ঠান্ডা হয়: তাপহারী।',
                              ),
                    wrong: [-h, h * 4.18, h / 4.18],
                    note: L(
                        'The cup lets a little heat through, so your value is usually a little too small.',
                        'কাপ দিয়ে সামান্য তাপ আদান-প্রদান হয়, তাই মান সাধারণত একটু কম আসে।',
                    ),
                };
            },
            again: cup,
        });
        // Clean water at the temperature of the room.
        function cup() {
            room = now = goal = step(rnd(24, 29), 0.5);
            stage = 'water';
            pose();
        }
        self.enter = () => {
            const g = self.group;
            bench(g);
            g.add(shadow(1.4, 0, 0));
            g.add(
                mesh(
                    lathe(
                        [
                            [0, 0.02],
                            [0.72, 0.02],
                            [0.9, 1.5],
                            [0.98, 1.5],
                            [0.98, 1.56],
                            [0.86, 1.56],
                            [0.68, 0.08],
                            [0, 0.08],
                        ],
                        44,
                    ),
                    Mat.glass('#ffffff', 0.4),
                ),
            );
            soup = mesh(cyl(0.82, 0.69, 1, 40).translate(0, 0.5, 0), Mat.liquid('#cfe8f4', 0.5), 0, 0.09, 0);
            heap = mesh(ball(0.42, 24), Mat.solid('#ffffff', 0.8), 0, 0.12, 0);
            heap.scale.y = 0.3;
            g.add(soup, heap);
            crystals = dotsAt(60);
            g.add(crystals);
            const tall = 62 * S;
            const face = scale(0.62, tall, 340, 2046, '#fffdf6', (q) => {
                // 33 pixels a degree, from 61 down to −1.
                for (let i = 0; i <= 120; i++) {
                    const y = 33 + i * 16.5,
                        t = 60 - i / 2;
                    q.fillRect(118, y - 1.5, i % 20 ? (i % 2 ? 44 : 66) : 90, 3);
                    if (i % 20 === 0) write(q, 72, N(t), 268, y);
                }
                write(q, 50, '°C', 268, 85);
            });
            face.position.set(0.52, LOW - S + tall / 2, 0.18);
            g.add(
                face,
                mesh(
                    new THREE.BoxGeometry(0.66, tall + 0.08, 0.04),
                    Mat.solid('#d9a441', 0.5),
                    0.52,
                    LOW - S + tall / 2,
                    0.155,
                ),
            );
            const red = () => new THREE.MeshBasicMaterial({ color: '#d21f1f' });
            mercury = mesh(cyl(0.026, 0.026, 1, 14).translate(0, 0.5, 0), red(), 0.32, LOW - 0.25, 0.2);
            g.add(
                mercury,
                mesh(ball(0.07, 18), red(), 0.32, LOW - 0.27, 0.2),
                mesh(cyl(0.045, 0.045, tall + 0.2, 18), Mat.glass('#ffffff', 0.25), 0.32, LOW - 0.15 + tall / 2, 0.2),
            );
            rod = mesh(cyl(0.03, 0.03, 2.4, 12), Mat.glass('#e8f4f6', 0.7), -0.4, 1.4, 0);
            rod.rotation.z = 0.18;
            g.add(rod);
            cup();
            book.clear();
            look.go('all');
            self.panel();
        };
        function dotsAt(n) {
            const m = kit.dots(n, 0.028, '#ffffff', (o, i) => {
                const a = i * 2.4,
                    r = 0.62 * Math.sqrt((i + 0.5) / n);
                o.position.set(r * Math.cos(a), 0.2 + ((i * 7) % n) / n, r * Math.sin(a));
            });
            m.visible = false;
            return m;
        }
        function pose() {
            mercury.scale.y = now * S + 0.25;
            soup.scale.y = 0.35 + water / 230;
            heap.visible = stage === 'stir';
            crystals.visible = stage === 'stir';
            look.follow();
            Stage.draw();
        }
        self.tick = (dt) => {
            if (stage !== 'stir') return false;
            time += dt;
            const k = Math.min(1, time / 5);
            now = lerp(room, goal, 1 - Math.pow(1 - k, 2.2));
            rod.position.x = -0.4 + 0.25 * Math.sin(time * 7);
            rod.position.z = 0.3 * Math.cos(time * 7);
            heap.scale.setScalar(Math.max(0.001, 1 - k * 1.3));
            heap.scale.y *= 0.3;
            crystals.scale.setScalar(Math.max(0.001, 1 - k));
            crystals.rotation.y = time * 2;
            if (k === 1) {
                now = goal;
                stage = 'done';
                rod.position.set(-0.4, 1.4, 0);
                pose();
                self.panel(true);
                return false;
            }
            pose();
            return true;
        };
        function add() {
            if (!book.done && !book.first('a')) return;
            const s = SALT[salt],
                kept = rnd(0.94, 0.98);
            // Heat of dissolving shared by the whole solution; a few per cent goes through the cup.
            goal = room - (((grams / s[2]) * s[3] * 1000) / ((water + grams) * 4.18)) * kept;
            time = 0;
            stage = 'stir';
            self.panel(true);
            Stage.draw();
        }
        self.panel = (keep) => {
            const off = stage !== 'water';
            hint(stage === 'stir' ? L('Watch the thermometer', 'থার্মোমিটারের দিকে তাকাও') : READ);
            page(
                self,
                look,
                book,
                [
                    L('Heat of dissolving', 'দ্রবণ তাপ নির্ণয়'),
                    L(
                        'Weigh the solid, choose the water, and read the temperature before and after.',
                        'কঠিন পদার্থ মেপে নাও, পানি ঠিক করো, আগে ও পরে তাপমাত্রা পড়ো।',
                    ),
                ],
                chips(
                    'salt',
                    Object.keys(SALT).map((k) => [k, SALT[k][0]]),
                    salt,
                    stage === 'stir',
                ) +
                    '<p class="mute">' +
                    SALT[salt][1] +
                    ', M = ' +
                    N(SALT[salt][2]) +
                    ' g/mol</p>' +
                    slider('grams', L('Solid', 'কঠিন পদার্থ'), grams, 4, 10, 1, ' g', off) +
                    slider('water', L('Water', 'পানি'), water, 100, 200, 10, ' g', off) +
                    row(
                        stage === 'done'
                            ? button('cup', 'ghost', L('Start with clean water', 'পরিষ্কার পানি নাও'))
                            : button(
                                  'add',
                                  'sun',
                                  stage === 'stir' ? L('Stirring…', 'নাড়া হচ্ছে…') : L('Add it and stir', 'মিশিয়ে নাড়ো'),
                                  stage === 'stir',
                              ),
                    ),
                keep,
            );
            chosen('salt', (k) => {
                salt = k;
                book.clear();
                cup();
                self.panel(true);
            });
            slide('grams', ' g', (v) => {
                grams = v;
            });
            slide('water', ' g', (v) => {
                water = v;
                pose();
            });
            on('add', add);
            on('cup', () => {
                cup();
                self.panel(true);
            });
        };
        self.book = book;
        self.set = () => {
            goal = room - ((grams / SALT[salt][2]) * SALT[salt][3] * 1000 * 0.96) / ((water + grams) * 4.18);
            now = goal;
            stage = 'done';
            pose();
        };
        self.state = () => ({ salt, room, goal, now, stage });
        return self;
    })();

    /* ---------- Biology: measure a cell under the microscope ---------- */
    scenes.microscope = (() => {
        const self = { group: new THREE.Group() },
            PX = 512;
        // Micrometres that one division of the eyepiece scale covers, and how quickly the picture gets out of focus.
        const LENS = { 4: [25, 0.05], 10: [10, 0.14], 40: [2.5, 0.5] };
        const SLIDE = {
            onion: [L('Onion skin', 'পেঁয়াজের খোসা'), 200, 330, L('Length of an onion cell', 'পেঁয়াজ কোষের দৈর্ঘ্য')],
            cheek: [
                L('Human cheek cells', 'মানুষের মুখগহ্বরের কোষ'),
                50,
                75,
                L('Width of a cheek cell', 'মুখগহ্বরের কোষের প্রস্থ'),
            ],
        };
        let slide_ = 'onion',
            lens = 4,
            focus,
            best,
            size,
            seed,
            view,
            small,
            image,
            turret,
            knobs,
            tube;
        const look = looks(self, {
            all: [L('Microscope and view', 'অণুবীক্ষণ ও দৃশ্য'), { r: 7.6, ph: 1.42, tx: 0.1, ty: 1.55, wide: 1.3 }],
            eye: [L('Through the eyepiece', 'আইপিসে চোখ রেখে'), { r: 4.6, tx: 1.35, ty: 1.75 }],
        });
        const blur = () => Math.abs(focus - best[lens]) * LENS[lens][1],
            divisions = () => size / LENS[lens][0];
        const book = notebook(self, {
            fields: () => [
                {
                    key: 'd',
                    label: L('Divisions across the marked cell', 'চিহ্নিত কোষটি যত ঘর জুড়ে আছে'),
                    unit: L('div', 'ঘর'),
                    read: divisions,
                    near: 1.2,
                    how: L(
                        'Count from the left wall of the marked cell to its right wall. The numbers on the scale are 0 to 100.',
                        'চিহ্নিত কোষের বাম প্রাচীর থেকে ডান প্রাচীর পর্যন্ত ঘর গোনো। স্কেলের সংখ্যা 0 থেকে 100।',
                    ),
                },
            ],
            wait: () =>
                blur() > 0.9
                    ? L('The picture is not sharp. Turn the focus knob first.', 'ছবি স্পষ্ট নয়। আগে ফোকাস নব ঘোরাও।')
                    : divisions() > 100
                      ? L(
                            'The cell is bigger than the scale. Use a weaker lens.',
                            'কোষটি স্কেলের চেয়ে বড়। কম শক্তির লেন্স নাও।',
                        )
                      : divisions() < 15
                        ? L(
                              'The cell covers too few divisions for a good reading. Use a stronger lens.',
                              'কোষটি খুব কম ঘর জুড়ে আছে, পাঠ ভালো হবে না। বেশি শক্তির লেন্স নাও।',
                          )
                        : '',
            setting: () => ({ lens, size }),
            heads: [L('Lens', 'লেন্স'), L('Divisions', 'ঘর'), L('1 div (µm)', '1 ঘর (µm)'), L('Size (µm)', 'আকার (µm)')],
            cells: (r) => [N(r.lens) + '×', N(r.d), N(LENS[r.lens][0]), fixed(r.d * LENS[r.lens][0], 0)],
            wrote: () => cell(),
            result: (rows) => {
                const m = mean(rows.map((r) => r.d * LENS[r.lens][0]));
                return {
                    name: SLIDE[slide_][3],
                    symbol: 'l',
                    value: m,
                    truth: mean(rows.map((r) => r.size)),
                    unit: 'µm',
                    digits: 0,
                    rule: L(
                        'Size = divisions × the size of one division with that lens. 1 mm = 1000 µm.',
                        'আকার = ঘরের সংখ্যা × ওই লেন্সে এক ঘরের মান। 1 mm = 1000 µm।',
                    ),
                    working: L('In millimetres', 'মিলিমিটারে') + ': ' + fixed(m / 1000, 3) + ' mm',
                    wrong: [m / 10, m * 10, mean(rows.map((r) => r.d))],
                    note:
                        slide_ === 'onion'
                            ? L(
                                  'The cells have a wall, and iodine makes the nucleus brown. There is no green, because an onion bulb has no chloroplasts.',
                                  'কোষগুলোর প্রাচীর আছে, আয়োডিনে নিউক্লিয়াস বাদামি দেখায়। পেঁয়াজে ক্লোরোপ্লাস্ট নেই, তাই সবুজ নেই।',
                              )
                            : L(
                                  'These animal cells have no wall, so their edges are uneven. Methylene blue colours the nucleus.',
                                  'প্রাণিকোষে প্রাচীর নেই, তাই কিনারা অসমান। মিথিলিন ব্লু নিউক্লিয়াসকে রঙিন করে।',
                              ),
                };
            },
            again: fresh,
        });
        function cell() {
            size = rnd(SLIDE[slide_][1], SLIDE[slide_][2]);
            seed = Math.random() * 1000;
            shot();
        }
        function fresh() {
            best = { 4: rnd(25, 75), 10: 0, 40: 0 };
            // A stronger lens needs only a small turn after the weaker one.
            best[10] = clamp(best[4] + rnd(-9, 9), 5, 95);
            best[40] = clamp(best[10] + rnd(-5, 5), 5, 95);
            focus = best[4] > 50 ? 5 : 95;
            lens = 4;
            cell();
            turnTo();
        }
        const noise = (i) => {
            const x = Math.sin(i * 12.9898 + seed) * 43758.5453;
            return x - Math.floor(x);
        };
        // Draws the cells, k pixels a micrometre, on a canvas n wide.
        function cells(q, n, k) {
            q.fillStyle = slide_ === 'onion' ? '#fbf3dc' : '#eef4f8';
            q.fillRect(0, 0, n, n);
            const half = n / 2 / k;
            if (slide_ === 'onion') {
                const tall = 80;
                for (let row = -Math.ceil(half / tall) - 1; row <= half / tall + 1; row++) {
                    let x = row === 0 ? -size / 2 : -size / 2 - 320 * noise(row + 7);
                    const y = row * tall - tall / 2;
                    // The marked cell is the middle one; the rest of the row grows from it both ways.
                    const draw = (a, b, i) => {
                        const own = row === 0 && i === 0;
                        q.fillStyle = own ? '#ffe39a' : noise(i * 3 + row) > 0.5 ? '#f7e9c4' : '#f3e2b6';
                        q.fillRect((a + half) * k, (y + half) * k, (b - a) * k, tall * k);
                        q.strokeStyle = '#8a5a1e';
                        q.lineWidth = Math.max(1.2, 3 * k);
                        q.strokeRect((a + half) * k, (y + half) * k, (b - a) * k, tall * k);
                        q.fillStyle = '#9a4f14';
                        q.beginPath();
                        q.arc(
                            (lerp(a, b, 0.3 + 0.4 * noise(i + row * 5)) + half) * k,
                            (y + tall * (0.35 + 0.3 * noise(i * 2 + row)) + half) * k,
                            9 * k,
                            0,
                            7,
                        );
                        q.fill();
                    };
                    const wide = (i) => (row === 0 && i === 0 ? size : 210 + 110 * noise(i * 5 + row * 3));
                    for (let i = 0, a = x; a < half && i < 60; i++) {
                        const b = a + wide(i);
                        draw(a, b, i);
                        a = b;
                    }
                    for (let i = -1; x > -half && i > -60; i--) {
                        draw(x - wide(i), x, i);
                        x -= wide(i);
                    }
                }
                return;
            }
            const blob = (x, y, w, i, own) => {
                q.beginPath();
                for (let j = 0; j <= 40; j++) {
                    const a = (j / 40) * 2 * Math.PI,
                        // Uneven all round, but the left and right ends stay where the size says.
                        r = (w / 2) * (1 - 0.13 * Math.abs(Math.sin(a)) * (1 + Math.sin(a * 3 + i * 2)));
                    q.lineTo((x + r * Math.cos(a) + half) * k, (y + r * 0.85 * Math.sin(a) + half) * k);
                }
                q.closePath();
                q.fillStyle = own ? '#a9d3f2' : '#c9def0';
                q.fill();
                q.strokeStyle = '#4b7fae';
                q.lineWidth = Math.max(1, 1.2 * k);
                q.stroke();
                q.fillStyle = '#23407f';
                q.beginPath();
                q.arc((x + half) * k, (y + half) * k, w * 0.12 * k, 0, 7);
                q.fill();
            };
            for (let i = 0; i < 46; i++) {
                const a = i * 2.4 + seed,
                    r = 95 * Math.sqrt(i + 1);
                blob(r * Math.cos(a), r * Math.sin(a), 48 + 26 * noise(i), i, false);
            }
            blob(0, 0, size, 0, true);
        }
        function shot() {
            const q = view.getContext('2d'),
                // The scale of 100 divisions takes 440 of the 512 pixels.
                k = 4.4 / LENS[lens][0],
                n = Math.max(10, Math.round(PX / (1 + blur() * 2.2)));
            q.save();
            q.clearRect(0, 0, PX, PX);
            q.beginPath();
            q.arc(256, 256, 254, 0, 7);
            q.clip();
            if (n < 480) {
                // Fewer pixels, stretched, look out of focus and cost little on a weak phone.
                small.width = small.height = n;
                cells(small.getContext('2d'), n, (k * n) / PX);
                q.imageSmoothingEnabled = true;
                q.drawImage(small, 0, 0, PX, PX);
            } else cells(q, PX, k);
            q.restore();
            q.fillStyle = '#10201a';
            for (let i = 0; i <= 100; i++) q.fillRect(36 + i * 4.4 - 0.7, 256, 1.4, i % 10 ? (i % 5 ? 9 : 15) : 22);
            q.fillRect(36, 255, 440, 1.6);
            for (let i = 0; i <= 100; i += 10) write(q, 19, N(i), 36 + i * 4.4, 290);
            image.needsUpdate = true;
            Stage.draw();
        }
        function turnTo() {
            turret.rotation.y = { 4: 0, 10: 2.094, 40: 4.189 }[lens];
            knobs.rotation.x = focus * 0.12;
            tube.position.y = (focus - 50) * 0.0016;
            Stage.draw();
        }
        self.enter = () => {
            const g = self.group,
                body = Mat.solid('#e9ecea', 0.35),
                black = dark();
            bench(g);
            const m = new THREE.Group();
            m.position.set(-1.7, 0, 0);
            m.rotation.y = -0.55;
            m.add(
                mesh(new THREE.BoxGeometry(1.1, 0.16, 1.5), black, 0, 0.08, 0),
                mesh(new THREE.BoxGeometry(0.34, 2.1, 0.3), body, 0, 1.15, -0.6),
                mesh(new THREE.BoxGeometry(0.34, 0.3, 0.95), body, 0, 2.2, -0.25),
                mesh(new THREE.BoxGeometry(1, 0.08, 0.9), black, 0, 1.02, 0.12),
                mesh(new THREE.BoxGeometry(0.78, 0.02, 0.26), Mat.glass('#d8f0f4', 0.7), 0, 1.075, 0.15),
                mesh(new THREE.BoxGeometry(0.2, 0.012, 0.2), Mat.solid('#e8b64a', 0.5), 0, 1.09, 0.15),
                mesh(cyl(0.16, 0.2, 0.18, 24), Mat.solid('#fff3c4', 0.3), 0, 0.26, 0.15),
                shadow(1.2, 0, 0),
            );
            tube = new THREE.Group();
            tube.add(
                mesh(cyl(0.17, 0.17, 0.85, 24), body, 0, 2.55, 0.15),
                mesh(cyl(0.2, 0.2, 0.2, 24), black, 0, 3.05, 0.15),
            );
            turret = new THREE.Group();
            turret.position.set(0, 1.98, -0.02);
            turret.add(mesh(cyl(0.3, 0.3, 0.12, 30), steel()));
            [
                ['#d0342c', 0.26],
                ['#ffc542', 0.36],
                ['#1f5fc4', 0.52],
            ].forEach((x, i) => {
                const a = Math.PI / 2 - i * 2.094,
                    at = [0.17 * Math.cos(a), 0.17 * Math.sin(a)];
                turret.add(
                    mesh(cyl(0.085, 0.06, x[1], 18), steel(), at[0], -0.06 - x[1] / 2, at[1]),
                    mesh(cyl(0.088, 0.088, 0.05, 18), Mat.solid(x[0], 0.4), at[0], -0.12, at[1]),
                );
            });
            tube.add(turret);
            m.add(tube);
            knobs = mesh(cyl(0.2, 0.2, 0.62, 12).rotateZ(Math.PI / 2), black, 0, 0.75, -0.6);
            m.add(knobs);
            g.add(m);
            view = document.createElement('canvas');
            view.width = view.height = PX;
            small = document.createElement('canvas');
            image = new THREE.CanvasTexture(view);
            image.colorSpace = THREE.SRGBColorSpace;
            image.anisotropy = 4;
            const eye = new THREE.Group();
            eye.position.set(1.35, 1.75, 0);
            eye.add(
                mesh(new THREE.TorusGeometry(1.42, 0.09, 12, 60), black),
                new THREE.Mesh(
                    new THREE.CircleGeometry(1.42, 60),
                    new THREE.MeshBasicMaterial({ map: image, toneMapped: false }),
                ),
                mesh(cyl(0.05, 0.05, 0.4, 10), black, 0, -1.6, 0),
            );
            g.add(eye, shadow(1.2, 1.35, 0));
            fresh();
            book.clear();
            look.go('all');
            self.panel();
        };
        self.panel = (keep) => {
            hint(L('The scale lies in the eyepiece, so it is always sharp', 'স্কেলটি আইপিসে, তাই সেটি সবসময় স্পষ্ট'));
            page(
                self,
                look,
                book,
                [
                    L('Measure a cell', 'কোষ মেপে দেখো'),
                    L(
                        'Focus, then count the divisions that the marked cell covers.',
                        'ফোকাস করো, তারপর চিহ্নিত কোষটি কত ঘর জুড়ে আছে গোনো।',
                    ),
                ],
                chips(
                    'slide',
                    Object.keys(SLIDE).map((k) => [k, SLIDE[k][0]]),
                    slide_,
                ) +
                    part(
                        L('Objective lens', 'অবজেকটিভ লেন্স'),
                        chips(
                            'lens',
                            Object.keys(LENS).map((k) => [
                                k,
                                N(k) +
                                    '× <span class="mute">' +
                                    N(1) +
                                    L(' div', ' ঘর') +
                                    ' = ' +
                                    N(LENS[k][0]) +
                                    ' µm</span>',
                            ]),
                            String(lens),
                        ),
                    ) +
                    knob('focus', L('Focus knob', 'ফোকাস নব'), focus, 0, 100, 0.5) +
                    row(button('cell', 'ghost', L('Go to another cell', 'অন্য কোষে যাও'))),
                keep,
            );
            chosen('slide', (k) => {
                slide_ = k;
                book.clear();
                fresh();
                self.panel(true);
            });
            chosen('lens', (k) => {
                lens = Number(k);
                turnTo();
                shot();
                self.panel(true);
            });
            slide('focus', '', (v) => {
                focus = v;
                turnTo();
                shot();
            });
            on('cell', cell);
        };
        self.book = book;
        self.set = () => {
            lens = slide_ === 'onion' ? 10 : 40;
            focus = best[lens];
            turnTo();
            shot();
        };
        self.state = () => ({ slide: slide_, lens, focus, best, size });
        return self;
    })();

    /* ---------- Biology: osmosis in potato ---------- */
    scenes.osmosis = (() => {
        const self = { group: new THREE.Group() };
        let sugar = 0,
            own,
            before,
            after,
            stage,
            time,
            strip,
            soup,
            display,
            panelMap,
            hand;
        const look = looks(self, {
            all: [L('Beaker and balance', 'বিকার ও নিক্তি'), { th: 0.05, ph: 1.25, r: 7.6, tx: 0, ty: 0.95, wide: 1.3 }],
            scale: [L('Balance', 'নিক্তি'), { ph: 1.2, r: 2.6, tx: 1.6, ty: 0.5, tz: 0.6 }],
        });
        // How much a strip gains or loses in a day: none at its own strength, about a fifth in water, as in school results.
        const change = (c) => (c <= own ? 20 * (1 - c / own) : -20 * (1 - own / c));
        const weigh = (key, label, read) => ({
            key,
            label,
            unit: 'g',
            read,
            near: 0.011,
            how: L('Read the display of the balance, with both decimals.', 'নিক্তির পর্দার পাঠ দুই দশমিক পর্যন্ত নাও।'),
        });
        const percent = (r) => ((r.b - r.a) / r.a) * 100;
        const book = notebook(self, {
            least: 4,
            fields: () => [
                weigh('a', L('Mass before', 'আগের ভর'), () => before),
                weigh('b', L('Mass after 24 hours', '24 ঘণ্টা পরের ভর'), () => after),
            ],
            wait: () => (stage === 'done' ? '' : L('Put the strip in the solution first.', 'আগে আলুর ফালি দ্রবণে রাখো।')),
            setting: () => ({ c: sugar }),
            same: (a, b) => a.c === b.c,
            change: L(
                'You have this solution. Change the strength of the sugar.',
                'এই দ্রবণের পাঠ নেওয়া হয়ে গেছে। চিনির ঘনমাত্রা বদলাও।',
            ),
            lacks: (rows) => {
                const gain = rows.some((r) => percent(r) > 0),
                    lose = rows.some((r) => percent(r) < 0);
                return gain && lose
                    ? ''
                    : gain
                      ? L(
                            'Every strip gained mass so far. Add a stronger solution, until one loses mass.',
                            'এ পর্যন্ত সব ফালির ভর বেড়েছে। আরও ঘন দ্রবণ নাও, যতক্ষণ না ভর কমে।',
                        )
                      : L(
                            'Every strip lost mass so far. Add a weaker solution, until one gains mass.',
                            'এ পর্যন্ত সব ফালির ভর কমেছে। আরও পাতলা দ্রবণ নাও, যতক্ষণ না ভর বাড়ে।',
                        );
            },
            heads: [
                L('Sugar (mol/dm³)', 'চিনি (mol/dm³)'),
                L('Before (g)', 'আগে (g)'),
                L('After (g)', 'পরে (g)'),
                L('Change (%)', 'পরিবর্তন (%)'),
            ],
            cells: (r) => [
                fixed(r.c, 1),
                fixed(r.a, 2),
                fixed(r.b, 2),
                (percent(r) > 0 ? '+' : '') + fixed(percent(r), 1),
            ],
            wrote: () => cut(),
            result: (rows) => {
                const s = rows.slice().sort((a, b) => a.c - b.c),
                    x = s.map((r) => r.c),
                    y = s.map(percent);
                // Where the line between the last gain and the first loss crosses zero.
                let i = 1;
                while (i < y.length - 1 && y[i] > 0) i++;
                const c = x[i - 1] + (y[i - 1] / (y[i - 1] - y[i])) * (x[i] - x[i - 1]);
                return {
                    name: L('Strength where the mass does not change', 'যে ঘনমাত্রায় ভর বদলায় না'),
                    symbol: 'C',
                    value: c,
                    truth: own,
                    unit: 'mol/dm³',
                    digits: 2,
                    rule: L(
                        'Find where the graph crosses 0%. There the solution is as strong as the cell sap: isotonic.',
                        'লেখটি যেখানে 0% রেখা ছেদ করে, সেখানে দ্রবণ ও কোষরসের ঘনমাত্রা সমান: আইসোটনিক।',
                    ),
                    wrong: [c + 0.15, Math.max(...x), c * 2.2],
                    graph: {
                        x: [L('Sugar (mol/dm³)', 'চিনি (mol/dm³)'), x],
                        y: [L('Change (%)', 'পরিবর্তন (%)'), y],
                        line: [
                            (y[i] - y[i - 1]) / (x[i] - x[i - 1]),
                            y[i] - ((y[i] - y[i - 1]) / (x[i] - x[i - 1])) * x[i],
                        ],
                    },
                    note: L(
                        'Water moves through the cell membrane from the weaker to the stronger solution. The more rows near 0% you have, the better the answer.',
                        'কোষঝিল্লি দিয়ে পানি পাতলা দ্রবণ থেকে ঘন দ্রবণের দিকে যায়। 0%-এর কাছে যত বেশি পাঠ, উত্তর তত ভালো।',
                    ),
                };
            },
            again: fresh,
        });
        function fresh() {
            own = step(rnd(0.24, 0.36), 0.01);
            sugar = 0;
            cut();
        }
        function cut() {
            before = after = step(rnd(4.6, 5.6), 0.01);
            stage = 'dry';
            pose();
        }
        self.enter = () => {
            const g = self.group;
            bench(g);
            g.add(
                mesh(
                    lathe(
                        [
                            [0, 0.02],
                            [0.72, 0.02],
                            [0.74, 0.1],
                            [0.74, 1.6],
                            [0.8, 1.64],
                        ],
                        44,
                    ),
                    Mat.glass('#dcecf0', 0.28),
                    -1.5,
                    0,
                    0,
                ),
                shadow(1.1, -1.5, 0),
                shadow(1.4, 1.6, 0.1),
            );
            soup = mesh(cyl(0.71, 0.71, 1.1, 40), Mat.liquid('#d8eef7', 0.5), -1.5, 0.62, 0);
            strip = mesh(new THREE.BoxGeometry(0.95, 0.24, 0.24), Mat.solid('#f2dc8a', 0.7));
            g.add(soup, strip);
            g.add(
                mesh(new THREE.BoxGeometry(1.8, 0.4, 1.5), Mat.solid('#e9ecea', 0.4), 1.6, 0.2, 0.1),
                mesh(cyl(0.62, 0.62, 0.05, 40), steel(), 1.6, 0.46, -0.1),
            );
            panelMap = document.createElement('canvas');
            panelMap.width = 512;
            panelMap.height = 160;
            display = new THREE.CanvasTexture(panelMap);
            display.colorSpace = THREE.SRGBColorSpace;
            const lcd = new THREE.Mesh(
                new THREE.PlaneGeometry(1.12, 0.35),
                new THREE.MeshBasicMaterial({ map: display, toneMapped: false }),
            );
            lcd.position.set(1.6, 0.2, 0.86);
            g.add(lcd);
            const clock = new THREE.Group();
            clock.position.set(0.05, 1.95, -1);
            clock.add(
                mesh(cyl(0.5, 0.5, 0.08, 40).rotateX(Math.PI / 2), dark()),
                mesh(cyl(0.45, 0.45, 0.1, 40).rotateX(Math.PI / 2), Mat.solid('#fffdf6', 0.6)),
            );
            hand = mesh(new THREE.BoxGeometry(0.035, 0.36, 0.02).translate(0, 0.16, 0), dark(), 0, 0, 0.07);
            clock.add(hand);
            g.add(clock);
            fresh();
            book.clear();
            look.go('all');
            self.panel();
        };
        function pose() {
            const wet = stage === 'wet',
                m = wet ? 0 : stage === 'done' ? after : before,
                grow = stage === 'dry' ? 1 : Math.cbrt(1 + change(sugar) / 100);
            strip.position.set(wet ? -1.5 : 1.6, wet ? 0.6 : 0.61, wet ? 0 : -0.1);
            strip.scale.set(grow, grow * (grow < 1 ? 0.92 : 1), grow);
            // A strip that lost water goes soft.
            strip.rotation.z = wet ? 0.25 : 0;
            soup.material.color.set('#d8eef7').lerp(new THREE.Color('#f0d79a'), sugar);
            soup.material.opacity = 0.5 + 0.2 * sugar;
            const q = panelMap.getContext('2d');
            q.fillStyle = '#b9cfae';
            q.fillRect(0, 0, 512, 160);
            q.fillStyle = '#14201a';
            write(q, 104, N(m.toFixed(2)) + ' g', 256, 86);
            display.needsUpdate = true;
            Stage.draw();
        }
        self.tick = (dt) => {
            if (stage !== 'wet') return false;
            time += dt;
            hand.rotation.z = -time * 5;
            Stage.draw();
            if (time < 2.5) return true;
            stage = 'done';
            pose();
            self.panel(true);
            return false;
        };
        self.panel = (keep) => {
            hint(stage === 'wet' ? L('A day passes…', 'এক দিন কাটছে…') : READ);
            page(
                self,
                look,
                book,
                [
                    L('Osmosis in potato', 'আলুতে অভিস্রবণ'),
                    L(
                        'Weigh a strip, leave it a day in sugar solution, and weigh it again. Try several strengths.',
                        'আলুর ফালি মেপে এক দিন চিনির দ্রবণে রাখো, আবার মাপো। কয়েকটি ঘনমাত্রায় করো।',
                    ),
                ],
                slider(
                    'sugar',
                    L('Sugar solution', 'চিনির দ্রবণ'),
                    fixed(sugar, 1),
                    0,
                    1,
                    0.1,
                    ' mol/dm³',
                    stage !== 'dry',
                ).replace('value="' + N(sugar.toFixed(1)) + '"', 'value="' + sugar + '"') +
                    row(
                        stage === 'done'
                            ? button('cut', 'ghost', L('Cut a new strip', 'নতুন ফালি কাটো'))
                            : button('soak', 'sun', L('Leave it in for 24 hours', '24 ঘণ্টা ডুবিয়ে রাখো'), stage === 'wet'),
                    ),
                keep,
            );
            slide('sugar', ' mol/dm³', (v) => {
                sugar = v;
                pose();
            });
            on('soak', () => {
                if (!book.done && !book.first('a')) return;
                after = step(before * (1 + (change(sugar) + rnd(-0.8, 0.8)) / 100), 0.01);
                time = 0;
                stage = 'wet';
                pose();
                self.panel(true);
            });
            on('cut', () => {
                cut();
                self.panel(true);
            });
        };
        self.book = book;
        self.set = (i) => {
            sugar = [0, 0.2, 0.4, 0.6, 0.8, 1, 0.1, 0.3, 0.5, 0.7][i % 10];
            after = step(before * (1 + change(sugar) / 100), 0.01);
            stage = 'done';
            pose();
        };
        self.state = () => ({ own, sugar, before, after, stage });
        return self;
    })();

    /* ---------- Higher math: height from an angle ---------- */
    scenes.height = (() => {
        const self = { group: new THREE.Group() },
            S = 0.13,
            FOOT = 2.6,
            EYE = 1.5;
        const THING = {
            tree: [L('Coconut tree', 'নারকেল গাছ'), 9, 15],
            house: [L('Building', 'দালান'), 12, 20],
            tower: [L('Tower', 'টাওয়ার'), 18, 27],
        };
        let thing = 'tree',
            tall,
            away,
            tilt,
            target,
            person,
            sight,
            meter,
            plumb;
        const look = looks(self, {
            all: [L('Whole field', 'পুরো মাঠ'), { th: 0, ph: 1.4, r: 9.8, tx: 0, ty: 1.75, wide: 1.3 }],
            angle: [L('Clinometer', 'ক্লিনোমিটার'), { r: 3.1, tx: -2.5, ty: 3.05, tz: 0.6 }],
            tape: [L('Tape', 'মাপের ফিতা'), () => ({ ph: 1.1, r: 2.1, tx: FOOT - away * S, ty: 0.1, tz: 0.7 })],
        });
        const truth = () => (Math.atan((tall - EYE) / away) * 180) / Math.PI;
        const high = (r) => r.d * Math.tan((r.a * Math.PI) / 180) + EYE;
        const book = notebook(self, {
            fields: () => [
                {
                    key: 'd',
                    label: L('Distance to the foot', 'পাদদেশ থেকে দূরত্ব'),
                    unit: 'm',
                    read: () => away,
                    near: 0.5,
                    how: L(
                        'Read the tape at the red pointer by your feet. Each small line is 1 m.',
                        'পায়ের কাছে লাল কাঁটা বরাবর ফিতা পড়ো। প্রতিটি ছোট দাগ 1 m।',
                    ),
                },
                {
                    key: 'a',
                    label: L('Angle of elevation', 'উন্নতি কোণ'),
                    unit: '°',
                    read: () => tilt,
                    near: 1,
                    how: L(
                        'Read where the hanging string crosses the clinometer. Each small line is 1°.',
                        'ঝুলন্ত সুতা ক্লিনোমিটারের যে দাগ বরাবর, সেটি পড়ো। প্রতিটি ছোট দাগ 1°।',
                    ),
                },
            ],
            wait: () => {
                const off = tilt - truth();
                return Math.abs(off) <= 0.7
                    ? ''
                    : off < 0
                      ? L('The line of sight is below the top. Tilt up a little.', 'দৃষ্টিরেখা চূড়ার নিচে। আরেকটু উপরে তোলো।')
                      : L(
                            'The line of sight goes over the top. Tilt down a little.',
                            'দৃষ্টিরেখা চূড়ার উপর দিয়ে যাচ্ছে। একটু নিচে নামাও।',
                        );
            },
            same: (a, b) => Math.abs(a.d - b.d) < 1.5,
            change: L(
                'You have measured from here. Walk at least 2 m and aim again.',
                'এখান থেকে মাপা হয়ে গেছে। অন্তত 2 m সরে আবার তাক করো।',
            ),
            heads: ['d (m)', 'θ', 'tan θ', 'h (m)'],
            cells: (r) => [N(r.d), N(r.a) + '°', fixed(Math.tan((r.a * Math.PI) / 180), 3), out(r)],
            result: (rows) => {
                const h = mean(rows.map(high));
                return {
                    name: L('Height', 'উচ্চতা'),
                    symbol: 'h',
                    value: h,
                    truth: tall,
                    unit: 'm',
                    digits: 1,
                    rule: L(
                        'h = d × tan θ + 1.5 m, because your eye is 1.5 m above the ground.',
                        'h = d × tan θ + 1.5 m, কারণ চোখ মাটি থেকে 1.5 m উপরে।',
                    ),
                    wrong: [
                        mean(rows.map((r) => r.d / Math.tan((r.a * Math.PI) / 180) + EYE)),
                        mean(rows.map((r) => r.d * Math.sin((r.a * Math.PI) / 180) + EYE)),
                        h * 1.35,
                    ],
                    note: L(
                        'One degree matters most when the angle is large, so do not stand too close.',
                        'কোণ বড় হলে এক ডিগ্রির ভুলেও উচ্চতা অনেক বদলায়, তাই খুব কাছে দাঁড়াবে না।',
                    ),
                };
            },
            again: fresh,
        });
        const out = (r) => fixed(high(r), 1);
        function fresh() {
            tall = step(rnd(THING[thing][1], THING[thing][2]), 0.1);
            away = Math.round(rnd(14, 24));
            tilt = 10;
            build();
        }
        self.enter = () => {
            const g = self.group;
            g.add(mesh(new THREE.BoxGeometry(13, 0.3, 5.4), Mat.solid('#5f9a4e', 0.95), 0, -0.15, -0.6));
            // 42 m on 2048 pixels, from 1 m right of the foot to the left.
            const tape = scale(42 * S, 0.34, 2048, 128, '#ffe08a', (q) => {
                const px = 2048 / 42;
                for (let i = 0; i <= 40; i++) {
                    const x = 2048 - (i + 1) * px;
                    q.fillRect(x - 2, 0, 4, i % 5 ? 30 : 48);
                    if (i % 5 === 0) write(q, 52, N(i), x, 88);
                }
            });
            tape.position.set(FOOT + S - 21 * S, 0.12, 0.75);
            tape.rotation.x = -0.75;
            g.add(tape);
            target = new THREE.Group();
            target.position.set(FOOT, 0, 0);
            g.add(target);
            person = new THREE.Group();
            person.add(
                mesh(cyl(0.035, 0.05, 0.13, 12), Mat.solid('#1f5fc4', 0.7), 0, 0.125, 0),
                mesh(cyl(0.028, 0.028, 0.07, 10), Mat.solid('#3a3a3a', 0.8), 0, 0.035, 0),
                mesh(ball(0.036, 16), Mat.solid('#8d5a3a', 0.7), 0, 0.215, 0),
                mesh(
                    new THREE.ConeGeometry(0.05, 0.18, 4).rotateX(Math.PI),
                    new THREE.MeshBasicMaterial({ color: '#d21f1f' }),
                    0,
                    0.34,
                    0.72,
                ),
            );
            sight = mesh(
                cyl(0.011, 0.011, 1, 6).translate(0, 0.5, 0),
                new THREE.MeshBasicMaterial({ color: '#ffef5a' }),
                0,
                EYE * S,
                0,
            );
            person.add(sight);
            g.add(person);
            // The clinometer: a half circle that tilts with the line of sight, and a string that always hangs straight down.
            const big = new THREE.Group();
            big.position.set(-2.5, 3.4, 0.6);
            meter = new THREE.Group();
            const face = scale(2, 1, 1024, 512, null, (q) => {
                q.fillStyle = '#fffdf6';
                q.beginPath();
                q.arc(512, 0, 510, 0, Math.PI);
                q.fill();
                q.fillStyle = q.strokeStyle = '#14201a';
                for (let i = -90; i <= 90; i++) {
                    const a = (i * Math.PI) / 180,
                        r = i % 10 ? (i % 5 ? 478 : 462) : 440;
                    q.lineWidth = i % 10 ? 2 : 4;
                    q.beginPath();
                    q.moveTo(512 - Math.sin(a) * r, Math.cos(a) * r);
                    q.lineTo(512 - Math.sin(a) * 506, Math.cos(a) * 506);
                    q.stroke();
                    if (i % 10 === 0 && Math.abs(i) < 90)
                        write(q, 40, N(Math.abs(i)), 512 - Math.sin(a) * 404, Math.cos(a) * 404);
                }
            });
            face.position.y = -0.5;
            meter.add(
                face,
                mesh(cyl(0.05, 0.05, 2.2, 16).rotateZ(Math.PI / 2), dark(), 0, 0.05, 0),
                mesh(
                    new THREE.ConeGeometry(0.09, 0.2, 16).rotateZ(-Math.PI / 2),
                    Mat.solid('#ffc542', 0.5),
                    1.2,
                    0.05,
                    0,
                ),
            );
            plumb = new THREE.Group();
            plumb.add(
                mesh(
                    new THREE.BoxGeometry(0.012, 1.12, 0.01),
                    new THREE.MeshBasicMaterial({ color: '#d21f1f' }),
                    0,
                    -0.56,
                    0.02,
                ),
                mesh(ball(0.06, 16), Mat.solid('#d21f1f', 0.4), 0, -1.16, 0.02),
            );
            big.add(meter, plumb);
            g.add(big);
            fresh();
            book.clear();
            look.go('all');
            self.panel();
        };
        function build() {
            free(target);
            const h = tall * S;
            if (thing === 'tree') {
                target.add(
                    mesh(cyl(0.035, 0.07, h - 0.12, 12).translate(0, (h - 0.12) / 2, 0), Mat.solid('#8a6a46', 0.9)),
                );
                for (let i = 0; i < 9; i++) {
                    const leaf = mesh(
                        new THREE.ConeGeometry(0.07, 0.62, 5).translate(0, 0.31, 0).scale(1, 1, 0.3),
                        Mat.solid('#2f7d3a', 0.8),
                        0,
                        h - 0.14,
                        0,
                    );
                    leaf.rotation.set(0, i * 0.7, 0);
                    leaf.rotateZ(1.45 + (i % 3) * 0.22);
                    target.add(leaf);
                }
                target.add(
                    mesh(
                        new THREE.ConeGeometry(0.03, 0.14, 6).translate(0, 0.07, 0),
                        Mat.solid('#58a04a', 0.8),
                        0,
                        h - 0.14,
                        0,
                    ),
                );
            } else if (thing === 'house') {
                const map = picture(256, 512, (q) => {
                    q.fillStyle = '#e8d9b8';
                    q.fillRect(0, 0, 256, 512);
                    q.fillStyle = '#4a7d9a';
                    for (let y = 0; y < 6; y++)
                        for (let x = 0; x < 3; x++) q.fillRect(24 + x * 78, 24 + y * 82, 50, 46);
                });
                target.add(
                    mesh(
                        new THREE.BoxGeometry(1, h, 0.8),
                        new THREE.MeshStandardMaterial({ map, roughness: 0.8 }),
                        0.5,
                        h / 2,
                        0,
                    ),
                );
            } else {
                const red = Mat.solid('#d0342c', 0.5, 0.3);
                for (const x of [-1, 1])
                    for (const z of [-1, 1]) {
                        const leg = mesh(cyl(0.018, 0.018, 1, 6), red, x * 0.11, h / 2, z * 0.11);
                        leg.scale.y = Math.hypot(h, 0.22);
                        leg.rotation.set((-z * 0.22) / h, 0, (x * 0.22) / h);
                        target.add(leg);
                    }
                for (let i = 1; i < 8; i++) {
                    const w = 0.44 * (1 - i / 8);
                    target.add(
                        mesh(
                            new THREE.BoxGeometry(w, 0.025, w),
                            i % 2 ? Mat.solid('#ffffff', 0.5) : red,
                            0,
                            (h * i) / 8,
                            0,
                        ),
                    );
                }
            }
            target.add(shadow(0.8, 0, 0));
            pose();
        }
        function pose() {
            const a = (tilt * Math.PI) / 180;
            person.position.x = FOOT - away * S;
            // The line stops a little behind the target.
            sight.scale.y = Math.min((away * S + 0.5) / Math.cos(a), 5.2);
            sight.rotation.z = a - Math.PI / 2;
            meter.rotation.z = a;
            look.follow();
            Stage.draw();
        }
        self.panel = (keep) => {
            hint(L('Tilt until the yellow line touches the top', 'হলুদ রেখা চূড়া ছোঁয়া পর্যন্ত কাত করো'));
            page(
                self,
                look,
                book,
                [
                    L('How high is it?', 'কত উঁচু?'),
                    L(
                        'Aim the clinometer at the top, read the angle and the distance, then use tan θ.',
                        'ক্লিনোমিটার চূড়ায় তাক করো, কোণ ও দূরত্ব পড়ো, তারপর tan θ দিয়ে উচ্চতা বের করো।',
                    ),
                ],
                chips(
                    'thing',
                    Object.keys(THING).map((k) => [k, THING[k][0]]),
                    thing,
                ) +
                    knob('away', L('Walk: near ↔ far', 'হাঁটো: কাছে ↔ দূরে'), away, 8, 38, 1) +
                    knob('tilt', L('Tilt of the clinometer', 'ক্লিনোমিটার কাত করো'), tilt, 0, 75, 0.5),
                keep,
            );
            chosen('thing', (k) => {
                thing = k;
                book.clear();
                fresh();
                self.panel(true);
            });
            slide('away', '', (v) => {
                away = v;
                pose();
            });
            slide('tilt', '', (v) => {
                tilt = v;
                pose();
            });
        };
        self.book = book;
        self.set = (i) => {
            away = 12 + i * 4;
            tilt = step(truth(), 0.5);
            pose();
        };
        self.state = () => ({ tall, away, tilt, truth: truth() });
        return self;
    })();

    return scenes;
};
