import * as THREE from 'three';
import {
    beyond,
    clamp,
    ease,
    flat,
    glow,
    laid,
    makeStudio,
    type MakeScene,
    mix,
    shadeOnly,
    shadowLight,
    vapour,
} from './studio';

/** What the answer sheet on the desk shows: one row for each question of the round. */
export interface Paper {
    title: string;
    rows: number;
    /** The option chosen in each answered row, and the right one. */
    marks: { pick: number; correct: number }[];
}

export interface DeskInput {
    paper: Paper;
    /** Of the books in the pile. */
    titles: string[];
}

/** The baked pictures were divided by these, to hold light above 1. */
const strength = { day: 2, night: 3 };
const tau = Math.PI * 2;

const letters = ['ক', 'খ', 'গ', 'ঘ'];

/** The printed sheet, drawn as an exam's OMR form, with the pencil's marks on it. */
function sheetPrint() {
    const canvas = Object.assign(document.createElement('canvas'), { width: 840, height: 1188 });
    const c = canvas.getContext('2d')!;
    const map = new THREE.CanvasTexture(canvas);
    map.colorSpace = THREE.SRGBColorSpace;
    map.flipY = false;
    map.anisotropy = 8;
    const red = '#c2455a';
    const size = (rows: number) => ({ top: 330, step: Math.min(150, 780 / rows) });
    /** Where a bubble is, in pixels of the canvas. */
    const spot = (row: number, option: number, rows: number) => {
        const { top, step } = size(rows);

        return { x: 268 + option * 142, y: top + (row + 0.5) * step, r: Math.min(46, step * 0.36) };
    };
    /** The strokes of a pencil that went round and round in a bubble; `part` of them are drawn so far. */
    const scribble = (x: number, y: number, r: number, part: number) => {
        c.save();
        c.beginPath();
        c.arc(x, y, r, 0, tau);
        c.clip();
        c.lineCap = 'round';
        const steps = Math.floor(90 * part);
        for (let i = 0; i < steps; i++) {
            const p = scribbleAt(i / 90);
            const q = scribbleAt((i + 1) / 90);
            c.strokeStyle = `rgba(38,38,44,${0.62 + 0.3 * Math.sin(i * 7.3)})`;
            c.lineWidth = r * 0.34;
            c.beginPath();
            c.moveTo(x + p.x * r, y + p.y * r);
            c.lineTo(x + q.x * r, y + q.y * r);
            c.stroke();
        }
        c.restore();
    };
    const draw = (paper: Paper, writing: number, checked: number) => {
        const { rows } = paper;
        const { top, step } = size(rows);
        c.fillStyle = '#fbfaf5';
        c.fillRect(0, 0, 840, 1188);
        c.strokeStyle = red;
        c.fillStyle = red;
        c.lineWidth = 5;
        c.strokeRect(56, 56, 728, 1076);
        c.fillRect(56, 56, 728, 118);
        c.fillStyle = '#fff';
        c.textBaseline = 'middle';
        c.textAlign = 'left';
        c.font = '800 66px "Anek Bangla", sans-serif';
        c.fillText('প্রস্তুতি', 92, 121);
        c.textAlign = 'right';
        c.font = '700 44px "Anek Bangla", sans-serif';
        c.fillText(paper.title, 750, 121);
        c.fillStyle = '#4a4a52';
        c.textAlign = 'left';
        c.font = '600 34px "Anek Bangla", sans-serif';
        c.fillText('সঠিক উত্তরের বৃত্তটি ভরাট করো', 92, 240);
        c.fillStyle = '#222';
        for (let i = 0; i < 14; i++) c.fillRect(74, 210 + i * 68, 12, 30);
        for (let row = 0; row < rows; row++) {
            const y = top + row * step;
            if (row % 2 === 0) {
                c.fillStyle = 'rgba(194,69,90,.09)';
                c.fillRect(100, y, 670, step);
            }
            c.fillStyle = '#33333a';
            c.textAlign = 'center';
            c.font = `800 ${Math.min(58, step * 0.5)}px "Anek Bangla", sans-serif`;
            c.fillText((row + 1).toLocaleString('bn-BD'), 158, y + step / 2 + 4);
            const mark = paper.marks[row];
            letters.forEach((letter, option) => {
                const { x, y: by, r } = spot(row, option, rows);
                c.lineWidth = 5;
                c.strokeStyle = red;
                c.beginPath();
                c.arc(x, by, r, 0, tau);
                c.stroke();
                c.fillStyle = red;
                c.font = `700 ${r * 0.98}px "Anek Bangla", sans-serif`;
                c.fillText(letter, x, by + 4);
                const last = row === paper.marks.length - 1;
                if (mark?.pick === option) scribble(x, by, r, last ? writing : 1);
                const seen = last ? checked : 1;
                if (mark && option === mark.correct && seen > 0) {
                    c.lineWidth = 9;
                    c.strokeStyle = '#17804a';
                    c.beginPath();
                    c.ellipse(x, by, r * 1.36, r * 1.26, -0.2, -1.2, -1.2 + tau * 1.06 * seen);
                    c.stroke();
                }
            });
        }
        map.needsUpdate = true;
    };

    return { map, draw, spot };
}

/** The way a pencil goes to fill a circle of radius 1. */
function scribbleAt(t: number) {
    const turn = t * tau * 6.5;
    const reach = 0.86 - 0.7 * t;

    return { x: Math.cos(turn) * reach, y: Math.sin(turn) * reach * 0.96 };
}

/** A book's title in gold on its bent spine. */
function spineTitle() {
    const canvas = Object.assign(document.createElement('canvas'), { width: 1024, height: 112 });
    const map = new THREE.CanvasTexture(canvas);
    map.anisotropy = 8;
    const shape = new THREE.PlaneGeometry(1, 1, 1, 8);
    const material = new THREE.MeshStandardMaterial({
        color: '#e9bd62',
        metalness: 1,
        roughness: 0.32,
        alphaMap: map,
        transparent: true,
        depthWrite: false,
        polygonOffset: true,
        polygonOffsetFactor: -2,
    });
    const write = (title: string) => {
        const c = canvas.getContext('2d')!;
        c.fillStyle = '#000';
        c.fillRect(0, 0, 1024, 112);
        c.fillStyle = '#fff';
        c.fillRect(0, 6, 10, 100);
        c.fillRect(22, 6, 4, 100);
        c.fillRect(1014, 6, 10, 100);
        c.fillRect(998, 6, 4, 100);
        c.textAlign = 'center';
        c.textBaseline = 'middle';
        let px = 92;
        do c.font = `800 ${px}px "Anek Bangla", sans-serif`;
        while (c.measureText(title).width > 900 && (px -= 4) > 40);
        c.fillText(title, 512, 62);
        map.needsUpdate = true;
    };

    return { mesh: new THREE.Mesh(shape, material), shape, write };
}

/** The pile, from the bottom: width, thickness, place and turn of each book, as they were when the light was baked. */
const pile = [
    { w: 0.245, h: 0.034, x: 0, turn: -3 },
    { w: 0.235, h: 0.028, x: 0.004, turn: 3 },
    { w: 0.225, h: 0.024, x: -0.006, turn: -7 },
    { w: 0.21, h: 0.03, x: 0.004, turn: 2 },
];

/**
 * A real desk by a window, live: a sunny morning, or the lamp at night. On top of the calculated light move the
 * camera, reflections, steam, and the pencil that fills the sheet as the visitor answers.
 */
export const makeScene: MakeScene<DeskInput> = async (options) => {
    const studio = makeStudio(options, { side: 0.75, low: -0.28, high: 0.42, shadows: true });
    const { renderer, scene, camera, still, lit } = studio;

    const surfaces = {
        near: lit(null, 1, 0.36, 0.55),
        far: lit(null, 1, 0.36, 0.55),
        wall: lit(null, 1),
        things: lit(null, 1, 0.6, 0.18),
        galvano: lit(null, 1, 0.35, 0.3),
        lamp: lit(null, 1, 0.22, 0.3),
    };
    const print = sheetPrint();
    const sheetLook = new THREE.MeshBasicMaterial({ map: print.map });

    const loadLook = async (dark: boolean) => {
        const time = dark ? 'night' : 'day';
        const names = [...(Object.keys(surfaces) as (keyof typeof surfaces)[]), 'sheet' as const, 'env' as const];
        const loaded = await Promise.all(
            names.map((name) =>
                studio.picture(`desk/${name}-${time}`, {
                    flip: ['near', 'far', 'wall', 'env'].includes(name),
                    mirrored: name === 'far' || name === 'wall',
                }),
            ),
        );
        const maps = Object.fromEntries(names.map((name, i) => [name, loaded[i]])) as Record<
            (typeof names)[number],
            THREE.Texture
        >;

        return { maps, around: studio.surround(maps.env) };
    };
    const looks = new Map<boolean, Awaited<ReturnType<typeof loadLook>>>();

    const [model, first] = await Promise.all([studio.model('desk/desk'), loadLook(options.dark)]);
    looks.set(options.dark, first);

    // The room goes on past its pictures, mirrored, for very wide screens and for looking straight down.
    const wall = beyond(flat(5.6, 2.8, surfaces.wall));
    wall.position.set(0, -0.05, -0.51);
    scene.add(
        laid(1, 1, surfaces.near, 0, 0, -0.01),
        beyond(laid(3.8, 2, surfaces.far, 0, -0.0006, 0.49)),
        wall,
        model,
    );

    const find = (name: string) => model.getObjectByName(name) as THREE.Mesh;
    for (const name of ['things', 'galvano', 'lamp'] as const) find(name).material = surfaces[name];
    const sheet = find('sheet');
    sheet.material = sheetLook;
    find('glass').material = new THREE.MeshStandardMaterial({
        color: 0,
        roughness: 0.04,
        blending: THREE.AdditiveBlending,
        transparent: true,
        depthWrite: false,
        envMapIntensity: 1.1,
    });

    const titles = pile.map((book, i) => {
        const title = spineTitle();
        const tall = book.h * 0.6;
        title.mesh.scale.set(book.w * 0.84, 1, 1);
        const p = title.shape.attributes.position;
        for (let k = 0; k < p.count; k++) {
            const up = p.getY(k) * tall;
            p.setXYZ(k, p.getX(k), up, 0.0066 * Math.sin(Math.PI * (0.5 + up / book.h)) + 0.0004);
        }
        title.shape.computeVertexNormals();
        const below = pile.slice(0, i).reduce((sum, b) => sum + b.h + 0.0003, 0);
        title.mesh.position.set(-0.17 + book.x, below + book.h / 2, -0.13);
        title.mesh.rotation.y = THREE.MathUtils.degToRad(book.turn);
        scene.add(title.mesh);

        return title;
    });

    // The pencil has a real shadow, so it needs a light of its own.
    const pencil = find('pencil') as THREE.Object3D;
    pencil.traverse((o) => (o.castShadow = true));
    const lampLight = shadowLight('#fff', 1, 0.4);
    lampLight.target.position.set(0.02, 0, 0.18);
    const shade = shadeOnly(0.5);
    const catcher = laid(0.6, 0.5, shade, 0.02, 0.0016, 0.18);
    catcher.receiveShadow = true;
    catcher.renderOrder = 2;
    scene.add(lampLight, lampLight.target, catcher);

    const steam = vapour(0.1, 0.17, 0.3);
    steam.mesh.position.set(-0.155, 0.146, 0.055);
    scene.add(steam.mesh);

    const dust = new THREE.Points(
        new THREE.BufferGeometry(),
        new THREE.PointsMaterial({
            color: '#ffe3b0',
            size: 0.0022,
            transparent: true,
            opacity: 0.5,
            blending: THREE.AdditiveBlending,
            depthWrite: false,
        }),
    );
    const motes = Float32Array.from(
        { length: 150 },
        (_, i) => [0.9, 0.5, 0.7][i % 3] * (Math.random() - [0.5, 0, 0.6][i % 3]),
    );
    dust.geometry.setAttribute('position', new THREE.BufferAttribute(motes, 3));
    scene.add(dust);

    const bulb = new THREE.Group();
    const globe = new THREE.Mesh(
        new THREE.SphereGeometry(0.021, 24, 16),
        new THREE.MeshBasicMaterial({ color: '#ffd9a0' }),
    );
    globe.material.color.multiplyScalar(7);
    bulb.add(globe, glow('#ffb46a', 0.42));
    bulb.position.set(0.147, 0.241, -0.168);
    scene.add(bulb);

    let dark = options.dark;
    const dress = () => {
        const { maps, around } = looks.get(dark)!;
        const k = dark ? strength.night : strength.day;
        for (const [name, material] of Object.entries(surfaces)) {
            material.emissiveMap = maps[name as keyof typeof surfaces];
            material.emissiveIntensity = k;
            material.needsUpdate = true;
        }
        sheetLook.lightMap = maps.sheet;
        // The sheet has one set of coordinates for both of its pictures, and three divides a baked light by pi.
        sheetLook.lightMapIntensity = k * Math.PI;
        sheetLook.needsUpdate = true;
        scene.environment = around;
        renderer.toneMappingExposure = dark ? 1.1 : 1;
        pencil.traverse((o) => {
            if (o instanceof THREE.Mesh) (o.material as THREE.MeshStandardMaterial).envMapIntensity = dark ? 3 : 1;
        });
        lampLight.color.set(dark ? '#ffac62' : '#ffe0b8');
        lampLight.intensity = dark ? 3.2 : 4.5;
        if (dark) lampLight.position.set(0.15, 0.3, -0.12);
        else lampLight.position.set(-0.28, 0.23, 0.52);
        shade.opacity = dark ? 0.62 : 0.5;
        steam.power.value = dark ? 0.2 : 0.34;
        dust.visible = !dark;
        bulb.visible = dark;
    };
    dress();

    let { paper, titles: named } = options.input;
    let writing = 1;
    let checked = 1;
    print.draw(paper, writing, checked);
    const setTitles = (names: string[]) =>
        titles.forEach((title, i) => title.write(names[i % Math.max(1, names.length)] ?? ''));
    setTitles(named);

    const at = new THREE.Vector3();
    // The paper's place and turn, without the scale its file keeps in the mesh.
    const paperSpace = new THREE.Object3D();
    paperSpace.position.set(-0.005, 0, 0.2);
    paperSpace.rotation.y = THREE.MathUtils.degToRad(-5);
    paperSpace.updateMatrixWorld();
    /** Where a pixel of the printed sheet is on the desk. */
    const onSheet = (x: number, y: number, lift: number) =>
        paperSpace.localToWorld(at.set((x / 840 - 0.5) * 0.21, 0.0012, (y / 1188 - 0.5) * 0.297)).setY(0.0014 + lift);

    const tip = new THREE.Vector3(0.09, 0.04, 0.12);
    const goal = new THREE.Vector3();
    const lean = new THREE.Vector3();
    const upright = new THREE.Vector3(0, 1, 0);
    /** Seconds since the visitor's answer. */
    let since = 99;

    const placePencil = (time: number, dt: number) => {
        const { marks, rows } = paper;
        let speed = 5;
        if (since < 1.5 && marks.length) {
            const row = marks.length - 1;
            const { x, y, r } = print.spot(row, marks[row].pick, rows);
            const t = clamp((since - 0.3) / 0.75, 0, 1);
            const p = scribbleAt(t);
            const down = since > 0.22 && since < 1.1;
            goal.copy(onSheet(x + p.x * r * 0.8, y + p.y * r * 0.8, down ? 0 : 0.022));
            speed = down && since > 0.34 ? 60 : 13;
            const ink = t;
            const check = clamp((since - 1.1) / 0.35, 0, 1);
            if (ink !== writing || check !== checked) {
                writing = ink;
                checked = check;
                print.draw(paper, writing, checked);
            }
        } else if (marks.length < rows) {
            // Thinking: the pencil goes from one option to the next over the paper.
            const beat = still ? 1 : time * 0.55;
            const from = Math.floor(beat) % 4;
            const go = ease(clamp((beat % 1) * 2.4 - 1.2, 0, 1));
            const a = print.spot(marks.length, [0, 2, 1, 3][from], rows);
            const b = print.spot(marks.length, [0, 2, 1, 3][(from + 1) % 4], rows);
            goal.copy(onSheet(mix(a.x, b.x, go), mix(a.y, b.y, go) + 10, 0.013 + 0.012 * Math.sin(go * Math.PI)));
            if (!still) goal.y += Math.sin(time * 1.7) * 0.0016;
        } else {
            goal.set(0.128, 0.0042, 0.13);
        }
        tip.lerp(goal, 1 - Math.exp(-speed * dt));
        pencil.position.copy(tip);
        const lying = paper.marks.length >= rows && since >= 1.5;
        lean.set(0.52, lying ? 0.001 : 0.68, lying ? 0.9 : 0.5);
        if (!lying && !still) lean.x += Math.sin(time * 1.3) * 0.03 + (goal.x - tip.x) * 3;
        turnTo.setFromUnitVectors(upright, lean.normalize());
        pencil.quaternion.slerp(turnTo, 1 - Math.exp(-9 * dt));
    };
    const turnTo = new THREE.Quaternion();

    studio.side = still ? 0 : 0.9;
    studio.rise = still ? 0 : 0.35;
    let near01 = 0;
    const at0 = new THREE.Vector3();
    studio.start((dt) => {
        const { time, height } = studio;
        since += dt;
        placePencil(time, dt);
        const wide = camera.aspect > 1.2;
        // How far the quiz has come up over the desk: then the camera goes down to the sheet.
        const passed = clamp(-options.host.parentElement!.getBoundingClientRect().top / (height * 0.42), 0, 1);
        near01 = mix(near01, wide ? 0 : ease(passed), 1 - Math.exp(-10 * dt));
        // Tall screens show the whole sheet from side to side, wide ones the whole height of the lamp.
        studio.fit(0.47, 0.82);
        at0.set(0, mix(0.125, 0, near01), mix(0, 0.17, near01));
        const lower = mix(wide ? -0.045 : 0.012, 0.27, near01);
        studio.look(at0, mix(0.94, 0.56, near01), mix(0.42, 0.86, near01), wide ? 0.045 : 0, lower);
        steam.rise(still ? 0 : time, camera);
        if (dust.visible && !still) {
            dust.position.set(Math.sin(time * 0.11) * 0.05, Math.sin(time * 0.17) * 0.03, Math.cos(time * 0.09) * 0.04);
            dust.rotation.y = time * 0.012;
        }
    });

    return {
        set(next) {
            if (next.titles.join() !== named.join()) setTitles((named = next.titles));
            const more = next.paper.rows === paper.rows && next.paper.marks.length === paper.marks.length + 1;
            paper = next.paper;
            since = more ? 0 : 99;
            writing = checked = more ? 0 : 1;
            print.draw(paper, writing, checked);
        },
        async setDark(next) {
            if (next === dark) return;
            dark = next;
            if (!looks.has(next)) {
                const look = await loadLook(next);
                if (studio.gone()) return;
                looks.set(next, look);
            }
            if (dark === next) dress();
        },
        turn: studio.turn,
        destroy: studio.destroy,
    };
};
