import {
    BoxGeometry,
    CapsuleGeometry,
    CylinderGeometry,
    Group,
    IcosahedronGeometry,
    MeshPhysicalMaterial,
    type Object3D,
    SphereGeometry,
    TorusGeometry,
} from 'three';
import { RoundedBoxGeometry } from 'three/examples/jsm/geometries/RoundedBoxGeometry.js';
import { cloth, dice, glass, grain, matte, metal, painted, put, turned, wire } from './kit';

export type Level = 'primary' | 'middle' | 'ssc' | 'hsc' | 'admission' | 'jobs';

const face = '"Anek Bangla", "Hind Siliguri", sans-serif';

/** The book's size: as wide as its spine is long, because the books lie flat with their spines to the visitor. */
export const book = { w: 2.35, h: 0.37, d: 1.8 };
const covers = ['#0b6b4e', '#b8321f', '#1f4f9c', '#e0a21a', '#6b2f7a', '#0f6f7d', '#8a3b14', '#26402f'];

let weave: ReturnType<typeof cloth> | undefined;
const page = () =>
    painted(64, 128, (c) => {
        const roll = dice(4);
        for (let y = 0; y < 128; y++) {
            const v = 226 + roll() * 26;
            c.fillStyle = `rgb(${v},${v - 9},${v - 36})`;
            c.fillRect(0, y, 64, 1);
        }
    });
let sheets: ReturnType<typeof page> | undefined;

/** A cloth-bound book with a gold title on its spine. */
export function makeBook(title: string, index: number) {
    weave ??= cloth();
    sheets ??= page();
    const { w, h, d } = book;
    const g = new Group();
    const color = covers[index % covers.length];
    const bound = matte(color, 0.82, { bumpMap: weave, bumpScale: 1.5 });
    const cover = new RoundedBoxGeometry(w, 0.042, d, 2, 0.018);
    put(g, cover, bound, 0, 0.021, 0);
    put(g, cover, bound, 0, h - 0.021, 0);
    put(g, new BoxGeometry(w - 0.1, h - 0.08, d - 0.12), matte('#ffffff', 0.95, { map: sheets }), 0, h / 2, -0.03);
    const spine = put(
        g,
        new CylinderGeometry(h / 2, h / 2, w, 28, 1, false, 0, Math.PI),
        bound,
        0,
        h / 2,
        d / 2 - 0.05,
    );
    // Laid down along the front edge, with its round side to the visitor.
    spine.rotation.z = -Math.PI / 2;
    spine.rotateY(-Math.PI / 2);

    const gold = painted(1024, 160, (c) => {
        c.clearRect(0, 0, 1024, 160);
        c.fillStyle = color === '#e0a21a' ? '#3a2200' : '#ffdf8e';
        for (const x of [26, 44, 972, 990]) c.fillRect(x, 6, 7, 148);
        let size = 104;
        do {
            c.font = `700 ${size}px ${face}`;
            size -= 4;
        } while (c.measureText(title).width > 860 && size > 40);
        c.textAlign = 'center';
        c.textBaseline = 'middle';
        c.fillText(title, 512, 88);
    });
    const label = new CylinderGeometry(h / 2 + 0.003, h / 2 + 0.003, w, 28, 1, true, 0.35, Math.PI - 0.7);
    // The picture runs along the spine, not around it.
    const uv = label.attributes.uv;
    for (let i = 0; i < uv.count; i++) uv.setXY(i, uv.getY(i), 1 - uv.getX(i));
    const print = matte('#ffffff', 0.38, { map: gold, transparent: true, metalness: 0.25 });
    const text = put(g, label, print, 0, h / 2, d / 2 - 0.05);
    text.rotation.copy(spine.rotation);
    text.castShadow = false;
    return g;
}

function letterBlock(sign: string, color: string) {
    const wood = grain('#e3b878', '#9c6a32');
    const side = painted(128, 128, (c) => {
        c.drawImage(wood.image as HTMLCanvasElement, 0, 0, 128, 128);
        c.strokeStyle = color;
        c.lineWidth = 9;
        c.strokeRect(10, 10, 108, 108);
        c.fillStyle = color;
        c.font = `800 92px ${face}`;
        c.textAlign = 'center';
        c.textBaseline = 'middle';
        c.fillText(sign, 64, 72);
    });
    const g = new Group();
    put(g, new RoundedBoxGeometry(0.5, 0.5, 0.5, 3, 0.045), matte('#ffffff', 0.6, { map: side }), 0, 0.25, 0);
    return g;
}

function pencil(color: string) {
    const g = new Group();
    const body = put(g, new CylinderGeometry(0.075, 0.075, 1.35, 6), matte(color, 0.35), 0, 0.075, 0);
    body.rotation.z = Math.PI / 2;
    const tip = put(g, new CylinderGeometry(0.018, 0.075, 0.2, 6), matte('#e8c492', 0.8), 0.775, 0.075, 0);
    tip.rotation.z = -Math.PI / 2;
    const lead = put(g, new CylinderGeometry(0.002, 0.018, 0.05, 6), matte('#222', 0.4), 0.9, 0.075, 0);
    lead.rotation.z = -Math.PI / 2;
    const ring = put(g, new CylinderGeometry(0.08, 0.08, 0.12, 16), metal('#c9ccd0'), -0.72, 0.075, 0);
    ring.rotation.z = Math.PI / 2;
    const rubber = put(g, new CapsuleGeometry(0.07, 0.06, 6, 14), matte('#e0787a', 0.8), -0.8, 0.075, 0);
    rubber.rotation.z = Math.PI / 2;
    return g;
}

function globe() {
    const g = new Group();
    const brass = metal('#c6942f', 0.28);
    put(
        g,
        turned([
            [0, 0],
            [0.26, 0],
            [0.27, 0.04],
            [0.1, 0.08],
            [0.045, 0.14],
            [0.045, 0.24],
            [0, 0.24],
        ]),
        matte('#5a2f16', 0.4),
    );
    const hold = new Group();
    hold.position.y = 0.66;
    hold.rotation.z = -0.41;
    g.add(hold);
    put(hold, new TorusGeometry(0.45, 0.02, 10, 50, Math.PI), brass).rotation.z = Math.PI / 2 + Math.PI;
    // Rough outlines of the continents, on a grid of longitude and latitude.
    const land = painted(720, 360, (c) => {
        const sea = c.createLinearGradient(0, 0, 0, 360);
        sea.addColorStop(0, '#9fd3e6');
        sea.addColorStop(0.5, '#2f8fbe');
        sea.addColorStop(1, '#9fd3e6');
        c.fillStyle = sea;
        c.fillRect(0, 0, 720, 360);
        const shapes: [string, number[]][] = [
            ['#d9b35c', [-17, 15, -10, 30, 10, 37, 32, 31, 43, 11, 51, 11, 40, -5, 35, -20, 25, -34, 18, -34, 12, -15, 8, 4, -8, 5]],
            ['#8fb35a', [-10, 37, -9, 43, 3, 50, 10, 58, 5, 62, 25, 71, 60, 69, 100, 77, 140, 73, 178, 68, 160, 60, 140, 52, 130, 42, 121, 38, 121, 28, 108, 20, 105, 10, 100, 14, 98, 8, 94, 18, 90, 22, 80, 14, 77, 8, 72, 20, 66, 25, 57, 26, 58, 22, 45, 13, 35, 28, 36, 36, 27, 37, 22, 37, 15, 40, 8, 44, 0, 39]],
            ['#c9a04f', [114, -22, 122, -18, 131, -12, 142, -11, 153, -26, 147, -38, 138, -34, 130, -32, 116, -35]],
            ['#7aa653', [-168, 66, -130, 70, -85, 70, -62, 58, -55, 50, -70, 43, -81, 27, -90, 30, -97, 26, -88, 16, -78, 8, -95, 16, -106, 22, -117, 33, -124, 46, -150, 60]],
            ['#86b25a', [-78, 8, -62, 10, -50, 0, -35, -7, -40, -22, -57, -36, -66, -45, -70, -54, -75, -45, -71, -20, -81, -5]],
            ['#eef3f1', [-55, 60, -22, 70, -20, 80, -60, 82, -70, 76]],
        ]; // prettier-ignore
        for (const [tone, points] of shapes) {
            c.fillStyle = tone;
            c.beginPath();
            for (let i = 0; i < points.length; i += 2) c.lineTo((points[i] + 180) * 2, (90 - points[i + 1]) * 2);
            c.fill();
        }
        c.fillStyle = '#f2f7f7';
        c.fillRect(0, 338, 720, 22);
        c.strokeStyle = 'rgb(255 255 255 / .3)';
        for (let x = 0; x < 720; x += 60) c.strokeRect(x, -5, 60, 370);
        for (let y = 0; y < 360; y += 60) c.strokeRect(-5, y, 730, 60);
        // Bangladesh, in the flag's red.
        c.fillStyle = '#d8232f';
        c.beginPath();
        c.arc((90 + 180) * 2, (90 - 24) * 2, 7, 0, 7);
        c.fill();
    });
    const ball = put(
        hold,
        new SphereGeometry(0.41, 48, 32),
        new MeshPhysicalMaterial({ map: land, roughness: 0.4, clearcoat: 0.6 }),
    );
    ball.rotation.y = -2.9;
    ball.name = 'spin';
    return g;
}

function flask(color: string) {
    const g = new Group();
    const fluid = new MeshPhysicalMaterial({ color, roughness: 0.1, transparent: true, opacity: 0.86, clearcoat: 1 });
    put(
        g,
        turned([
            [0, 0.02],
            [0.31, 0.02],
            [0.335, 0.05],
            [0.2, 0.36],
            [0, 0.36],
        ]),
        fluid,
    ).castShadow = true;
    put(
        g,
        turned([
            [0, 0],
            [0.33, 0],
            [0.36, 0.045],
            [0.1, 0.62],
            [0.1, 0.92],
            [0.13, 0.94],
        ]),
        glass(),
    );
    const air = matte('#ffffff', 0.1, { transparent: true, opacity: 0.6 });
    for (let i = 0; i < 6; i++) {
        const b = put(g, new SphereGeometry(0.02 + (i % 3) * 0.008, 10, 8), air);
        b.name = 'bubble';
        b.userData.at = i / 6;
    }
    return g;
}

function tubes() {
    const g = new Group();
    const wood = matte('#ffffff', 0.7, { map: grain('#b07a42', '#5b3513') });
    put(g, new BoxGeometry(0.95, 0.06, 0.24), wood, 0, 0.03, 0);
    put(g, new BoxGeometry(0.95, 0.05, 0.24), wood, 0, 0.45, 0);
    for (const x of [-0.45, 0.45]) put(g, new BoxGeometry(0.05, 0.45, 0.22), wood, x, 0.24, 0);
    ['#d8343f', '#2f7fe0', '#2ba65a', '#f0a21c'].forEach((color, i) => {
        const x = -0.29 + i * 0.193;
        const tall = 0.2 + ((i * 37) % 11) * 0.018;
        put(
            g,
            new CylinderGeometry(0.048, 0.048, tall, 14),
            new MeshPhysicalMaterial({ color, roughness: 0.1, clearcoat: 1 }),
            x,
            0.07 + tall / 2,
            0,
        );
        put(g, new CylinderGeometry(0.058, 0.055, 0.62, 16, 1, true), glass(), x, 0.37, 0);
    });
    return g;
}

function atom() {
    const g = new Group();
    const core = new Group();
    core.position.y = 0.72;
    core.name = 'atom';
    g.add(core);
    put(
        g,
        turned([
            [0, 0],
            [0.2, 0],
            [0.2, 0.03],
            [0.02, 0.06],
            [0.014, 0.7],
            [0, 0.7],
        ]),
        metal('#aeb4ba'),
    );
    for (let i = 0; i < 9; i++) {
        const a = i * 2.4;
        const y = 1 - (i / 8) * 2;
        const r = Math.sqrt(1 - y * y) * 0.085;
        const color = i % 2 ? '#d5332b' : '#2f62c9';
        put(
            core,
            new IcosahedronGeometry(0.066, 3),
            new MeshPhysicalMaterial({ color, roughness: 0.25, clearcoat: 1 }),
            Math.cos(a) * r,
            y * 0.085,
            Math.sin(a) * r,
        );
    }
    for (let i = 0; i < 3; i++) {
        const ring = new Group();
        ring.rotation.set(1.25, 0, (i * Math.PI) / 3, 'ZXY');
        core.add(ring);
        put(ring, new TorusGeometry(0.42, 0.008, 8, 70), metal('#d2a23a', 0.2));
        const e = put(
            ring,
            new SphereGeometry(0.042, 18, 12),
            new MeshPhysicalMaterial({ color: '#f3b41f', roughness: 0.2, clearcoat: 1 }),
        );
        e.name = 'electron';
        e.userData.at = i * 2.1;
    }
    return g;
}

function ball() {
    const g = new Group();
    const skin = painted(512, 256, (c) => {
        c.fillStyle = '#f8f6ef';
        c.fillRect(0, 0, 512, 256);
        c.fillStyle = '#1d211f';
        for (const [row, n, shift] of [
            [14, 1, 0],
            [84, 5, 0],
            [172, 5, 51],
            [242, 1, 0],
        ])
            for (let i = 0; i < n; i++) {
                const x = n === 1 ? 256 : i * 102.4 + shift + 26;
                c.beginPath();
                if (n === 1) c.rect(0, row - 16, 512, 32);
                else
                    for (let k = 0; k < 5; k++)
                        c.lineTo(x + Math.sin(k * 1.2566) * 26, row - Math.cos(k * 1.2566) * 22);
                c.fill();
            }
    });
    const b = put(
        g,
        new SphereGeometry(0.27, 36, 24),
        new MeshPhysicalMaterial({ map: skin, roughness: 0.45, clearcoat: 0.4 }),
        0,
        0.27,
        0,
    );
    b.rotation.set(0.4, 0.5, 0.2);
    return g;
}

function briefcase() {
    const g = new Group();
    const leather = matte('#6a3516', 0.45, { bumpMap: cloth(), bumpScale: 0.8 });
    const brass = metal('#d3a13a', 0.25);
    put(g, new RoundedBoxGeometry(1.0, 0.68, 0.28, 4, 0.05), leather, 0, 0.34, 0);
    put(g, new BoxGeometry(1.01, 0.018, 0.285), matte('#2a1408', 0.7), 0, 0.46, 0);
    for (const x of [-0.27, 0.27]) put(g, new BoxGeometry(0.1, 0.13, 0.03), brass, x, 0.45, 0.145);
    put(g, wire([-0.17, 0.66, 0], [0, 0.98, 0], [0.17, 0.66, 0], 0.024), leather);
    return g;
}

/** A sheet of the answer paper every board exam uses, some bubbles filled in. */
function answers() {
    const g = new Group();
    const print = painted(360, 480, (c) => {
        c.fillStyle = '#fffaf0';
        c.fillRect(0, 0, 360, 480);
        c.strokeStyle = '#c2412a';
        c.lineWidth = 3;
        c.strokeRect(14, 14, 332, 452);
        c.lineWidth = 2.5;
        for (let y = 0; y < 13; y++)
            for (let x = 0; x < 8; x++) {
                c.beginPath();
                c.arc(48 + x * 34 + (x > 3 ? 26 : 0), 52 + y * 32, 11, 0, 7);
                c.stroke();
                if (x % 4 === (y * 7 + (x > 3 ? 2 : 1)) % 4) {
                    c.fillStyle = '#262a29';
                    c.fill();
                }
            }
    });
    put(
        g,
        new BoxGeometry(0.98, 0.035, 1.28),
        matte('#ffffff', 0.7, { map: grain('#a9743d', '#5c3613') }),
        0,
        0.018,
        0,
    );
    const paper = put(g, new BoxGeometry(0.88, 0.008, 1.16), matte('#ffffff', 0.9, { map: print }), 0, 0.04, 0.03);
    paper.castShadow = false;
    put(g, new BoxGeometry(0.34, 0.05, 0.09), metal('#b9bec4'), 0, 0.06, -0.58);
    return g;
}

const lay = (thing: Object3D, x: number, y: number, z: number, turn = 0, size = 1) => {
    thing.position.set(x, y, z);
    thing.rotation.y = turn;
    thing.scale.multiplyScalar(size);
    return thing;
};

/** What lies around the books, for each class or exam. */
export function belongings(level: Level): Object3D[] {
    switch (level) {
        case 'primary':
            return [
                lay(letterBlock('ক', '#c8281e'), -1.62, 0, 0.72, 0.35),
                lay(letterBlock('অ', '#0b6b4e'), -1.6, 0.5, 0.7, -0.2),
                lay(letterBlock('A', '#1f5fc4'), -1.42, 0, 1.45, -0.35),
                lay(pencil('#f0a81c'), 0.55, 0, 1.62, 0.25),
                lay(ball(), 1.75, 0, 0.75),
            ];
        case 'middle':
            return [
                lay(globe(), -1.72, 0, 0.75, 0, 1.15),
                lay(ball(), 1.72, 0, 0.85),
                lay(pencil('#1f5fc4'), 0.35, 0, 1.62, 0.2),
            ];
        case 'ssc':
            return [
                lay(flask('#2f7fe0'), -1.72, 0, 0.72, 0, 1.12),
                lay(tubes(), 1.78, 0, 0.55, -0.35),
                lay(pencil('#f0a81c'), 0.2, 0, 1.62, 0.18),
            ];
        case 'hsc':
            return [
                lay(atom(), -1.75, 0, 0.6, 0, 1.2),
                lay(flask('#b03ad0'), 1.68, 0, 0.72, 0, 1.05),
                lay(pencil('#0b6b4e'), 0.2, 0, 1.62, 0.18),
            ];
        case 'admission':
            return [
                lay(answers(), -1.72, 0, 1.0, 0.45),
                lay(atom(), 1.8, 0, 0.45, 0, 1.1),
                lay(pencil('#c8281e'), 0.2, 0, 1.62, 0.16),
            ];
        case 'jobs':
            return [
                lay(briefcase(), -1.78, 0, 0.7, 0.4),
                lay(globe(), 1.76, 0, 0.6, 0, 1.05),
                lay(answers(), 0.15, 0, 1.75, 0.12, 0.85),
            ];
    }
}

/** Moves the parts of a thing that never stay still. */
export function enliven(things: Object3D[], time: number) {
    for (const thing of things)
        thing.traverse((o) => {
            if (o.name === 'spin') o.rotation.y = -2.9 + time * 0.25;
            else if (o.name === 'atom') o.rotation.y = time * 0.4;
            else if (o.name === 'electron') {
                const a = o.userData.at + time * 2.2;
                o.position.set(Math.cos(a) * 0.42, Math.sin(a) * 0.42, 0);
            } else if (o.name === 'bubble') {
                const at = (o.userData.at + time * 0.28) % 1;
                o.position.set(
                    Math.sin(o.userData.at * 40) * 0.13 * (1 - at * 0.5),
                    0.04 + at * 0.31,
                    Math.cos(o.userData.at * 23) * 0.13,
                );
            }
        });
}
