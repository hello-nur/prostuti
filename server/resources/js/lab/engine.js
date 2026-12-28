/* The 3D science lab: the stage, the experiments and the panel beside them. The website and the Android app run this same
   file (server/resources/js/lab/engine.js and web/lab/lab.js; a test keeps them equal), so it is plain JavaScript that
   old Android WebViews can read: no ?. or ??, and no imports.

   ProstutiLab(THREE).mount(el, options) draws the lab in el and returns { destroy, setLeft }. Options:
   - lang "en" or "bn"; bnDigits writes numbers with Bangla digits
   - stage "ssc", "hsc" or "adm"; adm guesses first, for a score where a wrong answer costs `negative`
   - subjects [{ key, name: [en, bn], limit, left, experiments: [{ key, name, items, viva, guide }] }]; left is null without a limit
   - readings is how many readings a measuring experiment needs (3 when left out)
   - onTry(subject, experiment) after each finished practice; it gives, or promises, what is left: { chemistry: 3, … }
   - onMore, when the student can get more practices a day; it opens the page about that, with
     moreText on its button instead of "Get more practices" */
window.ProstutiLab = (THREE) => ({
    mount(host, options) {
        const bn = options.lang === 'bn',
            hsc = options.stage !== 'ssc',
            adm = options.stage === 'adm';
        const L = (en, b) => (bn ? b : en),
            P = (a) => (a ? esc(a[bn ? 1 : 0] || a[0] || '') : '');
        const N = (s) => (options.bnDigits ? String(s).replace(/\d/g, (d) => '০১২৩৪৫৬৭৮৯'[d]) : String(s));
        // The texts come from the admin panel, so they are never trusted as HTML.
        function esc(s) {
            return String(s).replace(/[&<>"']/g, (c) => '&#' + c.charCodeAt(0) + ';');
        }
        const formula = (s) =>
            esc(s)
                .replace('-&#62;', '→')
                .replace(/([A-Za-z)\]])(\d+)/g, '$1<sub>$2</sub>');
        const shuffle = (list) => {
            const a = list.slice();
            for (let i = a.length - 1; i > 0; i--) {
                const j = Math.floor(Math.random() * (i + 1)),
                    t = a[i];
                a[i] = a[j];
                a[j] = t;
            }
            return a;
        };
        const lerp = (a, b, k) => a + (b - a) * k;
        const calm = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

        host.innerHTML =
            '<div class="plab"><div class="plab-tabs" role="tablist" id="lab-tabs"></div><div class="plab-view"><canvas aria-label="' +
            L('3D lab', '৩ডি ল্যাব') +
            '"></canvas><button type="button" id="lab-back" class="plab-back" hidden></button><div id="lab-hint" class="plab-hint"></div></div>' +
            '<div class="plab-side"><div id="lab-head"></div><div id="lab-panel" class="plab-panel" aria-live="polite"></div></div></div>';
        const root = host.firstElementChild,
            view = root.querySelector('.plab-view'),
            canvas = root.querySelector('canvas');
        const $ = (id) => root.querySelector('#lab-' + id);
        const each = (selector, f) => Array.prototype.forEach.call($('panel').querySelectorAll(selector), f);
        const on = (id, f) => {
            if ($(id)) $(id).onclick = f;
        };

        /* ---------- What is left today, and the score ---------- */
        const subjects = options.subjects.map((s) => Object.assign({}, s));
        let subject = subjects[0],
            experiment = null,
            score = { n: 0, points: 0 };
        const mayTry = () => subject.left === null || subject.left > 0;
        function tried() {
            if (subject.left !== null) subject.left = Math.max(0, subject.left - 1);
            head();
            const after = options.onTry && options.onTry(subject.key, experiment.key);
            if (after) Promise.resolve(after).then(setLeft, () => {});
        }
        function setLeft(left) {
            if (!left || gone) return;
            const could = mayTry();
            subjects.forEach((s) => {
                if (left[s.key] !== undefined) s.left = left[s.key];
            });
            head();
            if (could !== mayTry()) scene().panel(true);
        }
        function mark(ok) {
            score.n++;
            score.points += ok ? 1 : -(options.negative || 0);
            head();
        }
        const verdict = (ok) =>
            '<div class="plab-res ' +
            (ok ? '' : 'bad') +
            '"><b class="big">' +
            (ok ? L('Correct', 'সঠিক') : L('Not this time', 'এবার হলো না')) +
            '</b></div>';
        const choices = (list) =>
            '<div class="plab-options">' +
            list.map((t, i) => '<button type="button" class="ghost" data-o="' + i + '">' + t + '</button>').join('') +
            '</div>';
        const answer = (f) =>
            each('[data-o]', (b) => {
                b.onclick = () => f(Number(b.dataset.o));
            });
        const used = () =>
            mayTry()
                ? ''
                : '<div class="plab-warn"><b>' +
                  L('You have used today’s practices.', 'আজকের অনুশীলন শেষ।') +
                  '</b> ' +
                  L(
                      'They start again after midnight. You can still look around.',
                      'রাত ১২টার পর আবার করতে পারবে। এখনো ঘুরে দেখতে পারো।',
                  ) +
                  (options.onMore
                      ? '<button type="button" class="go" id="lab-more">' +
                        esc(options.moreText || L('Get more practices', 'আরও অনুশীলন নাও')) +
                        '</button>'
                      : '') +
                  '</div>';
        const hint = (s) => {
            $('hint').textContent = s || '';
            $('hint').hidden = !s;
        };

        /* ---------- The stage: camera, touch, clock ---------- */
        const V = (x, y, z) => new THREE.Vector3(x, y, z);
        const Stage = { scene: new THREE.Scene(), frames: 0, auto: true };
        const orbit = { th: 0, ph: 1.2, r: 8, tx: 0, ty: 1, tz: 0 },
            fingers = new Map();
        let renderer = null,
            gone = false,
            need = 2,
            slow = 0,
            sharp = Math.min(window.devicePixelRatio || 1, 2),
            last = 0,
            tweens = [],
            moved = 0,
            pinch = 0,
            limits = { near: 4, far: 12, lo: 0.35, hi: 1.5, wide: 1.3 };
        const camera = new THREE.PerspectiveCamera(36, 1, 0.1, 60);

        function light() {
            Stage.scene.background = new THREE.Color('#0b5d45');
            const sun = new THREE.DirectionalLight('#fff4dd', 1.5);
            sun.position.set(-3, 6, 5);
            Stage.scene.add(sun, new THREE.HemisphereLight('#ffffff', '#6f8c7e', 0.35));
            // Without WebGL the panel still gives every result, so the picture is only left out.
            try {
                renderer = new THREE.WebGLRenderer({ canvas, antialias: true });
            } catch {
                view.classList.add('plain');
                return;
            }
            renderer.setPixelRatio(sharp);
            // A few bright boxes are enough of a room for glass and metal to reflect.
            const room = new THREE.Scene();
            const box = (c, k, s, p) => {
                const m = new THREE.Mesh(
                    new THREE.BoxGeometry(...s),
                    new THREE.MeshBasicMaterial({ color: new THREE.Color(c).multiplyScalar(k) }),
                );
                m.position.set(...p);
                room.add(m);
            };
            room.background = new THREE.Color('#3f5a50');
            box('#ffffff', 9, [6, 0.2, 3], [0, 6, 2]);
            box('#fff2d6', 4, [0.2, 4, 2.4], [-7, 2, 2]);
            box('#dff3ff', 4, [0.2, 4, 1.4], [7, 2, 1]);
            box('#d9c8a4', 0.8, [14, 0.2, 14], [0, -3, 0]);
            const maker = new THREE.PMREMGenerator(renderer);
            Stage.scene.environment = maker.fromScene(room, 0.03).texture;
            maker.dispose();
            free(room);
        }
        function size() {
            const b = view.getBoundingClientRect();
            if (!b.width || !b.height || !renderer) return;
            renderer.setSize(b.width, b.height, false);
            camera.aspect = b.width / b.height;
            camera.updateProjectionMatrix();
            Stage.draw();
        }
        Stage.draw = () => {
            need = Math.max(need, 2);
        };
        Stage.look = (v) => {
            Object.assign(orbit, v);
            limits = {
                near: v.r * 0.45,
                far: v.r * 1.5,
                lo: v.lo === undefined ? 0.35 : v.lo,
                hi: v.hi || 1.5,
                wide: v.wide || 1.3,
            };
            Stage.draw();
        };
        // Runs f(0..1) over some seconds. Changing the experiment or starting again drops whatever is still running.
        Stage.tween = (sec, f) => new Promise((done) => tweens.push({ t: 0, sec: calm ? sec * 0.15 : sec, f, done }));
        Stage.stop = () => {
            tweens = [];
        };
        Stage.step = (dt) => {
            tweens.slice().forEach((w) => {
                if (tweens.indexOf(w) < 0) return;
                w.t += dt;
                const k = Math.min(1, w.t / w.sec);
                w.f(k * k * (3 - 2 * k), k);
                if (k === 1) {
                    tweens = tweens.filter((x) => x !== w);
                    w.done();
                }
            });
            const s = scene(),
                live = s && s.tick && s.tick(dt);
            if (live || tweens.length) Stage.draw();
        };
        Stage.render = () => {
            Stage.frames++;
            if (!renderer) return;
            const far = orbit.r * Math.max(1, limits.wide / camera.aspect),
                s = Math.sin(orbit.ph);
            camera.position.set(
                orbit.tx + far * s * Math.sin(orbit.th),
                orbit.ty + far * Math.cos(orbit.ph),
                orbit.tz + far * s * Math.cos(orbit.th),
            );
            camera.lookAt(orbit.tx, orbit.ty, orbit.tz);
            renderer.render(Stage.scene, camera);
        };
        // A weak phone gets a coarser picture instead of a jerky one.
        function keepUp(took) {
            slow = took > 45 ? slow + 1 : Math.max(0, slow - 1);
            if (slow < 12 || !renderer || sharp <= 0.6) return;
            slow = 0;
            sharp = Math.max(0.6, sharp * 0.7);
            renderer.setPixelRatio(sharp);
            size();
        }
        function loop(t) {
            if (gone) return;
            requestAnimationFrame(loop);
            if (!Stage.auto) return;
            const took = t - last;
            last = t;
            Stage.step(Math.min(0.1, took / 1000));
            // Nothing moving means nothing drawn, which saves the battery.
            if (need > 0 && experiment) {
                need--;
                keepUp(took);
                Stage.render();
            } else slow = 0;
        }
        const turn = (x, y) => {
            orbit.th -= x;
            orbit.ph = Math.min(limits.hi, Math.max(limits.lo, orbit.ph - y));
            Stage.draw();
        };
        const zoom = (k) => {
            orbit.r = Math.min(limits.far, Math.max(limits.near, orbit.r * k));
            Stage.draw();
        };
        function pickAt(x, y) {
            const b = canvas.getBoundingClientRect(),
                ray = new THREE.Raycaster();
            ray.setFromCamera({ x: ((x - b.left) / b.width) * 2 - 1, y: 1 - ((y - b.top) / b.height) * 2 }, camera);
            const hits = ray.intersectObject(scene().group, true);
            for (let i = 0; i < hits.length; i++) {
                let seen = true,
                    pick;
                for (let o = hits[i].object; o; o = o.parent) {
                    if (!o.visible) seen = false;
                    if (pick === undefined) pick = o.userData.pick;
                }
                if (seen && pick) return scene().pick && scene().pick(pick);
            }
        }
        function controls() {
            const gap = () => {
                const two = Array.from(fingers.values());
                return Math.hypot(two[0].x - two[1].x, two[0].y - two[1].y);
            };
            canvas.addEventListener('pointerdown', (e) => {
                canvas.setPointerCapture(e.pointerId);
                if (!fingers.size) moved = 0;
                fingers.set(e.pointerId, { x: e.clientX, y: e.clientY });
                if (fingers.size === 2) {
                    pinch = gap();
                    moved = 99;
                }
            });
            canvas.addEventListener('pointermove', (e) => {
                const p = fingers.get(e.pointerId);
                if (!p) return;
                const dx = e.clientX - p.x,
                    dy = e.clientY - p.y;
                p.x = e.clientX;
                p.y = e.clientY;
                moved += Math.abs(dx) + Math.abs(dy);
                if (fingers.size === 1) {
                    if (moved > 7) turn(dx * 0.008, dy * 0.006);
                } else {
                    const g = gap();
                    if (g && pinch) zoom(pinch / g);
                    pinch = g;
                }
            });
            const up = (e) => {
                const was = fingers.delete(e.pointerId);
                if (was && !fingers.size && moved <= 7 && e.type === 'pointerup') pickAt(e.clientX, e.clientY);
            };
            canvas.addEventListener('pointerup', up);
            canvas.addEventListener('pointercancel', up);
            canvas.addEventListener(
                'wheel',
                (e) => {
                    // A plain scroll moves the page; with Ctrl, or a trackpad pinch, it zooms.
                    if (!e.ctrlKey) return;
                    e.preventDefault();
                    zoom(1 + e.deltaY * 0.004);
                },
                { passive: false },
            );
            canvas.tabIndex = 0;
            canvas.addEventListener('keydown', (e) => {
                const k = { ArrowLeft: [0.12, 0], ArrowRight: [-0.12, 0], ArrowUp: [0, 0.08], ArrowDown: [0, -0.08] }[
                    e.key
                ];
                if (k) {
                    e.preventDefault();
                    turn(k[0], k[1]);
                } else if (e.key === '+' || e.key === '=') zoom(0.9);
                else if (e.key === '-') zoom(1.1);
            });
        }

        /* ---------- Materials and shapes ---------- */
        const Mat = {
            glass: (c, o) =>
                new THREE.MeshStandardMaterial({
                    color: c,
                    transparent: true,
                    opacity: o,
                    roughness: 0.04,
                    metalness: 0.15,
                    side: THREE.DoubleSide,
                    depthWrite: false,
                    envMapIntensity: 1.7,
                }),
            liquid: (c, o = 0.82) =>
                new THREE.MeshStandardMaterial({
                    color: c,
                    transparent: true,
                    opacity: o,
                    roughness: 0.12,
                    envMapIntensity: 0.45,
                }),
            solid: (c, r = 0.55, m = 0) =>
                new THREE.MeshStandardMaterial({ color: c, roughness: r, metalness: m, envMapIntensity: m ? 1 : 0.55 }),
        };
        const mesh = (g, m, x = 0, y = 0, z = 0) => {
            const o = new THREE.Mesh(g, m);
            o.position.set(x, y, z);
            return o;
        };
        const cyl = (a, b, h, n = 28, open = false) => new THREE.CylinderGeometry(a, b, h, n, 1, open);
        const lathe = (points, n = 32) =>
            new THREE.LatheGeometry(
                points.map((p) => new THREE.Vector2(p[0], p[1])),
                n,
            );
        const ball = (r, n = 20) => new THREE.SphereGeometry(r, n, Math.ceil(n * 0.7));
        const rod = (a, b, c, r = 0.022) => {
            const d = b.clone().sub(a),
                m = mesh(cyl(r, r, d.length(), 8), new THREE.MeshBasicMaterial({ color: c }));
            m.position.copy(a).add(b).multiplyScalar(0.5);
            m.quaternion.setFromUnitVectors(V(0, 1, 0), d.normalize());
            return m;
        };
        function picture(w, h, draw) {
            const c = document.createElement('canvas');
            c.width = w;
            c.height = h;
            draw(c.getContext('2d'), c);
            const map = new THREE.CanvasTexture(c);
            map.colorSpace = THREE.SRGBColorSpace;
            map.anisotropy = 4;
            return map;
        }
        function shadow(r, x, z, o = 0.3) {
            const map = picture(64, 64, (g) => {
                const a = g.createRadialGradient(32, 32, 4, 32, 32, 32);
                a.addColorStop(0, 'rgba(20,30,20,' + o + ')');
                a.addColorStop(1, 'rgba(20,30,20,0)');
                g.fillStyle = a;
                g.fillRect(0, 0, 64, 64);
            });
            const m = mesh(
                new THREE.PlaneGeometry(r * 2, r * 2),
                new THREE.MeshBasicMaterial({ map, transparent: true, depthWrite: false }),
                x,
                0.006,
                z,
            );
            m.rotation.x = -Math.PI / 2;
            return m;
        }
        function bench(g, y = 0) {
            g.add(
                mesh(new THREE.BoxGeometry(13, 0.3, 5.4), Mat.solid('#d9bf94', 0.55), 0, y - 0.15, -0.2),
                mesh(new THREE.BoxGeometry(13, 0.12, 0.06), Mat.solid('#ffc542', 0.5), 0, y - 0.1, 2.53),
                mesh(new THREE.BoxGeometry(12.4, 3, 4.6), Mat.solid('#0a4a37', 0.8), 0, y - 1.8, -0.3),
            );
        }
        // Text painted on a small canvas. With sub, the digits after a letter or a bracket become subscripts.
        const family = window.getComputedStyle(host).fontFamily || 'sans-serif';
        function paint(text, { sub = false, size: px = 64, ink = '#12241c', bg = '#fffdf6', width = 0 } = {}) {
            const bits = [];
            // Whole words stay together, because Bangla letters join only within one piece.
            if (sub)
                text.split(/([A-Za-z)\]]\d+)/).forEach((part, i) =>
                    i % 2 ? bits.push([part[0], 0], [part.slice(1), 1]) : bits.push([part, 0]),
                );
            else bits.push([text, 0]);
            const font = (small) => '700 ' + (small ? px * 0.62 : px) + 'px ' + family;
            const g = document.createElement('canvas').getContext('2d');
            const wide = bits.reduce((n, b) => {
                g.font = font(b[1]);
                return n + g.measureText(b[0]).width;
            }, 0);
            const w = Math.ceil(Math.max(width, wide + 36)),
                h = Math.ceil(px * 1.5);
            const map = picture(w, h, (q) => {
                q.fillStyle = bg;
                q.fillRect(0, 0, w, h);
                q.fillStyle = ink;
                q.textBaseline = 'middle';
                let x = (w - wide) / 2;
                bits.forEach((b) => {
                    q.font = font(b[1]);
                    q.fillText(b[0], x, h / 2 + (b[1] ? px * 0.24 : px * 0.04));
                    x += q.measureText(b[0]).width;
                });
            });
            return { map, ratio: w / h };
        }
        // Many small balls drawn in one go; place moves and scales each one.
        function dots(n, r, color, place, flat) {
            const m = new THREE.InstancedMesh(
                    ball(r, 8),
                    flat ? new THREE.MeshBasicMaterial({ color }) : Mat.solid(color, 0.5),
                    n,
                ),
                q = new THREE.Object3D();
            for (let i = 0; i < n; i++) {
                q.scale.setScalar(1);
                place(q, i);
                q.updateMatrix();
                m.setMatrixAt(i, q.matrix);
            }
            return m;
        }
        function tag(text, h = 0.24) {
            const p = paint(text),
                s = new THREE.Sprite(new THREE.SpriteMaterial({ map: p.map, transparent: true, depthTest: false }));
            s.scale.set(h * p.ratio, h, 1);
            s.renderOrder = 9;
            return s;
        }
        function free(g) {
            g.traverse((o) => {
                if (o.geometry) o.geometry.dispose();
                [].concat(o.material || []).forEach((m) => {
                    if (m.map) m.map.dispose();
                    m.dispose();
                });
            });
            g.clear();
        }

        /* ---------- The page around the experiments ---------- */
        const scenes = {};
        const scene = () => experiment && scenes[experiment.key];
        const items = () => (experiment.items || []).filter((x) => hsc || x.ssc);
        function head() {
            const lines = [];
            if (subject.left !== null)
                lines.push(
                    L('Practices left today', 'আজ বাকি অনুশীলন') +
                        ': <b>' +
                        N(subject.left) +
                        '</b>' +
                        (subject.limit ? ' / ' + N(subject.limit) : ''),
                );
            if (adm)
                lines.push(
                    L('Score', 'স্কোর') +
                        ': <b>' +
                        N(score.points) +
                        ' / ' +
                        N(score.n) +
                        '</b> · ' +
                        (options.negative
                            ? L('a wrong answer costs ', 'ভুলে কাটা যাবে ') + N(options.negative)
                            : L('no negative marks', 'ভুলে নম্বর কাটা যাবে না')),
                );
            const more = subject.experiments.length > 1;
            $('head').hidden = !lines.length && !more;
            $('head').innerHTML =
                (lines.length ? '<p class="mute">' + lines.join('<br>') + '</p>' : '') +
                (more
                    ? '<div class="plab-chips">' +
                      subject.experiments
                          .map(
                              (x) =>
                                  '<button type="button" data-x="' +
                                  x.key +
                                  '" aria-pressed="' +
                                  (x === experiment) +
                                  '">' +
                                  P(x.name) +
                                  '</button>',
                          )
                          .join('') +
                      '</div>'
                    : '');
            // On a phone the experiments stand in one row, which scrolls to the open one.
            const now = $('head').querySelector('[aria-pressed=true]');
            if (now) now.parentNode.scrollLeft = now.offsetLeft - now.parentNode.offsetLeft - 60;
            Array.prototype.forEach.call($('head').querySelectorAll('[data-x]'), (b) => {
                b.onclick = () => open(subject, subject.experiments.filter((x) => x.key === b.dataset.x)[0]);
            });
        }
        function tabs() {
            $('tabs').innerHTML = subjects
                .map(
                    (s) =>
                        '<button type="button" role="tab" data-s="' +
                        s.key +
                        '" aria-selected="' +
                        (s === subject) +
                        '">' +
                        P(s.name) +
                        '</button>',
                )
                .join('');
            Array.prototype.forEach.call($('tabs').querySelectorAll('button'), (b) => {
                b.onclick = () => {
                    const s = subjects.filter((x) => x.key === b.dataset.s)[0];
                    open(s, s.experiments[0]);
                };
            });
        }
        function leave() {
            Stage.stop();
            if (!experiment) return;
            if (scene().leave) scene().leave();
            free(scene().group);
            Stage.scene.remove(scene().group);
        }
        function open(s, x) {
            leave();
            subject = s;
            experiment = x;
            opened = {};
            $('back').hidden = true;
            Stage.scene.add(scene().group);
            tabs();
            head();
            scene().enter();
            Stage.draw();
        }
        // What the admin wrote for the practical notebook and the viva. What a student opened stays open.
        let opened = {};
        const fold = (id, head, body) =>
            '<details data-d="' +
            id +
            '"' +
            (opened[id] ? ' open' : '') +
            '><summary>' +
            head +
            '</summary>' +
            body +
            '</details>';
        // Only the texts of a notebook follow the choice of digits, before they become HTML.
        const T = (t) => esc(N(t[bn ? 1 : 0] || t[0] || ''));
        const lines = (t) => '<p>' + T(t).replace(/\n/g, '<br>') + '</p>';
        function study() {
            const g = experiment.guide || {},
                viva = (experiment.viva || []).filter((x) => hsc || x.ssc),
                parts = [
                    ['theory', L('Theory', 'তত্ত্ব')],
                    ['steps', L('Steps', 'কাজের ধারা')],
                    ['care', L('Take care', 'সতর্কতা')],
                ].filter((x) => g[x[0]]);
            return (
                (parts.length
                    ? fold(
                          'guide',
                          L('For your practical notebook', 'ব্যবহারিক খাতার জন্য'),
                          parts.map((x) => '<h3>' + x[1] + '</h3>' + lines(g[x[0]])).join(''),
                      )
                    : '') +
                (viva.length
                    ? fold(
                          'viva',
                          L('Viva questions', 'মৌখিক পরীক্ষার প্রশ্ন'),
                          viva.map((x, i) => fold('viva' + i, T(x.texts.name), lines(x.texts.answer))).join(''),
                      )
                    : '')
            );
        }
        // Shows a panel and wires what every panel can hold.
        function show(html, keep) {
            const y = $('panel').parentNode.scrollTop;
            $('panel').innerHTML = html + study();
            $('panel').parentNode.scrollTop = keep ? y : 0;
            each('details', (d) => {
                d.ontoggle = () => {
                    if (d.open) opened[d.dataset.d] = true;
                    else delete opened[d.dataset.d];
                };
            });
            on('more', () => options.onMore());
            if (!keep && root.getBoundingClientRect().top < -40) root.scrollIntoView({ block: 'start' });
        }
        const title = (big, small) => '<div><h2>' + big + '</h2><p class="mute">' + small + '</p></div>';

        /* ---------- Chemistry: mix any two substances ---------- */
        scenes.mixing = (() => {
            const self = { group: new THREE.Group() };
            const W = { r: 0.72, h: 1.75, z: 0.75 },
                VIEW = { th: 0, ph: 1.17, r: 8.3, tx: 0, ty: 1.3, tz: -0.2, wide: 1.2, hi: 1.5, lo: 0.3 },
                FRONT = [-1.55, 1.55];
            let main,
                board,
                mol,
                bottles,
                parts,
                pool,
                liq,
                sed,
                heap,
                ribbon,
                thermo,
                mercury,
                reading,
                splint,
                flame,
                glow,
                lamp,
                drops;
            let sel = [],
                phase = 'pick',
                molOn = false,
                level = 0,
                molTime = 0,
                guess = null,
                told = null,
                replaying = false,
                seen = false,
                SUB = {},
                MIX = {};
            const keys = () => Object.keys(SUB);
            const pairOf = (x, y) => MIX[x + '+' + y] || MIX[y + '+' + x];
            const out = () => (sel[0] && sel[1] ? pairOf(sel[0], sel[1]) : null);
            const SEE = {
                ppt: L('A solid sinks to the bottom', 'কঠিন পদার্থ নিচে জমে'),
                clears: L('A solid forms, then dissolves again', 'অধঃক্ষেপ হয়ে আবার গলে যায়'),
                gas: L('Gas bubbles come off', 'গ্যাসের বুদবুদ ওঠে'),
                coat: L('A metal coats the ribbon', 'ফিতার গায়ে ধাতু জমে'),
                warm: L('It only gets warmer', 'শুধু গরম হয়'),
                fade: L('The purple disappears', 'বেগুনি রং উধাও হয়'),
                flame: L('Nothing until you light it, then it burns', 'আগুন না ধরালে কিছু হয় না, ধরালে জ্বলে'),
                none: L('No reaction you can see', 'চোখে পড়ার মতো বিক্রিয়া হয় না'),
            };
            const kindOf = (m) => {
                const x = m.look;
                if (x.result !== 'react') return 'none';
                for (const k of ['flame', 'clears', 'ppt', 'coat', 'gas']) if (x[k]) return k;
                return x.warm || x.heat ? 'warm' : 'fade';
            };

            // Four choices. Any that would be partly true for this pair is left out.
            function ask() {
                const x = out().look,
                    right = kindOf(out()),
                    no = [right];
                if (x.gas) no.push('gas');
                if (x.warm || x.heat) no.push('warm');
                if (x.ppt) no.push('ppt');
                if (x.coat || x.ppt || sel.indexOf('kmno4') < 0) no.push('fade');
                if (sel.indexOf('mg') < 0) no.push('coat');
                const wrong = shuffle(Object.keys(SEE).filter((k) => no.indexOf(k) < 0)).slice(0, 3);
                told = null;
                guess = { right, list: shuffle([right].concat(wrong)) };
                phase = 'guess';
                panel();
            }
            function surprise() {
                const all = Object.keys(MIX),
                    react = Math.random() < 0.7,
                    some = all.filter((k) => (MIX[k].look.result === 'react') === react);
                const pair = shuffle(some.length ? some : all)[0];
                if (!pair) return;
                reset(true);
                sel = shuffle(pair.split('+'));
                sel.forEach((id, i) => bottles[id].position.set(FRONT[i], 0, W.z));
                ask();
                Stage.draw();
            }

            function bottle(id) {
                const c = SUB[id].look,
                    g = new THREE.Group(),
                    map = paint(SUB[id].formula, { sub: true, width: 240 }).map;
                g.userData.pick = id;
                const label = (r, h, y) =>
                    g.add(
                        mesh(
                            new THREE.CylinderGeometry(r, r, h, 14, 1, true, -0.95, 1.9),
                            new THREE.MeshStandardMaterial({ map, roughness: 0.6 }),
                            0,
                            y,
                            0,
                        ),
                    );
                if (c.kind === 'liquid') {
                    g.cap = mesh(cyl(0.15, 0.15, 0.13, 20), Mat.solid('#12382c', 0.5), 0, 0.93, 0);
                    g.add(
                        mesh(cyl(0.255, 0.255, 0.46), Mat.liquid(c.color, Math.max(0.45, thick(c.color))), 0, 0.26, 0),
                        mesh(
                            lathe([
                                [0, 0.01],
                                [0.27, 0.01],
                                [0.29, 0.05],
                                [0.29, 0.56],
                                [0.25, 0.66],
                                [0.12, 0.74],
                                [0.12, 0.88],
                                [0.14, 0.9],
                            ]),
                            Mat.glass('#eafff8', 0.26),
                        ),
                    );
                    label(0.297, 0.3, 0.3);
                } else if (c.kind === 'gas') {
                    g.cap = mesh(cyl(0.35, 0.35, 0.05, 28), Mat.glass('#dff5ee', 0.6), 0, 0.98, 0);
                    g.add(
                        mesh(
                            lathe([
                                [0, 0.01],
                                [0.28, 0.01],
                                [0.3, 0.05],
                                [0.3, 0.92],
                                [0.33, 0.95],
                            ]),
                            Mat.glass('#f2fffb', 0.26),
                        ),
                    );
                    g.add(
                        dots(26, 0.028, c.color, (q, i) => {
                            const a = i * 2.4,
                                r = 0.23 * Math.sqrt(((i * 7) % 26) / 26);
                            q.position.set(r * Math.cos(a), 0.08 + (0.8 * ((i * 11) % 26)) / 26, r * Math.sin(a));
                        }),
                    );
                    label(0.306, 0.26, 0.42);
                } else {
                    g.cap = mesh(cyl(0.33, 0.33, 0.1, 28), Mat.solid('#e0483a', 0.5), 0, 0.59, 0);
                    g.add(
                        mesh(
                            lathe([
                                [0, 0.01],
                                [0.29, 0.01],
                                [0.31, 0.05],
                                [0.31, 0.5],
                                [0.33, 0.54],
                            ]),
                            Mat.glass('#eafff8', 0.26),
                        ),
                    );
                    g.add(
                        c.metal
                            ? strip(0.2, 0.34, 3)
                            : mesh(cyl(0.28, 0.28, 0.24, 24), Mat.solid('#ffffff', 0.95), 0, 0.14, 0),
                    );
                    label(0.317, 0.24, 0.25);
                }
                g.add(g.cap, shadow(0.5, 0, 0));
                return g;
            }
            // A curled metal ribbon.
            function strip(r, h, turns) {
                const n = 90,
                    at = [],
                    faces = [];
                for (let i = 0; i <= n; i++) {
                    const a = (i / n) * turns * 6.283,
                        y = 0.06 + (h * i) / n,
                        k = i * 2;
                    at.push(r * Math.cos(a), y, r * Math.sin(a), r * Math.cos(a), y + 0.07, r * Math.sin(a));
                    if (i < n) faces.push(k, k + 1, k + 2, k + 1, k + 3, k + 2);
                }
                const g = new THREE.BufferGeometry();
                g.setAttribute('position', new THREE.Float32BufferAttribute(at, 3));
                g.setIndex(faces);
                g.computeVertexNormals();
                const m = Mat.solid('#c9ced2', 0.28, 0.85);
                m.side = THREE.DoubleSide;
                return new THREE.Mesh(g, m);
            }
            // Strong colours look thicker than pale ones.
            function thick(c) {
                const s = new THREE.Color(c).getHex(THREE.SRGBColorSpace),
                    v = [s >> 16, (s >> 8) & 255, s & 255];
                return 0.34 + 0.52 * Math.min(1, ((Math.max(...v) - Math.min(...v)) / 255) * 1.5);
            }

            self.enter = () => {
                SUB = {};
                MIX = {};
                items().forEach((x) => {
                    if (x.kind === 'substance') SUB[x.key] = x;
                });
                items().forEach((x) => {
                    const two = x.key.split('+');
                    if (x.kind === 'mixture' && SUB[two[0]] && SUB[two[1]]) MIX[x.key] = x;
                });
                main = new THREE.Group();
                mol = new THREE.Group();
                mol.visible = false;
                self.group.add(main, mol);
                bench(main);
                shelf();
                vessel();
                Stage.look(VIEW);
                clean();
                sel = [];
                phase = 'pick';
                guess = told = null;
                if (!seen && pairOf('water', 'oxygen')) {
                    sel = ['water', 'oxygen'];
                    sel.forEach((id, i) => bottles[id].position.set(FRONT[i], 0, W.z));
                    phase = 'ready';
                }
                seen = true;
                panel();
            };
            function shelf() {
                const ids = keys(),
                    back = Math.ceil(ids.length / 2),
                    gap = Math.min(0.92, 5.6 / (back - 1 || 1));
                main.add(
                    mesh(
                        new THREE.BoxGeometry(gap * back + 0.5, 0.55, 0.9),
                        Mat.solid('#b98955', 0.7),
                        0,
                        0.275,
                        -1.75,
                    ),
                );
                main.add(mesh(new THREE.BoxGeometry(6.6, 1.32, 0.08), Mat.solid('#b98955', 0.7), 0, 2.72, -2.62));
                board = mesh(new THREE.PlaneGeometry(6.4, 1.12), new THREE.MeshBasicMaterial(), 0, 2.72, -2.57);
                main.add(board);
                bottles = {};
                ids.forEach((id, i) => {
                    const up = i < back,
                        n = up ? back : ids.length - back,
                        b = (bottles[id] = bottle(id));
                    b.home = V(((up ? i : i - back) - (n - 1) / 2) * gap, up ? 0.55 : 0, up ? -1.75 : -0.75);
                    b.position.copy(b.home);
                    main.add(b);
                });
            }
            function vessel() {
                const v = new THREE.Group();
                v.position.z = W.z;
                main.add(v);
                liq = mesh(cyl(W.r - 0.035, W.r - 0.035, 1, 40), Mat.liquid('#ffffff'));
                liq.renderOrder = 1;
                sed = mesh(cyl(W.r - 0.04, W.r - 0.04, 1, 40), Mat.solid('#fff', 0.95));
                heap = mesh(
                    new THREE.SphereGeometry(0.4, 24, 8, 0, 6.3, 0, 1.57),
                    Mat.solid('#fff', 0.95),
                    0,
                    0.045,
                    0,
                );
                ribbon = strip(0.3, 0.4, 2.2);
                const glass = mesh(
                    lathe(
                        [
                            [0, 0.02],
                            [W.r - 0.06, 0.02],
                            [W.r, 0.08],
                            [W.r, W.h - 0.05],
                            [W.r + 0.06, W.h],
                        ],
                        44,
                    ),
                    Mat.glass('#f0fffb', 0.2),
                );
                glass.renderOrder = 3;
                const edge = Mat.glass('#ffffff', 0.75);
                v.add(
                    mesh(new THREE.TorusGeometry(W.r + 0.05, 0.022, 8, 48).rotateX(1.5708), edge, 0, W.h, 0),
                    mesh(new THREE.TorusGeometry(W.r - 0.04, 0.02, 8, 48).rotateX(1.5708), edge, 0, 0.03, 0),
                    shadow(1.15, 0, 0, 0.4),
                    liq,
                    sed,
                    heap,
                    ribbon,
                    glass,
                );
                for (let i = 1; i < 6; i++)
                    v.add(
                        mesh(
                            new THREE.CylinderGeometry(
                                W.r + 0.004,
                                W.r + 0.004,
                                0.012,
                                10,
                                1,
                                true,
                                0.55,
                                i % 2 ? 0.22 : 0.34,
                            ),
                            new THREE.MeshBasicMaterial({ color: '#ffffff', side: 2 }),
                            0,
                            0.1 + i * 0.24,
                            0,
                        ),
                    );

                thermo = new THREE.Group();
                thermo.position.set(0.46, 0.1, -0.1);
                thermo.rotation.z = -0.16;
                mercury = mesh(cyl(0.02, 0.02, 1, 10).translate(0, 0.5, 0), Mat.solid('#d62839', 0.3), 0, 0.05, 0);
                thermo.add(
                    mesh(cyl(0.045, 0.045, 2.2, 14), Mat.glass('#ffffff', 0.4), 0, 1.1, 0),
                    mesh(ball(0.07), Mat.solid('#d62839', 0.3), 0, 0.04, 0),
                    mercury,
                );
                reading = null;

                pool = new THREE.InstancedMesh(ball(1, 9), Mat.solid('#ffffff', 0.5), 320);
                pool.frustumCulled = false;
                pool.setColorAt(0, new THREE.Color());

                splint = new THREE.Group();
                flame = mesh(
                    lathe(
                        [
                            [0, 0],
                            [0.07, 0.08],
                            [0.05, 0.2],
                            [0, 0.36],
                        ],
                        14,
                    ),
                    new THREE.MeshBasicMaterial({ color: '#ffb02e' }),
                );
                splint.add(
                    mesh(cyl(0.022, 0.022, 1.5, 8).rotateZ(1.2).translate(0.7, -0.26, 0), Mat.solid('#b98955')),
                    flame,
                );
                const map = picture(128, 128, (g) => {
                    const a = g.createRadialGradient(64, 64, 2, 64, 64, 64);
                    a.addColorStop(0, '#fff');
                    a.addColorStop(0.25, 'rgba(255,240,200,.8)');
                    a.addColorStop(1, 'rgba(255,200,90,0)');
                    g.fillStyle = a;
                    g.fillRect(0, 0, 128, 128);
                });
                glow = new THREE.Sprite(
                    new THREE.SpriteMaterial({
                        map,
                        transparent: true,
                        depthTest: false,
                        blending: THREE.AdditiveBlending,
                    }),
                );
                glow.position.y = 0.8;
                lamp = new THREE.PointLight('#fff0cc', 0, 14);
                lamp.position.y = 1;

                drops = new THREE.Group();
                const wet = Mat.glass('#c9ecff', 0.85),
                    bead = ball(0.03, 8);
                for (let i = 0; i < 46; i++) {
                    const a = i * 2.4,
                        m = mesh(
                            bead,
                            wet,
                            (W.r - 0.03) * Math.sin(a),
                            0.2 + (1.4 * ((i * 17) % 46)) / 46,
                            (W.r - 0.03) * Math.cos(a),
                        );
                    m.scale.setScalar(0.6 + (i % 4) * 0.35);
                    drops.add(m);
                }
                v.add(thermo, pool, splint, glow, lamp, drops);
            }

            function fill(h) {
                level = h;
                liq.visible = h > 0.01;
                liq.scale.y = Math.max(h, 0.001);
                liq.position.y = 0.05 + h / 2;
            }
            function tint(c) {
                liq.material.color.set(c);
                liq.material.opacity = thick(c);
            }
            function fade(sec, c, opacity) {
                const a = liq.material.color.clone(),
                    b = new THREE.Color(c),
                    from = liq.material.opacity,
                    to = opacity === undefined ? thick(c) : opacity;
                return Stage.tween(sec, (k) => {
                    liq.material.color.lerpColors(a, b, k);
                    liq.material.opacity = lerp(from, to, k);
                });
            }
            function heat(height, text) {
                mercury.scale.y = height;
                if (reading) {
                    thermo.remove(reading);
                    free(reading);
                }
                reading = tag(text, 0.3);
                reading.position.set(0.5, 1.95, 0);
                thermo.add(reading);
            }
            function clean() {
                amounts = null;
                parts = [];
                fill(0);
                [sed, heap, ribbon, drops, splint, thermo, glow].forEach((o) => {
                    o.visible = false;
                });
                ribbon.scale.setScalar(1);
                ribbon.material.color.set('#c9ced2');
                ribbon.material.metalness = 0.85;
                glow.scale.setScalar(0.001);
                glow.position.y = 0.8;
                lamp.intensity = 0;
                heat(0.62, N(25) + ' °C');
                particles(0);
                molOn = mol.visible = false;
                main.visible = true;
                $('back').hidden = true;
            }

            /* Gas dots, bubbles, falling solid and the coat on the ribbon, all drawn in one go. */
            const rnd = (a, b) => a + Math.random() * (b - a);
            function add(n, type, color, { y = [0.1, 0.3], size: s = [0.018, 0.035], over = 0, spread = 1 } = {}) {
                const c = new THREE.Color(color);
                for (let i = 0; i < n; i++) {
                    const a = rnd(0, 6.28),
                        r = W.r * 0.82 * Math.sqrt(Math.random()) * spread;
                    parts.push({
                        type,
                        c,
                        x: r * Math.cos(a),
                        z: r * Math.sin(a),
                        y: rnd(y[0], y[1]),
                        vx: rnd(-0.25, 0.25),
                        vy: rnd(-0.25, 0.25),
                        vz: rnd(-0.25, 0.25),
                        s: rnd(s[0], s[1]),
                        wait: rnd(0, over),
                    });
                }
            }
            const ghost = new THREE.Object3D();
            function particles(dt) {
                let n = 0;
                parts = parts.filter((p) => {
                    if (p.wait > 0) {
                        p.wait -= dt;
                        return true;
                    }
                    if (p.type === 'gas') {
                        p.x += p.vx * dt * 1.6;
                        p.y += p.vy * dt * 1.6;
                        p.z += p.vz * dt * 1.6;
                        if (Math.hypot(p.x, p.z) > W.r - 0.08) {
                            p.vx = -p.x * 0.4 + rnd(-0.1, 0.1);
                            p.vz = -p.z * 0.4 + rnd(-0.1, 0.1);
                        }
                        if (p.y < level + 0.12) p.vy = Math.abs(p.vy) + 0.02;
                        if (p.y > W.h - 0.1) p.vy = -Math.abs(p.vy);
                    }
                    if (p.type === 'bubble') {
                        p.y += (p.y < level ? 0.75 : 0.5) * dt * (0.7 + p.s * 12);
                        p.x += Math.sin(p.y * 14 + p.s * 900) * dt * 0.12;
                        if (p.y > 2.5) return false;
                    }
                    if (p.type === 'solid') {
                        p.y -= dt * (0.12 + p.s * 5);
                        p.x += p.vx * dt * 0.25;
                        p.z += p.vz * dt * 0.25;
                        if (p.y < 0.08) return false;
                    }
                    if (n < 320) {
                        const small = p.type === 'bubble' && p.y > level ? Math.max(0, 1 - (p.y - level) / 1.3) : 1;
                        ghost.position.set(p.x, p.y, p.z);
                        ghost.scale.setScalar(p.s * small);
                        ghost.updateMatrix();
                        pool.setMatrixAt(n, ghost.matrix);
                        pool.setColorAt(n, p.c);
                        n++;
                    }
                    return true;
                });
                pool.count = n;
                pool.instanceMatrix.needsUpdate = true;
                pool.instanceColor.needsUpdate = true;
            }
            self.tick = (dt) => {
                if (molOn) return atoms(dt);
                const n = parts.length;
                if (n) particles(dt);
                if (splint.visible) flame.scale.set(1, 1 + 0.15 * Math.sin(Date.now() / 60), 1);
                return n > 0 && parts.some((p) => p.type !== 'stay' || p.wait > 0);
            };

            // The wall board follows the experiment and ends with the balanced equation.
            function chalk(text) {
                const ink = { sub: true, ink: '#fffdf6', bg: '#123a2e', width: 1280 };
                let px = 92,
                    p = paint(text, Object.assign({ size: px }, ink));
                while (p.map.image.width > 1280 && px > 30) {
                    p.map.dispose();
                    px -= 6;
                    p = paint(text, Object.assign({ size: px }, ink));
                }
                if (board.material.map) board.material.map.dispose();
                board.material.map = picture(1280, 224, (g) => {
                    g.fillStyle = '#123a2e';
                    g.fillRect(0, 0, 1280, 224);
                    g.drawImage(p.map.image, 0, (224 - p.map.image.height) / 2);
                });
                p.map.dispose();
                board.material.needsUpdate = true;
                Stage.draw();
            }

            const move = (b, to) => {
                const a = b.position.clone(),
                    z = b.rotation.z;
                return Stage.tween(0.55, (k) => {
                    b.position.lerpVectors(a, to, k);
                    b.position.y += Math.sin(k * 3.14) * 0.35;
                    b.rotation.z = lerp(z, 0, k);
                });
            };
            self.pick = (id) => {
                if (molOn || phase === 'run' || phase === 'guess') return;
                if (phase === 'done' || phase === 'before') reset(true);
                const i = sel.indexOf(id);
                if (i >= 0) {
                    sel[i] = null;
                    move(bottles[id], bottles[id].home);
                } else {
                    let k = !sel[0] ? 0 : !sel[1] ? 1 : -1;
                    if (k < 0) {
                        move(bottles[sel[1]], bottles[sel[1]].home);
                        k = 1;
                    }
                    sel[k] = id;
                    move(bottles[id], V(FRONT[k], 0, W.z));
                }
                phase = sel[0] && sel[1] ? 'ready' : 'pick';
                panel(true);
            };
            function reset(quiet) {
                if (molOn) {
                    free(mol);
                    Stage.look(VIEW);
                }
                Stage.stop();
                clean();
                keys().forEach((id) => {
                    bottles[id].position.copy(bottles[id].home);
                    bottles[id].rotation.z = 0;
                    bottles[id].cap.visible = true;
                });
                sel = [];
                phase = 'pick';
                guess = told = null;
                replaying = false;
                if (!quiet) panel();
                Stage.draw();
            }

            async function pour(id, k, share) {
                const c = SUB[id].look,
                    b = bottles[id],
                    s = FRONT[k] < 0 ? -1 : 1,
                    from = V(FRONT[k], 0, W.z),
                    at = V(s * 0.98, 2.3, W.z),
                    tilt = s * 1.95;
                const tip = (t) => {
                    b.rotation.z = tilt * lerp(0.7, 1, Math.min(1, t));
                };
                b.cap.visible = false;
                await Stage.tween(0.7, (t) => {
                    b.position.lerpVectors(from, at, t);
                    b.rotation.z = tilt * Math.max(0, t * 2 - 1) * 0.7;
                });
                if (c.kind === 'liquid') await stream(c, s, share, tip);
                else if (c.kind === 'solid') {
                    const o = c.metal ? ribbon : heap,
                        y = c.metal ? 0 : 0.045;
                    o.visible = true;
                    o.scale.setScalar(1);
                    if (!c.metal) o.scale.y = 0.45;
                    await Stage.tween(0.7, (t) => {
                        tip(t);
                        o.position.y = lerp(1.7, y, t * t);
                    });
                } else if (level > 0.02) {
                    add(60, 'bubble', c.color, { over: 2, size: [0.02, 0.04] });
                    await Stage.tween(2.4, (t) => tip(t * 4));
                } else {
                    add(46, 'gas', c.color, { y: [0.5, 1.6], over: 1, size: [0.026, 0.034] });
                    await Stage.tween(1.2, (t) => tip(t * 4));
                }
                const a = b.position.clone(),
                    z = b.rotation.z;
                Stage.tween(0.6, (t) => {
                    b.position.lerpVectors(a, from, t);
                    b.rotation.z = lerp(z, 0, t);
                }).then(() => {
                    b.cap.visible = true;
                });
            }
            async function stream(c, s, share, tip) {
                const jet = mesh(cyl(0.035, 0.025, 1, 10), Mat.liquid(c.color, Math.max(0.6, thick(c.color)))),
                    start = level,
                    first = level < 0.02;
                main.add(jet);
                if (first) tint(c.color);
                const old = liq.material.color.clone(),
                    both = old.clone().lerp(new THREE.Color(c.color), 0.5),
                    opacity = liq.material.opacity;
                thermo.visible = true;
                await Stage.tween(1.3, (e, t) => {
                    const top = 1.98;
                    tip(t * 4);
                    fill(start + share * t);
                    jet.visible = t < 0.97;
                    jet.scale.y = top - 0.05 - level;
                    jet.position.set(s * 0.2, (top + 0.05 + level) / 2, W.z);
                    if (first) return;
                    liq.material.color.lerpColors(old, both, t);
                    liq.material.opacity = lerp(opacity, (opacity + thick(c.color)) / 2, t);
                });
                main.remove(jet);
                free(jet);
            }
            async function run() {
                phase = 'run';
                panel();
                hint(L('Pouring…', 'ঢালা হচ্ছে…'));
                const mix = out(),
                    rank = { liquid: 0, solid: 1, gas: 2 },
                    kind = (id) => SUB[id].look.kind;
                const order = sel.slice().sort((a, b) => rank[kind(a)] - rank[kind(b)]),
                    share = order.filter((id) => kind(id) === 'liquid').length > 1 ? 0.52 : 0.85;
                for (const id of order) {
                    await pour(id, sel.indexOf(id), share);
                    await Stage.tween(0.25, () => {});
                }
                if (mix.look.flame) {
                    phase = 'before';
                    panel();
                    return;
                }
                await react(mix.look);
                finish();
            }
            function finish() {
                phase = 'done';
                if (!replaying) tried();
                panel();
            }
            async function react(x) {
                const jobs = [],
                    end = x.color || '#' + liq.material.color.getHexString();
                hint(
                    x.result === 'react'
                        ? L('Watch the beaker', 'বিকারের দিকে তাকাও')
                        : L('Waiting for a change…', 'পরিবর্তন হয় কি না দেখি…'),
                );
                if (x.ppt) {
                    add(150, 'solid', x.ppt, { y: [level * 0.35, level], over: 2.2, size: [0.018, 0.04] });
                    jobs.push(settle(x, end));
                } else if (level > 0.02 && x.color) jobs.push(fade(x.coat ? 3 : 1.6, end));
                if (x.gas)
                    add(x.ppt ? 70 : 170, 'bubble', '#ffffff', {
                        over: 3.6,
                        y: [0.08, 0.3],
                        size: [0.016, 0.042],
                        spread: 0.7,
                    });
                if (x.dissolve)
                    [heap, ribbon].forEach((o) => {
                        if (!o.visible) return;
                        const y = o.scale.y;
                        jobs.push(
                            Stage.tween(x.result === 'react' ? 3.4 : 2.2, (k) => {
                                o.scale.set(1 - 0.75 * k, y * (1 - k) + 0.001, 1 - 0.75 * k);
                                if (k === 1) o.visible = false;
                            }),
                        );
                    });
                if (x.coat) jobs.push(coat(x.coat));
                if (x.heat || x.warm) {
                    const from = mercury.scale.y,
                        to = x.heat ? 1.15 : 0.95;
                    jobs.push(
                        Stage.tween(2.4, (k) => {
                            mercury.scale.y = lerp(from, to, k);
                        }).then(() => heat(to, x.heat ? N(25 + x.heat) + ' °C' : L('Warmer', 'গরম'))),
                    );
                }
                jobs.push(Stage.tween(x.result === 'react' ? 3.2 : 1.6, () => {}));
                await Promise.all(jobs);
            }
            async function settle(x, end) {
                await fade(0.9, x.ppt, 0.93);
                if (x.clears) {
                    await Stage.tween(0.8, () => {});
                    parts = [];
                    return fade(2.4, x.color || '#e8eef2');
                }
                sed.visible = true;
                sed.material.color.set(x.ppt);
                Stage.tween(3, (k) => {
                    sed.scale.y = 0.02 + 0.2 * k;
                    sed.position.y = 0.05 + sed.scale.y / 2;
                });
                return fade(2.4, end);
            }
            function coat(color) {
                const a = ribbon.material.color.clone(),
                    c = new THREE.Color(color);
                for (let i = 0; i < 110; i++) {
                    const u = Math.random(),
                        t = u * 2.2 * 6.283;
                    parts.push({
                        type: 'stay',
                        c,
                        x: rnd(0.27, 0.34) * Math.cos(t),
                        y: 0.08 + 0.4 * u + rnd(0, 0.07),
                        z: rnd(0.27, 0.34) * Math.sin(t),
                        s: rnd(0.014, 0.034),
                        wait: rnd(0.3, 2.8),
                    });
                }
                return Stage.tween(3, (k) => {
                    ribbon.material.color.lerpColors(a, c, k);
                    ribbon.material.metalness = lerp(0.85, 0.2, k);
                });
            }
            async function burn() {
                const x = out().look,
                    a = V(3.2, 2.4, 0.6),
                    b = V(0.15, 1.72, 0);
                phase = 'run';
                panel();
                hint(L('Lighting it…', 'আগুন ধরানো হচ্ছে…'));
                splint.visible = true;
                await Stage.tween(1.1, (k) => {
                    splint.position.lerpVectors(a, b, k);
                });
                glow.visible = true;
                if (x.wet) {
                    parts.forEach((q) => {
                        q.vx *= 6;
                        q.vz *= 6;
                    });
                    await Stage.tween(0.7, (e, k) => {
                        const f = Math.sin(Math.min(1, k * 1.15) * 3.14);
                        glow.scale.setScalar(0.01 + 6.5 * f);
                        lamp.intensity = 16 * f;
                        if (k > 0.4) parts = [];
                    });
                    particles(0);
                    glow.visible = false;
                    lamp.intensity = 0;
                    Stage.tween(0.4, (k) => {
                        splint.position.lerpVectors(b, a, k);
                    }).then(() => {
                        splint.visible = false;
                    });
                    drops.visible = true;
                    await Stage.tween(1.8, (k) => {
                        drops.children.forEach((d, i) => d.scale.setScalar(0.001 + (0.6 + (i % 4) * 0.35) * k));
                    });
                } else {
                    heap.visible = true;
                    heap.material.color.set(x.ash);
                    await Stage.tween(4.2, (e, k) => {
                        const f = Math.min(1, k * 6, (1 - k) * 5) * (0.9 + 0.1 * Math.sin(k * 160));
                        glow.position.y = lerp(0.55, 0.2, k);
                        glow.scale.setScalar(0.01 + 4.6 * f);
                        lamp.intensity = 20 * f;
                        ribbon.scale.y = Math.max(0.001, 1 - k);
                        heap.scale.set(k + 0.001, 0.4 * k + 0.001, k + 0.001);
                        if (k > 0.15) splint.visible = false;
                        if (parts.length > 46 * (1 - k)) parts.pop();
                    });
                    ribbon.visible = glow.visible = false;
                    lamp.intensity = 0;
                    parts = parts.slice(0, 6);
                }
                finish();
            }

            /* Molecules, drawn from the real atom counts. */
            let balls = [],
                bonds = [];
            const ATOM = { H: ['#ffffff', 0.3], O: ['#e0382c', 0.46] };
            function molecules() {
                molOn = !molOn;
                main.visible = !molOn;
                mol.visible = molOn;
                molTime = 0;
                balls = [];
                bonds = [];
                if (!molOn) {
                    free(mol);
                    Stage.look(VIEW);
                    return panel(true);
                }
                const water = (x, y, a) => [
                    [x, y],
                    [x + 0.62 * Math.cos(a), y + 0.62 * Math.sin(a)],
                    [x + 0.62 * Math.cos(a + 1.824), y + 0.62 * Math.sin(a + 1.824)],
                ];
                const atom = (e, from, to) => {
                    const m = mesh(ball(ATOM[e][1], 26), Mat.solid(ATOM[e][0], 0.28));
                    mol.add(m);
                    balls.push({ m, a: V(from[0], from[1], 0), b: to && V(to[0], to[1], 0) });
                };
                const bond = (i, j, when) => {
                    const m = mesh(cyl(0.09, 0.09, 1, 12), Mat.solid('#dfe5e2', 0.4));
                    mol.add(m);
                    bonds.push({ m, i, j, when });
                };
                if (out().look.molecules === 'burn') {
                    const w1 = water(-1.5, 1.1, -2.48),
                        w2 = water(1.5, 1.1, -2.48);
                    atom('O', [-0.35, 1], w1[0]);
                    atom('O', [0.35, 1], w2[0]);
                    atom('H', [-2.3, 1.7], w1[1]);
                    atom('H', [-2.3, 1.1], w1[2]);
                    atom('H', [2.3, 1], w2[1]);
                    atom('H', [2.3, 0.4], w2[2]);
                    [
                        [0, 1],
                        [2, 3],
                        [4, 5],
                    ].forEach((x) => bond(x[0], x[1], 'before'));
                    [
                        [0, 2],
                        [0, 3],
                        [1, 4],
                        [1, 5],
                    ].forEach((x) => bond(x[0], x[1], 'after'));
                } else {
                    [
                        [-1.6, 1.7],
                        [1.5, 0.3],
                    ].forEach((c) => {
                        const n = balls.length,
                            w = water(c[0], c[1], -2.48);
                        atom('O', w[0]);
                        atom('H', w[1]);
                        atom('H', w[2]);
                        bond(n, n + 1);
                        bond(n, n + 2);
                        balls.slice(n).forEach((q) => (q.centre = c));
                    });
                    [
                        [-1.4, 0.2],
                        [1.4, 1.7],
                    ].forEach((c) => {
                        const n = balls.length;
                        atom('O', [c[0] - 0.35, c[1]]);
                        atom('O', [c[0] + 0.35, c[1]]);
                        bond(n, n + 1);
                        balls.slice(n).forEach((q) => (q.centre = c));
                    });
                }
                Stage.look({ th: 0.25, ph: 1.4, r: 7.4, tx: 0, ty: 1, tz: 0, wide: 1.25, hi: 1.9, lo: 0.5 });
                panel(true);
            }
            const UP = V(0, 1, 0),
                way = V(0, 0, 0);
            function atoms(dt) {
                molTime += dt;
                const burns = out().look.molecules === 'burn',
                    t = molTime % 8;
                const ease = (x) => {
                    x = Math.min(1, Math.max(0, x));
                    return x * x * (3 - 2 * x);
                };
                const near = ease((t - 1) / 1.2),
                    go = ease((t - 2.4) / 1.6);
                balls.forEach((q, i) => {
                    const at = q.m.position;
                    if (burns) {
                        at.lerpVectors(q.a, V(q.a.x * 0.55, 1 + (q.a.y - 1) * 0.8, 0), near);
                        at.lerp(q.b, go);
                        at.x += Math.sin(molTime * 40 + i) * (t < 2.4 ? near * 0.05 : 0);
                        at.z = Math.sin(molTime * 1.3 + i) * 0.06;
                        return;
                    }
                    const c = q.centre,
                        k = c[0] * 1.3 + c[1],
                        swing = Math.sin(molTime * 0.9 + k),
                        a = Math.sin(molTime * 0.7 + k) * 0.7,
                        x = q.a.x - c[0],
                        y = q.a.y - c[1];
                    at.set(
                        c[0] * (1 - (0.32 * (1 + swing)) / 2) + x * Math.cos(a) - y * Math.sin(a),
                        1 + (c[1] - 1) * (1 + 0.15 * swing) + x * Math.sin(a) + y * Math.cos(a),
                        Math.cos(molTime * 0.8 + k) * 0.4,
                    );
                });
                bonds.forEach((k) => {
                    const a = balls[k.i].m.position,
                        b = balls[k.j].m.position,
                        length = way.subVectors(b, a).length();
                    k.m.visible = !k.when || (k.when === 'before' ? t < 2.5 : t > 3.8);
                    k.m.position.addVectors(a, b).multiplyScalar(0.5);
                    k.m.scale.y = length;
                    k.m.quaternion.setFromUnitVectors(UP, way.normalize());
                });
                if (!burns) hint(L('They bump and move on. No bond breaks.', 'ধাক্কা খেয়ে সরে যায়। কোনো বন্ধন ভাঙে না।'));
                else if (t < 2.4) hint(L('Two H₂ molecules meet one O₂ molecule', 'দুটি H₂ অণু ও একটি O₂ অণু কাছে আসে'));
                else if (t < 3.8) hint(L('Old bonds break', 'পুরোনো বন্ধন ভাঙে'));
                else hint(L('Two H₂O molecules form', 'দুটি H₂O অণু তৈরি হয়'));
                return true;
            }

            const name = (id) => P(SUB[id].texts.name);
            const HINT = {
                pick: L('Tap a bottle. Drag to turn, pinch to zoom.', 'বোতলে চাপ দাও। ঘোরাতে টানো, বড় করতে দুই আঙুলে টানো।'),
                ready: L('Ready to mix', 'মেশানোর জন্য প্রস্তুত'),
                guess: L('What will happen?', 'কী হবে?'),
                before: L('They are mixed. Now bring a flame.', 'মেশানো হয়েছে। এবার আগুন ধরাও।'),
                done: '',
            };
            const safety = () =>
                '<p class="plab-warn">' +
                L(
                    'This is a simulation. Do not try these at home. Mix real chemicals only in a school lab with your teacher.',
                    'এটি একটি সিমুলেশন। বাসায় এগুলো করবে না। আসল রাসায়নিক শুধু স্কুলের ল্যাবে শিক্ষকের সঙ্গে মেশাবে।',
                ) +
                '</p>';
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

            const panel = (self.panel = (keep) => {
                const mix = out(),
                    f = [0, 1].map((i) => (sel[i] ? SUB[sel[i]].formula : '?')).join(' + ');
                if (phase !== 'done') chalk(f + ' → ?');
                else chalk(mix.formula ? mix.formula.replace('->', '→') : f + ' → ' + L('no reaction', 'বিক্রিয়া নেই'));
                $('back').hidden = !molOn;
                $('back').textContent = L('Back to the bench', 'টেবিলে ফিরে যাও');
                $('back').onclick = molecules;
                if (!molOn && phase !== 'run') hint(HINT[phase]);
                const both = sel[0] && sel[1] ? name(sel[0]) + ' + ' + name(sel[1]) : '';
                if (phase === 'guess') guessing(both);
                else if (phase === 'done' || phase === 'before') result(mix, both, keep);
                else choosing(mix, both, keep);
            });
            function guessing(both) {
                show(
                    title(L('What will you see?', 'কী দেখা যাবে?'), both) +
                        choices(guess.list.map((k) => SEE[k])) +
                        '<div class="plab-row">' +
                        button('again', 'ghost', L('Skip', 'বাদ দাও')) +
                        '</div>' +
                        safety(),
                );
                answer((i) => {
                    told = guess.list[i] === guess.right;
                    mark(told);
                    void run();
                });
                on('again', () => reset());
            }
            /* How much of each: every amount follows from the equation and the atomic masses. */
            const MASS = {
                    H: 1,
                    C: 12,
                    N: 14,
                    O: 16,
                    Na: 23,
                    Mg: 24.3,
                    S: 32,
                    Cl: 35.5,
                    K: 39,
                    Mn: 55,
                    Fe: 56,
                    Cu: 63.5,
                    Ag: 108,
                },
                GAS = 24.8;
            let amounts = null;
            function molar(f) {
                let i = 0;
                const group = () => {
                    let sum = 0;
                    while (i < f.length && f[i] !== ')' && f[i] !== ']') {
                        let one;
                        if (f[i] === '(' || f[i] === '[') {
                            i++;
                            one = group();
                            i++;
                        } else {
                            const e = /^[A-Z][a-z]?/.exec(f.slice(i));
                            if (!e || !MASS[e[0]]) return NaN;
                            one = MASS[e[0]];
                            i += e[0].length;
                        }
                        const n = /^\d*/.exec(f.slice(i))[0];
                        i += n.length;
                        sum += one * Number(n || 1);
                    }
                    return sum;
                };
                return group();
            }
            const side = (text) =>
                text.split(' + ').map((t) => {
                    const m = /^(\d*)([^↑↓]+)([↑↓]?)$/.exec(t.trim());
                    return { n: Number(m[1] || 1), f: m[2], state: m[3], M: molar(m[2]) };
                });
            // Only for a reaction between just these two that runs to its end. A mixture where the product dissolves again
            // depends on more than its equation, so it gets no amounts.
            function recipe(mix) {
                if (!mix.formula || mix.look.result !== 'react' || mix.look.clears) return null;
                const two = mix.formula.split('->'),
                    from = side(two[0]),
                    to = side(two[1]);
                const mine = sel.map((id) => from.filter((x) => x.f === SUB[id].formula)[0]);
                if (from.length !== 2 || !mine[0] || !mine[1] || from.concat(to).some((x) => !(x.M > 0))) return null;
                return { from: mine, to };
            }
            const UNIT = {
                liquid: [' cm³', 10, 100, 5, 50],
                solid: [' g', 0.5, 10, 0.5, 2],
                gas: [' cm³', 50, 1000, 50, 500],
            };
            const kindAt = (i) => SUB[sel[i]].look.kind;
            // Moles in the amount on slider i: solutions hold 1 mol in each dm³, and 1 mol of gas is 24.8 dm³ at 25 °C.
            const moles = (i, M) =>
                kindAt(i) === 'solid' ? amounts[i] / M : amounts[i] / 1000 / (kindAt(i) === 'gas' ? GAS : 1);
            function work(r) {
                const n = r.from.map((x, i) => moles(i, x.M)),
                    runs = Math.min(n[0] / r.from[0].n, n[1] / r.from[1].n);
                const rows = r.from
                    .map((x, i) => ({ f: x.f, a: n[i] * x.M, b: Math.max(0, n[i] - runs * x.n) * x.M }))
                    .concat(
                        r.to.map((x) => ({
                            f: x.f,
                            a: 0,
                            b: runs * x.n * x.M,
                            gas: x.state === '↑' ? runs * x.n * GAS * 1000 : 0,
                        })),
                    );
                const spare = Math.abs(n[0] / r.from[0].n - n[1] / r.from[1].n) > 1e-9;
                return { rows, runs, first: spare ? (n[0] / r.from[0].n < n[1] / r.from[1].n ? 0 : 1) : -1 };
            }
            // Added up in another order, equal totals can differ in the last bit, so that bit goes first.
            const mass = (g) => fixed(Number(g.toFixed(9)) + 1e-9, g && g < 0.1 ? 3 : 2);
            function amountsHtml(r) {
                const w = work(r),
                    sum = (k) => w.rows.reduce((t, x) => t + x[k], 0),
                    gas = w.rows.filter((x) => x.gas)[0],
                    x = out().look;
                let html =
                    '<div class="plab-table"><table><thead><tr><th></th><th>' +
                    L('Before (g)', 'আগে (g)') +
                    '</th><th>' +
                    L('After (g)', 'পরে (g)') +
                    '</th></tr></thead><tbody>' +
                    w.rows
                        .map(
                            (t) =>
                                '<tr><td>' +
                                formula(t.f) +
                                '</td><td>' +
                                mass(t.a) +
                                '</td><td>' +
                                mass(t.b) +
                                '</td></tr>',
                        )
                        .join('') +
                    '<tr><th>' +
                    L('Total', 'মোট') +
                    '</th><th>' +
                    mass(sum('a')) +
                    '</th><th>' +
                    mass(sum('b')) +
                    '</th></tr></tbody></table></div><p>' +
                    (w.first < 0
                        ? L('Both are used up together.', 'দুটিই একসঙ্গে শেষ হয়।')
                        : formula(r.from[w.first].f) +
                          L(
                              ' is used up first, so it decides how much forms: the limiting reactant.',
                              ' আগে শেষ হয়, তাই কতটুকু তৈরি হবে তা এটিই ঠিক করে: লিমিটিং বিক্রিয়ক।',
                          )) +
                    '</p>';
                if (gas)
                    html +=
                        '<p>' +
                        formula(gas.f) +
                        ': <b>' +
                        fixed(gas.gas, 0) +
                        ' cm³</b> ' +
                        L('at 25 °C', '২৫ °C-এ').replace(/25|২৫/, N(25)) +
                        '</p>';
                if (x.heat)
                    html +=
                        '<p>' +
                        L('Thermometer', 'থার্মোমিটার') +
                        ': <b>' +
                        fixed(25 + warmer(w), 1) +
                        ' °C</b> ' +
                        L('(it was 25.0 °C)', '(আগে ছিল 25.0 °C)').replace('25.0', N('25.0')) +
                        '</p>';
                return html;
            }
            // Strong acid with strong base gives out 57.3 kJ for each mole of water, which warms the whole solution.
            const warmer = (w) => (w.runs * 57300) / ((amounts[0] + amounts[1]) * 4.18);
            function amountsPanel(r) {
                return (
                    '<div class="plab-part"><h3>' +
                    L('Now change the amounts', 'এবার পরিমাণ বদলে দেখো') +
                    '</h3>' +
                    [0, 1]
                        .map((i) => {
                            const u = UNIT[kindAt(i)];
                            return slider(
                                'amount' + i,
                                formula(SUB[sel[i]].formula) +
                                    (kindAt(i) === 'liquid' ? ' <span class="mute">' + N(1) + ' mol/dm³</span>' : ''),
                                amounts[i],
                                u[1],
                                u[2],
                                u[3],
                                u[0],
                            );
                        })
                        .join('') +
                    '<div id="lab-amounts">' +
                    amountsHtml(r) +
                    '</div>' +
                    (kindAt(0) === 'liquid' || kindAt(1) === 'liquid'
                        ? '<p class="mute">' +
                          L(
                              'The water that the solutions are made with is not counted.',
                              'দ্রবণ তৈরির পানি এখানে ধরা হয়নি।',
                          ) +
                          '</p>'
                        : '') +
                    '</div>'
                );
            }
            function amountsWire(r) {
                [0, 1].forEach((i) =>
                    slide('amount' + i, UNIT[kindAt(i)][0], (v) => {
                        amounts[i] = v;
                        $('amounts').innerHTML = amountsHtml(r);
                        const w = work(r),
                            solid = w.rows.filter((t, k) => k > 1 && r.to[k - 2].state === '↓')[0];
                        // The picture follows: more solid lies deeper, and the thermometer moves.
                        if (sed.visible && solid) {
                            sed.scale.y = 0.02 + Math.min(0.5, solid.b * 0.05);
                            sed.position.y = 0.05 + sed.scale.y / 2;
                        }
                        if (out().look.heat) heat(0.62 + warmer(w) * 0.076, fixed(25 + warmer(w), 1) + ' °C');
                        Stage.draw();
                    }),
                );
            }
            function result(mix, both, keep) {
                const done = phase === 'done',
                    x = mix.look,
                    say = mix.texts,
                    plan = done && recipe(mix);
                if (plan && !amounts) amounts = [0, 1].map((i) => UNIT[kindAt(i)][4]);
                const big = !done
                    ? L('Nothing yet', 'এখনও কিছু হয়নি')
                    : {
                          react: L('They react', 'বিক্রিয়া হয়েছে'),
                          none: L('No reaction', 'বিক্রিয়া হয় না'),
                          slow: L('Too slow to see', 'খুব ধীর, চোখে পড়ে না'),
                      }[x.result];
                let html = done && told !== null ? verdict(told) : '';
                html +=
                    '<div class="plab-res ' +
                    (done ? x.result : 'none') +
                    '"><span class="mute">' +
                    both +
                    '</span><b class="big">' +
                    big +
                    '</b>';
                if (done && mix.formula) html += '<div class="plab-eq">' + formula(mix.formula) + '</div>';
                if (done && say.type) html += '<span>' + P(say.type) + '</span>';
                html += '<p>' + P(done ? say.see : say.before) + '</p></div>';
                if (done && x.molecules && !molOn)
                    html += button('molecules', 'sun', L('See the molecules', 'অণুগুলো দেখো'));
                if (done)
                    html +=
                        '<div><h3>' +
                        (x.result === 'react' ? L('Why it happens', 'কেন হয়') : L('Why', 'কারণ')) +
                        '</h3><p>' +
                        P(say.why) +
                        '</p></div>';
                if (plan) html += amountsPanel(plan);
                if (say.danger) html += '<p class="plab-warn">' + P(say.danger) + '</p>';
                html += '<div class="plab-row">';
                if (!done) html += button('fire', 'fire', L('Bring a flame', 'আগুন ধরাও'));
                if (done && adm) html += button('next', 'go', L('Next question', 'পরের প্রশ্ন'), !mayTry());
                html += button('again', done && !adm ? 'go' : 'ghost', L('Mix something else', 'অন্য কিছু মেশাও'));
                if (done && !adm) html += button('replay', 'ghost', L('Watch again', 'আবার দেখো'));
                html += '</div>' + (done ? used() : '');
                if (sel.some((id) => SUB[id].look.kind === 'gas'))
                    html +=
                        '<p class="mute">' +
                        L(
                            'Gases are really invisible. The dots only show where they are.',
                            'গ্যাস আসলে দেখা যায় না। বিন্দুগুলো শুধু বোঝানোর জন্য।',
                        ) +
                        '</p>';
                show(html + (say.danger ? '' : safety()), keep);
                if (plan) amountsWire(plan);
                on('molecules', molecules);
                on('fire', burn);
                on('next', surprise);
                on('again', () => reset());
                // Watching the same pair again is not another practice.
                on('replay', () => start(sel, true));
            }
            function choosing(mix, both, keep) {
                const busy = phase === 'run',
                    off = busy ? ' disabled' : '',
                    known = !both || mix;
                const ideas = Object.keys(MIX).filter((k) => MIX[k].featured);
                let html = title(
                    L('What happens if you mix…', 'মেশালে কী হয়…'),
                    !known
                        ? L(
                              'This mixture is not ready yet. Pick another one.',
                              'এই মিশ্রণটি এখনো তৈরি হয়নি। অন্যটি বেছে নাও।',
                          )
                        : both || L('Pick two, here or on the shelf.', 'এখান থেকে বা তাক থেকে দুটি বেছে নাও।'),
                );
                html +=
                    '<div class="plab-row">' +
                    button(
                        'mix',
                        'go',
                        busy
                            ? L('Mixing…', 'মেশানো হচ্ছে…')
                            : adm
                              ? L('Guess, then mix', 'আগে অনুমান করো')
                              : L('Mix them', 'মেশাও'),
                        phase !== 'ready' || !mix || !mayTry(),
                    ) +
                    button('again', 'ghost', L('Clear', 'মুছে ফেলো')) +
                    '</div>' +
                    (busy ? '' : used());
                if (adm && !busy)
                    html += button('next', 'sun', L('Give me a random pair', 'এলোমেলো একটি জোড়া দাও'), !mayTry());
                html +=
                    '<div class="plab-chips two">' +
                    keys()
                        .map(
                            (id) =>
                                '<button type="button" data-id="' +
                                id +
                                '" aria-pressed="' +
                                (sel.indexOf(id) >= 0) +
                                '"' +
                                off +
                                '><span class="plab-dot" style="background:' +
                                esc(SUB[id].look.color) +
                                '"></span><span><b>' +
                                formula(SUB[id].formula) +
                                '</b><br><span class="mute">' +
                                name(id) +
                                '</span></span></button>',
                        )
                        .join('') +
                    '</div>';
                if (ideas.length)
                    html +=
                        '<div><h3>' +
                        L('Try these', 'এগুলো করে দেখো') +
                        '</h3><div class="plab-chips">' +
                        ideas
                            .map(
                                (k) =>
                                    '<button type="button" data-try="' +
                                    k +
                                    '"' +
                                    (busy || !mayTry() ? ' disabled' : '') +
                                    '><span>' +
                                    k
                                        .split('+')
                                        .map((id) => formula(SUB[id].formula))
                                        .join(' + ') +
                                    '</span></button>',
                            )
                            .join('') +
                        '</div></div>';
                show(html + safety(), keep);
                each('[data-id]', (b) => {
                    b.onclick = () => {
                        self.pick(b.dataset.id);
                        const again = $('panel').querySelector('[data-id="' + b.dataset.id + '"]');
                        if (again) again.focus({ preventScroll: true });
                    };
                });
                each('[data-try]', (b) => {
                    b.onclick = () => start(b.dataset.try.split('+'));
                });
                on('mix', () => (adm ? ask() : run()));
                on('next', surprise);
                on('again', () => reset());
            }
            function start(pair, again) {
                const two = pair.slice();
                reset(true);
                replaying = !!again;
                sel = two;
                sel.forEach((id, i) => bottles[id].position.set(FRONT[i], 0, W.z));
                if (adm && !again) return ask();
                return run();
            }
            self.leave = () => {
                molOn = false;
                parts = [];
            };
            self.state = () => ({ phase, sel, level, parts: parts.length, guess, told });
            self.start = start;
            self.fire = burn;
            return self;
        })();

        const slider = (id, label, value, min, max, step, unit, off) =>
            '<label for="lab-' +
            id +
            '"><span>' +
            label +
            '<output id="lab-' +
            id +
            '-out">' +
            N(value) +
            unit +
            '</output></span><input type="range" id="lab-' +
            id +
            '" min="' +
            min +
            '" max="' +
            max +
            '" step="' +
            step +
            '" value="' +
            value +
            '"' +
            (off ? ' disabled' : '') +
            '></label>';
        const slide = (id, unit, f) => {
            if (!$(id)) return;
            $(id).oninput = (e) => {
                $(id + '-out').textContent = N(e.target.value) + unit;
                f(Number(e.target.value));
            };
        };
        const fixed = (x, digits) => N(x.toFixed(digits));

        /* ---------- Physics: a simple pendulum ---------- */
        scenes.pendulum = (() => {
            const self = { group: new THREE.Group() },
                SCALE = 2.7,
                TOP = 3.35,
                SWINGS = 5;
            const PLACE = {
                earth: [L('Earth', 'পৃথিবী'), 9.8],
                moon: [L('Moon', 'চাঁদ'), 1.62],
                mars: [L('Mars', 'মঙ্গল'), 3.71],
                x: [L('Planet X', 'গ্রহ X'), 6.4],
            };
            let arm,
                cord,
                bob,
                length = 1,
                degrees = hsc ? 4 : 20,
                place = adm ? 'x' : 'earth',
                angle = 0,
                speed = 0,
                going = false,
                time = 0,
                ends = [],
                rows = [],
                quiz = null;
            self.enter = () => {
                const g = self.group,
                    steel = Mat.solid('#8d989d', 0.3, 0.8);
                bench(g);
                g.add(
                    mesh(new THREE.BoxGeometry(1.5, 0.12, 0.9), Mat.solid('#20302a', 0.5), -1.1, 0.06, 0),
                    mesh(cyl(0.05, 0.05, 3.6, 16), steel, -1.1, 1.85, 0),
                    mesh(cyl(0.04, 0.04, 1.5, 14).rotateZ(1.5708), steel, -0.5, TOP + 0.06, 0),
                    shadow(1.1, -1.1, 0),
                );
                const map = picture(96, 1080, (q) => {
                    q.fillStyle = '#ffc542';
                    q.fillRect(0, 0, 96, 1080);
                    q.fillStyle = '#2c1e00';
                    q.font = '700 30px ' + family;
                    for (let i = 0; i <= 100; i += 2) {
                        const y = 10 + i * 10.6;
                        q.fillRect(0, y, i % 10 ? 18 : 34, 3);
                        if (i % 10 === 0 && i) q.fillText(N(i), 40, y + 10);
                    }
                });
                g.add(
                    mesh(
                        new THREE.PlaneGeometry(0.25, SCALE * 1.02),
                        new THREE.MeshStandardMaterial({ map, roughness: 0.6 }),
                        0.02,
                        TOP - SCALE * 0.51,
                        -0.35,
                    ),
                );
                arm = new THREE.Group();
                arm.position.set(0, TOP, 0);
                cord = mesh(cyl(0.012, 0.012, 1, 8).translate(0, -0.5, 0), Mat.solid('#fffdf6', 0.8));
                bob = mesh(ball(0.16, 30), Mat.solid('#e0483a', 0.18, 0.55));
                arm.add(cord, bob);
                g.add(arm);
                if (adm && !quiz) planet();
                rest();
                Stage.look({ th: 0.28, ph: 1.36, r: 8, tx: 0, ty: 1.75, tz: 0, wide: 1, hi: 1.52, lo: 0.5 });
                self.panel();
            };
            self.leave = () => {
                going = false;
            };
            function pose() {
                arm.rotation.z = angle;
                cord.scale.y = length * SCALE;
                bob.position.y = -length * SCALE;
                Stage.draw();
            }
            function rest() {
                going = false;
                angle = (degrees * Math.PI) / 180;
                speed = 0;
                time = 0;
                ends = [];
                pose();
            }
            self.tick = (dt) => {
                if (!going) return false;
                const g = PLACE[place][1],
                    n = Math.max(1, Math.ceil(dt / 0.001)),
                    h = dt / n;
                for (let i = 0; i < n && going; i++) {
                    const before = speed;
                    speed -= (g / length) * Math.sin(angle) * (h / 2);
                    angle += speed * h;
                    speed -= (g / length) * Math.sin(angle) * (h / 2);
                    time += h;
                    // A full swing ends each time the bob stops on the side it started from.
                    if (before > 0 && speed <= 0) {
                        ends.push(time - h + (h * before) / (before - speed));
                        if (ends.length === SWINGS) measured();
                    }
                }
                pose();
                if (going) live();
                else self.panel(true);
                return going;
            };
            function measured() {
                going = false;
                time = ends[SWINGS - 1];
                angle = (degrees * Math.PI) / 180;
                speed = 0;
                const T = time / SWINGS,
                    row = { length, T, g: (4 * Math.PI * Math.PI * length) / (T * T), place, degrees };
                rows = [row].concat(rows).slice(0, 5);
                if (place === 'x') pose4(row);
                tried();
            }
            // The wrong choices are what common mistakes give: T not squared, 4 left out, and length and time swapped.
            function pose4(row) {
                const k = Math.PI * Math.PI,
                    right = row.g,
                    T = row.T,
                    l = row.length;
                const wrong = [
                    (4 * k * l) / T,
                    (k * l) / (T * T),
                    (2 * k * l) / (T * T),
                    4 * k * T * T * l,
                    right * 1.5,
                ]
                    .filter((v, i, a) => Math.abs(v - right) > 0.3 && a.findIndex((w) => Math.abs(w - v) < 0.3) === i)
                    .slice(0, 3);
                quiz = { row, right, list: shuffle([right].concat(wrong)), told: null };
                row.hidden = true;
            }
            function planet() {
                PLACE.x[1] = Math.round((2 + Math.random() * 20) * 10) / 10;
                quiz = null;
                rows = rows.filter((x) => x.place !== 'x');
            }
            // The share of the energy that is kinetic. The rest is potential, measured from the lowest point.
            function kinetic() {
                const v = (length * speed * length * speed) / 2,
                    p = PLACE[place][1] * length * (1 - Math.cos(angle));
                return (100 * v) / (v + p || 1);
            }
            function live() {
                if (!$('time')) return;
                $('time').textContent = fixed(time, 2) + ' s';
                $('count').textContent = N(ends.length) + ' / ' + N(SWINGS);
                const k = kinetic();
                if (!$('kinetic')) return;
                $('kinetic').style.width = k + '%';
                $('potential').style.width = 100 - k + '%';
            }
            self.panel = (keep) => {
                const r = rows[0],
                    off = going ? ' disabled' : '';
                hint(going ? '' : L('Drag to turn the stand', 'স্ট্যান্ড ঘোরাতে টানো'));
                let html = title(
                    hsc
                        ? L('Find g with a pendulum', 'সরল দোলক দিয়ে g নির্ণয়')
                        : L('Swing a pendulum', 'সরল দোলকের দোলন'),
                    L(
                        'Set the length, let go, and time five full swings.',
                        'দৈর্ঘ্য ঠিক করো, ছেড়ে দাও, পাঁচটি পূর্ণ দোলনের সময় মাপো।',
                    ),
                );
                html += slider(
                    'length',
                    L('Length', 'কার্যকর দৈর্ঘ্য'),
                    Math.round(length * 100),
                    20,
                    100,
                    5,
                    ' cm',
                    going,
                );
                if (hsc)
                    html +=
                        slider('angle', L('Starting angle', 'শুরুর কোণ'), degrees, 4, 60, 4, '°', going) +
                        '<div class="plab-chips">' +
                        Object.keys(PLACE)
                            .filter((k) => k !== 'x' || adm)
                            .map(
                                (k) =>
                                    '<button type="button" data-g="' +
                                    k +
                                    '" aria-pressed="' +
                                    (k === place) +
                                    '"' +
                                    off +
                                    '>' +
                                    PLACE[k][0] +
                                    '</button>',
                            )
                            .join('') +
                        '</div>';
                html +=
                    '<div class="plab-row"><button type="button" class="go" id="lab-drop"' +
                    (going || mayTry() ? '' : ' disabled') +
                    '>' +
                    (going ? L('Stop', 'থামাও') : L('Let go', 'ছেড়ে দাও')) +
                    '</button></div>' +
                    (going ? '' : used()) +
                    '<div class="plab-nums"><div><b id="lab-time">' +
                    fixed(time, 2) +
                    ' s</b><span class="mute">' +
                    L('Stopwatch', 'থামাঘড়ি') +
                    '</span></div><div><b id="lab-count">' +
                    N(ends.length) +
                    ' / ' +
                    N(SWINGS) +
                    '</b><span class="mute">' +
                    L('Full swings', 'পূর্ণ দোলন') +
                    '</span></div></div>';
                if (!hsc) html += energy();
                if (r) html += finding(r) + table();
                show(html, keep === true || going);
                slide('length', ' cm', (v) => {
                    length = v / 100;
                    rest();
                    live();
                });
                slide('angle', '°', (v) => {
                    degrees = v;
                    rest();
                    live();
                });
                each('[data-g]', (b) => {
                    b.onclick = () => {
                        place = b.dataset.g;
                        if (place === 'x') {
                            degrees = 4;
                            planet();
                        }
                        rest();
                        self.panel(true);
                    };
                });
                answer((i) => {
                    quiz.told = quiz.list[i] === quiz.right;
                    quiz.row.hidden = false;
                    mark(quiz.told);
                    self.panel(true);
                });
                on('planet', () => {
                    planet();
                    rest();
                    self.panel();
                });
                on('drop', () => {
                    const start = !going;
                    rest();
                    going = start;
                    self.panel(true);
                });
            };
            function energy() {
                const k = kinetic(),
                    bar = (id, text, value) =>
                        '<div class="plab-bar"><span>' +
                        text +
                        '</span><i><u id="lab-' +
                        id +
                        '" style="width:' +
                        value +
                        '%"></u></i></div>';
                return (
                    '<div><h3>' +
                    L('Energy of the ball', 'বলের শক্তি') +
                    '</h3>' +
                    bar('kinetic', L('Kinetic', 'গতিশক্তি'), k) +
                    bar('potential', L('Potential', 'বিভবশক্তি'), 100 - k) +
                    '<p class="mute">' +
                    L(
                        'One grows as the other shrinks. The total stays the same.',
                        'একটি বাড়লে অন্যটি কমে। মোট শক্তি একই থাকে।',
                    ) +
                    '</p></div>'
                );
            }
            function finding(r) {
                const rule = '<div class="plab-res"><span>g = 4π²L ÷ T²</span><b class="big">g = ';
                if (r.place === 'x' && quiz) {
                    if (quiz.told === null)
                        return (
                            '<div><h3>' +
                            L('What is g on Planet X?', 'গ্রহ X-এ g কত?') +
                            '</h3><p class="mute">L = ' +
                            fixed(r.length, 2) +
                            ' m, T = ' +
                            fixed(r.T, 2) +
                            ' s</p></div>' +
                            choices(quiz.list.map((v) => fixed(v, 1) + ' m/s²'))
                        );
                    return (
                        verdict(quiz.told) +
                        rule +
                        fixed(quiz.right, 1) +
                        ' m/s²</b></div><button type="button" class="go" id="lab-planet">' +
                        L('Another planet', 'আরেকটি গ্রহ') +
                        '</button>'
                    );
                }
                if (!hsc)
                    return (
                        '<div class="plab-res"><b class="big">' +
                        L('One full swing takes', 'একটি পূর্ণ দোলনে সময় লাগে') +
                        ' ' +
                        fixed(r.T, 2) +
                        ' s</b><p>' +
                        L(
                            'Make the string shorter and try again. Does it swing faster?',
                            'সুতা ছোট করে আবার করো। দোলন কি দ্রুত হয়?',
                        ) +
                        '</p></div>'
                    );
                return (
                    rule +
                    fixed(r.g, 2) +
                    ' m/s²</b><p>' +
                    (r.degrees > 12
                        ? L(
                              'The angle is large, so this simple formula gives a value that is too small.',
                              'কোণ বড়, তাই এই সহজ সূত্রে g-এর মান কম আসে।',
                          )
                        : L(
                              'Change the length and try again. The time changes, but g stays the same.',
                              'দৈর্ঘ্য বদলে আবার করো। সময় বদলাবে, কিন্তু g একই থাকবে।',
                          )) +
                    '</p></div>'
                );
            }
            function table() {
                return (
                    '<table><thead><tr><th>L (cm)</th><th>T (s)</th>' +
                    (hsc ? '<th>g (m/s²)</th><th>' + L('Where', 'কোথায়') + '</th>' : '') +
                    '</tr></thead><tbody>' +
                    rows
                        .map(
                            (x) =>
                                '<tr><td>' +
                                N(Math.round(x.length * 100)) +
                                '</td><td>' +
                                fixed(x.T, 2) +
                                '</td>' +
                                (hsc
                                    ? '<td>' +
                                      (x.hidden ? '?' : fixed(x.g, 2)) +
                                      '</td><td>' +
                                      PLACE[x.place][0] +
                                      ' ' +
                                      N(x.degrees) +
                                      '°</td>'
                                    : '') +
                                '</tr>',
                        )
                        .join('') +
                    '</tbody></table>'
                );
            }
            self.state = () => ({ going, rows, quiz, place });
            return self;
        })();

        /* ---------- Biology: inside a plant cell ---------- */
        scenes['plant-cell'] = (() => {
            const self = { group: new THREE.Group() };
            let PART = {},
                sel = 'nucleus',
                shapes = {},
                quiz = null;
            const keys = () => Object.keys(PART);
            // A tray with rounded corners and no lid, so that you look straight into the cell.
            function tray(w, d, h, r, t, m) {
                const outline = (a, b, q, s) => {
                    s.moveTo(-a + q, -b);
                    s.lineTo(a - q, -b);
                    s.quadraticCurveTo(a, -b, a, -b + q);
                    s.lineTo(a, b - q);
                    s.quadraticCurveTo(a, b, a - q, b);
                    s.lineTo(-a + q, b);
                    s.quadraticCurveTo(-a, b, -a, b - q);
                    s.lineTo(-a, -b + q);
                    s.quadraticCurveTo(-a, -b, -a + q, -b);
                    return s;
                };
                const rim = outline(w, d, r, new THREE.Shape());
                rim.holes.push(outline(w - t, d - t, r - t * 0.6, new THREE.Path()));
                const g = new THREE.Group();
                g.add(
                    new THREE.Mesh(
                        new THREE.ExtrudeGeometry(rim, {
                            depth: h,
                            bevelEnabled: true,
                            bevelSize: 0.03,
                            bevelThickness: 0.03,
                            bevelSegments: 2,
                            curveSegments: 8,
                        }).rotateX(-1.5708),
                        m,
                    ),
                    new THREE.Mesh(
                        new THREE.ExtrudeGeometry(outline(w - 0.02, d - 0.02, r, new THREE.Shape()), {
                            depth: 0.08,
                            bevelEnabled: false,
                            curveSegments: 8,
                        }).rotateX(-1.5708),
                        m,
                    ),
                );
                return g;
            }
            self.enter = () => {
                PART = {};
                items().forEach((x) => {
                    PART[x.key] = x;
                });
                shapes = {};
                quiz = null;
                bench(self.group, -0.3);
                build();
                if (!PART[sel]) sel = keys()[0];
                Stage.look({ th: -0.12, ph: 0.72, r: 8.2, tx: 0, ty: 0.25, tz: 0.1, wide: 1.35, hi: 1.45, lo: 0.05 });
                shine();
                self.panel();
            };
            function build() {
                const g = new THREE.Group();
                self.group.add(g);
                // A part that is switched off stays in the picture but is neither named nor asked.
                const put = (k, o) => {
                    if (PART[k]) {
                        o.userData.pick = k;
                        (shapes[k] = shapes[k] || []).push(o);
                    }
                    g.add(o);
                };
                put('cell-wall', tray(2.5, 1.7, 1.05, 0.45, 0.16, Mat.solid('#7fb83e', 0.6)));
                const membrane = tray(2.32, 1.52, 0.98, 0.38, 0.06, Mat.solid('#f2d477', 0.5));
                membrane.position.y = 0.06;
                put('cell-membrane', membrane);
                g.add(mesh(new THREE.BoxGeometry(4.35, 0.16, 2.75), Mat.solid('#d6ecb0', 0.5), 0, 0.2, 0));
                const vacuole = mesh(ball(1, 36), Mat.liquid('#5cb8e8', 0.62), 0.55, 0.55, 0.28);
                vacuole.scale.set(1.12, 0.5, 0.78);
                put('vacuole', vacuole);

                const shell = Mat.solid('#8a5bd0', 0.45),
                    nucleus = new THREE.Group();
                shell.side = THREE.DoubleSide;
                nucleus.position.set(-1.35, 0.72, -0.45);
                nucleus.add(
                    mesh(new THREE.SphereGeometry(0.62, 36, 22, 0, 6.2832, 0.85, 2.3), shell),
                    mesh(ball(0.55, 28).scale(1, 0.72, 1), Mat.solid('#c3a3f0', 0.6), 0, -0.06, 0),
                );
                put('nucleus', nucleus);
                put(
                    PART.nucleolus ? 'nucleolus' : 'nucleus',
                    mesh(ball(0.2), Mat.solid('#4a2491', 0.4), -1.27, 1.06, -0.4),
                );

                [
                    [-0.3, -1.05, 0.3],
                    [0.75, -1.05, -0.2],
                    [1.75, -0.85, 0.5],
                    [-1.7, 0.95, 0.4],
                    [-0.75, 1.15, -0.1],
                    [1.95, 0.75, 1.4],
                ].forEach((p) => {
                    const c = new THREE.Group();
                    c.add(new THREE.Mesh(ball(0.34, 26).scale(1.15, 0.5, 0.72), Mat.solid('#2f9e44', 0.45)));
                    for (let i = -1; i < 2; i++)
                        for (let j = 0; j < 3; j++)
                            c.add(
                                mesh(
                                    cyl(0.075, 0.075, 0.03, 14),
                                    Mat.solid(j % 2 ? '#1c6b2c' : '#8fe08f', 0.5),
                                    i * 0.19,
                                    0.14 + j * 0.034 - Math.abs(i) * 0.035,
                                    0,
                                ),
                            );
                    c.position.set(p[0], 0.52, p[1]);
                    c.rotation.y = p[2];
                    put('chloroplast', c);
                });
                [
                    [-0.05, -0.62, 0],
                    [1.75, -0.25, -0.9],
                    [-1.95, 0.3, 1.2],
                ].forEach((p) => {
                    const c = new THREE.Group();
                    c.add(
                        new THREE.Mesh(
                            new THREE.CapsuleGeometry(0.16, 0.34, 6, 18).rotateZ(1.5708),
                            Mat.solid('#e8590c', 0.45),
                        ),
                    );
                    for (let i = 0; i < 5; i++)
                        c.add(
                            mesh(
                                new THREE.TorusGeometry(0.162, 0.016, 6, 20).rotateY(1.5708),
                                Mat.solid('#ffd8a8', 0.5),
                                -0.17 + i * 0.085,
                                0,
                                0,
                            ),
                        );
                    c.position.set(p[0], 0.46, p[1]);
                    c.rotation.y = p[2];
                    put('mitochondrion', c);
                });
                const golgi = new THREE.Group();
                for (let i = 0; i < 4; i++)
                    golgi.add(
                        mesh(
                            new THREE.TorusGeometry(0.42 - i * 0.05, 0.045, 8, 26, 2.2)
                                .rotateX(1.5708)
                                .scale(1, 1.3, 1),
                            Mat.solid('#f06595', 0.5),
                            0,
                            0.1 * i,
                            -0.03 * i,
                        ),
                    );
                golgi.position.set(-1.35, 0.4, 0.35);
                golgi.rotation.y = 0.5;
                put('golgi-body', golgi);
                for (let k = 0; k < 3; k++) {
                    const at = [];
                    for (let i = 0; i <= 12; i++) {
                        const a = -0.9 + i * 0.16,
                            r = 0.8 + k * 0.13;
                        at.push(
                            V(-1.35 + r * Math.cos(a), 0.38 + 0.05 * Math.sin(i * 1.8 + k), -0.45 + r * Math.sin(a)),
                        );
                    }
                    put(
                        'endoplasmic-reticulum',
                        mesh(
                            new THREE.TubeGeometry(new THREE.CatmullRomCurve3(at), 48, 0.042, 8),
                            Mat.solid('#1c9c94', 0.5),
                        ),
                    );
                }
                put(
                    'ribosome',
                    dots(70, 0.034, '#3b2a5c', (q, i) => {
                        const a = -0.9 + (i % 24) * 0.08,
                            r = 0.8 + (i % 3) * 0.13,
                            x = -1.9 + (3.9 * ((i * 37) % 30)) / 30,
                            z = -1.25 + (2.5 * ((i * 17) % 30)) / 30;
                        if (i < 40) return q.position.set(-1.35 + r * Math.cos(a), 0.45, -0.45 + r * Math.sin(a));
                        const hidden = Math.pow((x - 0.55) / 1.2, 2) + Math.pow((z - 0.28) / 0.86, 2) < 1;
                        q.position.set(x, 0.31, z);
                        q.scale.setScalar(hidden ? 0.001 : 1);
                    }),
                );
                if (PART.plasmodesma)
                    [-0.9, 0.2, 1.3].forEach((x) =>
                        put(
                            'plasmodesma',
                            mesh(cyl(0.07, 0.07, 0.3, 14).rotateX(1.5708), Mat.solid('#ffd43b', 0.5), x, 0.6, 1.64),
                        ),
                    );
            }
            function shine() {
                Object.keys(shapes).forEach((k) =>
                    shapes[k].forEach((o) =>
                        o.traverse((m) => {
                            if (!m.material || !m.material.emissive) return;
                            m.material.emissive.set(k === sel ? '#ffc542' : '#000000');
                            m.material.emissiveIntensity = 0.55;
                        }),
                    ),
                );
                Stage.draw();
            }
            function ask() {
                const right = shuffle(keys().filter((k) => k !== sel))[0];
                sel = right;
                quiz = {
                    right,
                    list: shuffle([right].concat(shuffle(keys().filter((k) => k !== right)).slice(0, 3))),
                    told: null,
                };
                shine();
                self.panel();
            }
            self.pick = (k) => {
                if ((quiz && quiz.told === null) || !PART[k]) return;
                quiz = null;
                sel = k;
                shine();
                self.panel(true);
                if (k === 'cell-wall' || k === 'cell-membrane') return;
                const all = shapes[k].map((o) => [
                    o,
                    o.userData.y === undefined ? (o.userData.y = o.position.y) : o.userData.y,
                ]);
                Stage.tween(0.6, (t) =>
                    all.forEach((x) => {
                        x[0].position.y = x[1] + Math.sin(t * 3.1416) * 0.3;
                    }),
                );
            };
            const name = (k) => P(PART[k].texts.name);
            self.panel = (keep) => {
                const asking = quiz && quiz.told === null;
                hint(
                    asking
                        ? L('Which part is glowing?', 'কোন অংশটি জ্বলজ্বল করছে?')
                        : L('Tap a part of the cell', 'কোষের কোনো অংশে চাপ দাও'),
                );
                if (!keys().length) return show(title(L('Inside a plant cell', 'উদ্ভিদকোষের ভেতরে'), ''));
                if (asking) {
                    show(
                        title(
                            L('Name the glowing part', 'জ্বলজ্বলে অংশটির নাম বলো'),
                            L('Turn the cell to see it better.', 'ভালো করে দেখতে কোষটি ঘোরাও।'),
                        ) + choices(quiz.list.map(name)),
                    );
                    answer((i) => {
                        quiz.told = quiz.list[i] === quiz.right;
                        mark(quiz.told);
                        tried();
                        self.panel();
                    });
                    return;
                }
                const say = PART[sel].texts;
                show(
                    title(
                        L('Inside a plant cell', 'উদ্ভিদকোষের ভেতরে'),
                        L('Look around freely, or test yourself.', 'ইচ্ছেমতো ঘুরে দেখো, অথবা নিজেকে যাচাই করো।'),
                    ) +
                        (quiz ? verdict(quiz.told) : '') +
                        '<button type="button" class="go" id="lab-ask"' +
                        (mayTry() && keys().length > 3 ? '' : ' disabled') +
                        '>' +
                        (quiz ? L('Next question', 'পরের প্রশ্ন') : L('Quiz me on the parts', 'অংশগুলো নিয়ে প্রশ্ন করো')) +
                        '</button>' +
                        used() +
                        '<div class="plab-res"><b class="big">' +
                        name(sel) +
                        '</b><p>' +
                        P(say.about) +
                        '</p>' +
                        (hsc && say.more ? '<p>' + P(say.more) + '</p>' : '') +
                        '</div><div class="plab-chips">' +
                        keys()
                            .map(
                                (k) =>
                                    '<button type="button" data-k="' +
                                    k +
                                    '" aria-pressed="' +
                                    (k === sel) +
                                    '">' +
                                    name(k) +
                                    '</button>',
                            )
                            .join('') +
                        '</div>',
                    keep,
                );
                on('ask', ask);
                each('[data-k]', (b) => {
                    b.onclick = () => {
                        self.pick(b.dataset.k);
                        const again = $('panel').querySelector('[data-k="' + b.dataset.k + '"]');
                        if (again) again.focus({ preventScroll: true });
                    };
                });
            };
            self.state = () => ({ sel, quiz });
            return self;
        })();

        /* ---------- Higher math: solid shapes ---------- */
        // What the two math experiments share: a question with a Check button, and the result hidden until it is answered.
        const asked = (task, text) =>
            '<div class="plab-res none"><span>' +
            text +
            '</span><b class="big">' +
            task.text +
            '</b></div>' +
            (task.told === null ? '' : verdict(task.told));
        const taskButton = (task) =>
            '<div class="plab-row"><button type="button" class="go" id="lab-check"' +
            (mayTry() ? '' : ' disabled') +
            '>' +
            (!task
                ? L('Give me a question', 'একটি প্রশ্ন দাও')
                : task.told === null
                  ? L('Check', 'মিলিয়ে দেখো')
                  : L('Next question', 'পরের প্রশ্ন')) +
            '</button></div>' +
            used();

        scenes.solids = (() => {
            const self = { group: new THREE.Group() },
                U = 0.45,
                PI = Math.PI;
            const NAME = { cone: L('Cone', 'কোণক'), cylinder: L('Cylinder', 'সিলিন্ডার'), sphere: L('Sphere', 'গোলক') };
            let shape = 'cone',
                r = 3,
                h = 4,
                holder,
                task = null;
            const volume = (s, a, b) =>
                s === 'cone' ? (PI * a * a * b) / 3 : s === 'cylinder' ? PI * a * a * b : (4 / 3) * PI * a * a * a;
            const surface = (s, a, b) =>
                s === 'cone'
                    ? PI * a * (a + Math.hypot(a, b))
                    : s === 'cylinder'
                      ? 2 * PI * a * (a + b)
                      : 4 * PI * a * a;
            function ask() {
                const s = shuffle(Object.keys(NAME))[0],
                    a = 1 + Math.floor(Math.random() * 4),
                    b = 1 + Math.floor(Math.random() * 6),
                    v = fixed(volume(s, a, b), 1);
                task = {
                    shape: s,
                    r: a,
                    h: b,
                    told: null,
                    text:
                        NAME[s] +
                        ', ' +
                        L('volume', 'আয়তন') +
                        ' ' +
                        v +
                        ' cm³' +
                        (s === 'sphere' ? '' : ', r = ' + N(a) + ' cm'),
                };
            }
            self.enter = () => {
                holder = new THREE.Group();
                self.group.add(holder, new THREE.GridHelper(12, 24, '#ffc542', '#2f8267'));
                if (adm && !task) ask();
                build();
                Stage.look({ th: 0.5, ph: 1.15, r: 8, tx: 0, ty: 1.1, tz: 0, wide: 1.1, hi: 1.5, lo: 0.2 });
                self.panel();
            };
            function build() {
                free(holder);
                const R = r * U,
                    H = h * U,
                    m = Mat.solid('#ff9f1c', 0.35);
                m.transparent = true;
                m.opacity = 0.86;
                const label = (s, x, y, z) => {
                    const l = tag(s, 0.3);
                    l.position.set(x, y, z);
                    holder.add(l);
                };
                if (shape === 'sphere') {
                    holder.add(mesh(ball(R, 48), m, 0, R, 0), rod(V(0, R, 0), V(R, R, 0), '#ffffff'));
                    label('r = ' + N(r), R / 2, R + 0.22, 0);
                } else {
                    holder.add(
                        mesh(cyl(shape === 'cone' ? 0 : R, R, H, 56), m, 0, H / 2, 0),
                        rod(V(0, 0, 0), V(0, H, 0), '#ffffff'),
                        rod(V(0, 0.02, 0), V(R, 0.02, 0), '#ffffff'),
                    );
                    if (shape === 'cone')
                        holder.add(mesh(cyl(R, R, H, 56, true), Mat.glass('#ffffff', 0.13), 0, H / 2, 0));
                    label('h = ' + N(h), -0.42, H * 0.55, 0);
                    label('r = ' + N(r), R / 2, 0.24, 0.3);
                }
                Stage.draw();
            }
            function sizes() {
                const rule = {
                        cone: ['⅓πr²h', 'πr(r + l)'],
                        cylinder: ['πr²h', '2πr(r + h)'],
                        sphere: ['⁴⁄₃πr³', '4πr²'],
                    }[shape],
                    l = fixed(Math.hypot(r, h), 2);
                // While a question is open only the formulas show, or sliding until the number fits would answer it.
                const open = task && task.told === null,
                    value = (x, unit) => (open ? '?' : fixed(x, 1)) + ' ' + unit;
                return (
                    '<div class="plab-nums"><div><b>' +
                    value(volume(shape, r, h), 'cm³') +
                    '</b><span class="mute">' +
                    L('Volume', 'আয়তন') +
                    ' ' +
                    rule[0] +
                    '</span></div><div><b>' +
                    value(surface(shape, r, h), 'cm²') +
                    '</b><span class="mute">' +
                    L('Whole surface', 'সমগ্র তল') +
                    ' ' +
                    rule[1] +
                    '</span></div></div>' +
                    (shape === 'cone' && !open
                        ? '<p>' +
                          L(
                              'Slant height l = ' +
                                  l +
                                  ' cm. The clear cylinder around it holds exactly three of these cones.',
                              'হেলানো উচ্চতা l = ' + l + ' cm। চারপাশের স্বচ্ছ সিলিন্ডারে ঠিক তিনটি এমন কোণকের সমান জায়গা আছে।',
                          ) +
                          '</p>'
                        : '')
                );
            }
            const right = () => shape === task.shape && r === task.r && (shape === 'sphere' || h === task.h);
            self.panel = (keep) => {
                hint(L('Drag to turn it', 'ঘোরাতে টানো'));
                show(
                    title(
                        L('Solid shapes', 'ঘন জ্যামিতি'),
                        L('Change the size and watch the volume.', 'আকার বদলাও, আয়তন কীভাবে বদলায় দেখো।'),
                    ) +
                        (task ? asked(task, L('Make this solid', 'এই ঘনবস্তুটি বানাও')) : '') +
                        (task && task.told === false
                            ? '<p>' +
                              L('It was', 'সঠিক মাপ') +
                              ' r = ' +
                              N(task.r) +
                              ' cm' +
                              (task.shape === 'sphere' ? '' : ', h = ' + N(task.h) + ' cm') +
                              '</p>'
                            : '') +
                        taskButton(task) +
                        '<div class="plab-chips">' +
                        Object.keys(NAME)
                            .map(
                                (k) =>
                                    '<button type="button" data-k="' +
                                    k +
                                    '" aria-pressed="' +
                                    (k === shape) +
                                    '">' +
                                    NAME[k] +
                                    '</button>',
                            )
                            .join('') +
                        '</div>' +
                        slider('r', L('Radius', 'ব্যাসার্ধ'), r, 1, 4, 0.5, ' cm') +
                        (shape === 'sphere' ? '' : slider('h', L('Height', 'উচ্চতা'), h, 1, 6, 0.5, ' cm')) +
                        '<div class="plab-res" id="lab-sizes">' +
                        sizes() +
                        '</div>',
                    keep,
                );
                const changed = () => {
                    build();
                    $('sizes').innerHTML = sizes();
                };
                each('[data-k]', (b) => {
                    b.onclick = () => {
                        shape = b.dataset.k;
                        build();
                        self.panel(true);
                    };
                });
                slide('r', ' cm', (v) => {
                    r = v;
                    changed();
                });
                slide('h', ' cm', (v) => {
                    h = v;
                    changed();
                });
                on('check', () => {
                    if (!task || task.told !== null) ask();
                    else {
                        task.told = right();
                        mark(task.told);
                        tried();
                    }
                    self.panel(true);
                });
            };
            self.state = () => ({ task, shape, r, h });
            return self;
        })();

        /* ---------- Higher math: cutting a cone ---------- */
        scenes['cone-cutting'] = (() => {
            const self = { group: new THREE.Group() },
                SIDE = 60, // How steep the side of the cone is, in degrees.
                A = Math.PI / 6,
                K = Math.tan(A),
                H = 1.9;
            const CURVE = [
                [L('Circle', 'বৃত্ত'), L('The cut is level.', 'তলটি অনুভূমিক।')],
                [
                    L('Ellipse', 'উপবৃত্ত'),
                    L('The cut is less steep than the side of the cone.', 'তলটি কোণকের পাশের চেয়ে কম খাড়া।'),
                ],
                [
                    L('Parabola', 'পরাবৃত্ত'),
                    L('The cut is exactly as steep as the side of the cone.', 'তলটি কোণকের পাশের সমান খাড়া।'),
                ],
                [
                    L('Hyperbola', 'অধিবৃত্ত'),
                    L(
                        'The cut is steeper than the side, so on a long enough cone it meets both halves.',
                        'তলটি পাশের চেয়ে বেশি খাড়া, তাই কোণক যথেষ্ট লম্বা হলে দুই অংশকেই কাটে।',
                    ),
                ],
            ];
            const EQUATION = [
                ['x² + y² = 25', 0],
                ['x² + y² − 6x = 0', 0],
                ['9x² + 4y² = 36', 1],
                ['x² + 4y² = 16', 1],
                ['y² = 8x', 2],
                ['x² = −12y', 2],
                ['4x² − 9y² = 36', 3],
                ['xy = 4', 3],
            ];
            let tilt = 20,
                holder,
                task = null;
            const made = () => (tilt === 0 ? 0 : tilt < SIDE ? 1 : tilt === SIDE ? 2 : 3);
            function ask() {
                const e = shuffle(EQUATION.filter((x) => !task || x[0] !== task.equation))[0];
                task = { equation: e[0], text: N(e[0]), curve: e[1], told: null };
            }
            self.enter = () => {
                const grid = new THREE.GridHelper(12, 24, '#ffc542', '#2f8267');
                grid.position.y = -H - 0.01;
                holder = new THREE.Group();
                self.group.add(holder, grid);
                if (adm && !task) ask();
                build();
                Stage.look({ th: -0.7, ph: 1.02, r: 7.6, tx: 0, ty: 0, tz: 0, wide: 1.05, hi: 1.7, lo: 0.1 });
                self.panel();
            };
            function build() {
                free(holder);
                const m = Mat.solid('#ff9f1c', 0.4);
                m.transparent = true;
                m.opacity = 0.5;
                m.side = THREE.DoubleSide;
                m.depthWrite = false;
                holder.add(
                    mesh(cyl(0, H * K, H, 64, true).rotateX(Math.PI), m, 0, H / 2, 0),
                    mesh(cyl(0, H * K, H, 64, true), m, 0, -H / 2, 0),
                );
                const a = (tilt * Math.PI) / 180,
                    T = Math.tan(a),
                    d = 0.8,
                    plane = new THREE.Group();
                plane.add(
                    mesh(
                        new THREE.PlaneGeometry(3.6, 2.9).rotateX(-Math.PI / 2),
                        new THREE.MeshBasicMaterial({
                            color: '#bfe9ff',
                            transparent: true,
                            opacity: 0.3,
                            side: THREE.DoubleSide,
                            depthWrite: false,
                        }),
                    ),
                );
                plane.rotation.z = a;
                plane.position.y = d;
                holder.add(plane);
                // On the cone x = Ky·cos(p), on the plane y = d + Tx, so y = d / (1 - KT·cos(p)).
                const at = [];
                let before = null;
                for (let i = 0; i <= 6000; i++) {
                    const p = (i / 6000) * 2 * Math.PI,
                        q = 1 - K * T * Math.cos(p),
                        y = d / q;
                    if (Math.abs(q) < 1e-6 || Math.abs(y) > H) {
                        before = null;
                        continue;
                    }
                    const v = V(K * y * Math.cos(p), y, K * y * Math.sin(p));
                    if (before && before.distanceTo(v) <= 0.022) continue;
                    at.push(v);
                    before = v;
                }
                const curve = dots(at.length, 0.034, '#ffffff', (o, i) => o.position.copy(at[i]), true);
                curve.frustumCulled = false;
                holder.add(curve);
                self.curve = at;
                Stage.draw();
            }
            function result() {
                const c = CURVE[made()],
                    e = Math.sin((tilt * Math.PI) / 180) / Math.cos(A);
                return (
                    '<b class="big">' +
                    c[0] +
                    '</b><p>' +
                    c[1] +
                    '</p><div>e = <b>' +
                    fixed(e, 2) +
                    '</b> <span class="mute">' +
                    L('(eccentricity)', '(উৎকেন্দ্রিকতা)') +
                    '</span></div>'
                );
            }
            self.panel = (keep) => {
                hint(L('Drag to turn it', 'ঘোরাতে টানো'));
                show(
                    title(
                        L('Cut a cone', 'কোণক কেটে দেখো'),
                        L('Tilt the plane. The white curve is where it meets the cone.', 'তলটি কাত করো। সাদা রেখাটিই ছেদ।'),
                    ) +
                        (task
                            ? asked(
                                  task,
                                  L('Tilt the plane to make this kind of curve', 'তল কাত করে এই ধরনের বক্ররেখা বানাও'),
                              )
                            : '') +
                        (task && task.told === false
                            ? '<p>' +
                              L('That equation is this curve', 'ওই সমীকরণটি যে বক্ররেখার') +
                              ': <b>' +
                              CURVE[task.curve][0] +
                              '</b></p>'
                            : '') +
                        taskButton(task) +
                        slider('tilt', L('Tilt of the plane', 'তলের নতি'), tilt, 0, 80, 5, '°') +
                        (task && task.told === null
                            ? ''
                            : '<div class="plab-res" id="lab-curve">' + result() + '</div>'),
                    keep,
                );
                slide('tilt', '°', (v) => {
                    tilt = v;
                    build();
                    if ($('curve')) $('curve').innerHTML = result();
                });
                on('check', () => {
                    if (!task || task.told !== null) ask();
                    else {
                        task.told = made() === task.curve;
                        mark(task.told);
                        tried();
                    }
                    self.panel(true);
                });
            };
            self.state = () => ({ task, tilt });
            return self;
        })();

        /* ---------- Experiments where students measure (measure.js) ---------- */
        Stage.aim = (v) => {
            orbit.tx = v.tx;
            orbit.ty = v.ty;
            if (v.tz !== undefined) orbit.tz = v.tz;
        };
        Object.assign(
            scenes,
            window.ProstutiLabMeasure({
                THREE,
                L,
                N,
                V,
                Stage,
                Mat,
                mesh,
                cyl,
                lathe,
                ball,
                dots,
                picture,
                paint,
                tag,
                bench,
                shadow,
                free,
                lerp,
                hsc,
                adm,
                need: options.readings || 3,
                family,
                fixed,
                title,
                show,
                hint,
                each,
                on,
                $,
                slider,
                slide,
                tried,
                mark,
                mayTry,
                used,
                choices,
                answer,
                verdict,
                shuffle,
                esc,
            }),
        );

        /* ---------- Start ---------- */
        light();
        controls();
        const watch = window.ResizeObserver ? new ResizeObserver(size) : null;
        if (watch) watch.observe(view);
        size();
        // An experiment this version of the app does not know yet is left out.
        for (const s of subjects) s.experiments = s.experiments.filter((x) => scenes[x.key]);
        const ready = subjects.filter((s) => s.experiments.length);
        if (ready.length) {
            subjects.length = 0;
            ready.forEach((s) => subjects.push(s));
            open(subjects[0], subjects[0].experiments[0]);
            requestAnimationFrame(loop);
        } else {
            $('panel').textContent = L('The lab has no experiments for you yet.', 'ল্যাবে এখনো তোমার জন্য কোনো পরীক্ষা নেই।');
            hint('');
        }

        return {
            stage: Stage,
            scenes,
            open: (key, experimentKey) => {
                const s = subjects.filter((x) => x.key === key)[0];
                open(s, s.experiments.filter((x) => !experimentKey || x.key === experimentKey)[0]);
            },
            setLeft,
            destroy() {
                gone = true;
                leave();
                if (watch) watch.disconnect();
                if (renderer) {
                    if (Stage.scene.environment) Stage.scene.environment.dispose();
                    renderer.dispose();
                    renderer.forceContextLoss();
                }
                host.innerHTML = '';
            },
        };
    },
});
