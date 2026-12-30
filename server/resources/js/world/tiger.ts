import {
    BoxGeometry,
    CapsuleGeometry,
    Color,
    CylinderGeometry,
    Group,
    type IUniform,
    MathUtils,
    MeshPhysicalMaterial,
    type Object3D,
    SphereGeometry,
    TorusGeometry,
    Vector3,
} from 'three';
import type { Mood } from '@/components/home/Stage';
import { ball, type Coat, furry, join, limb, press, skin } from './body';
import { breathe, cloth, glass, matte, metal, painted, put, turned, wire } from './kit';

const orange = new Color('#e9801f');
const deep = new Color('#c95f10');
const cream = new Color('#fff1da');
const dark = new Color('#23150d');

const { smoothstep, clamp, damp, lerp } = MathUtils;
/** 1 on a line at c that is w wide, 0 away from it. */
const band = (v: number, c: number, w: number) => 1 - smoothstep(Math.abs(v - c), w * 0.65, w);

const headCoat: Coat = (x, y, z, out) => {
    const side = Math.abs(x);
    out.copy(orange).lerp(deep, smoothstep(-z, -0.2, 0.6) * 0.5);
    const front = smoothstep(z, -0.05, 0.3);
    const muzzle = 1 - smoothstep(Math.hypot(side * 0.9, (y - 0.36) * 1.15, (z - 0.62) * 0.9), 0.3, 0.38);
    const cheek = (1 - smoothstep(Math.hypot(side - 0.5, y - 0.26, z - 0.2), 0.2, 0.34)) * 0.95;
    const brow = 1 - smoothstep(Math.hypot((side - 0.29) * 0.9, (y - 0.95) * 1.35), 0.07, 0.14);
    const chin = 1 - smoothstep(y, 0.12, 0.24);
    out.lerp(cream, Math.max(muzzle, cheek, brow * front, chin * front));

    let stripe = 0;
    // Up the forehead, thin at the nose and wide on top.
    const up = smoothstep(y, 0.88, 1.02) * smoothstep(z, -0.55, 0.0);
    stripe = Math.max(
        stripe,
        up * band(x, 0, 0.055),
        up * smoothstep(y, 0.98, 1.05) * band(side, 0.17 + (y - 1) * 0.25, 0.048),
    );
    stripe = Math.max(stripe, front * band(y, 1.0 + side * 0.25, 0.03) * band(side, 0.0, 0.2));
    // Around the cheeks, pointed towards the face.
    const round = smoothstep(side, 0.5 - smoothstep(z, 0.2, -0.3) * 0.5, 0.68);
    for (const at of [0.24, 0.47, 0.7, 0.93])
        stripe = Math.max(stripe, round * band(y + z * 0.16 - side * 0.1, at, 0.052) * (1 - muzzle));
    // Ears: dark rims and backs, cream inside.
    const ear = 1 - smoothstep(Math.hypot(side - 0.56, y - 1.17), 0.2, 0.32);
    if (ear > 0 && y > 1.02 && side > 0.32) {
        const inner = 1 - smoothstep(Math.hypot(side - 0.55, y - 1.15), 0.09, 0.15);
        stripe = z < -0.07 ? ear : Math.max(stripe * 0.2, smoothstep(Math.hypot(side - 0.55, y - 1.14), 0.17, 0.21));
        out.lerp(z < -0.07 ? dark : cream, z < -0.07 ? ear : inner);
    }
    out.lerp(dark, clamp(stripe, 0, 1));

    const eye = Math.hypot(side - 0.29, y - 0.7);
    out.lerp(dark, (1 - smoothstep(eye, 0.17, 0.2)) * front);
    if (eye < 0.17 && z > 0.3) return 0;
    const nose = Math.hypot(x * 0.8, y - 0.53);
    if (nose < 0.1 && z > 0.7) return 0.002;
    return lerp(0.1, 0.02, Math.max(muzzle, front * 0.6)) + cheek * 0.045 * (1 - muzzle);
};

const trunkCoat: Coat = (x, y, z, out) => {
    const side = Math.abs(x);
    out.copy(orange);
    const belly = (1 - smoothstep(Math.hypot(side * 1.15, (y - 0.78) * 0.62), 0.27, 0.42)) * smoothstep(z, 0.05, 0.26);
    const foot = smoothstep(z, 0.5, 0.62) * (1 - smoothstep(y, 0.2, 0.3));
    out.lerp(cream, Math.max(belly, foot * 0.85));
    const wave = Math.sin(x * 9) * 0.05 + Math.sin(z * 7) * 0.04;
    let stripe = 0;
    for (const at of [0.42, 0.62, 0.82, 1.02, 1.22]) stripe = Math.max(stripe, band(y + wave, at, 0.05));
    out.lerp(dark, stripe * (1 - belly) * (1 - foot) * (y < 0.3 ? 0 : 1));
    return 0.085 - foot * 0.04;
};

const armCoat: Coat = (x, y, z, out) => {
    out.copy(orange);
    const paw = 1 - smoothstep(y, -0.84, -0.68);
    out.lerp(cream, paw);
    let stripe = 0;
    for (const at of [-0.12, -0.32, -0.52])
        stripe = Math.max(stripe, band(y + Math.sin(x * 12 + z * 8) * 0.03, at, 0.04));
    out.lerp(dark, stripe * (1 - paw));
    return 0.07 - paw * 0.03;
};

const headShape = () => {
    const pair = (cx: number, cy: number, cz: number, rx: number, ry: number, rz: number) => [
        ball(cx, cy, cz, rx, ry, rz),
        ball(-cx, cy, cz, rx, ry, rz),
    ];
    let head = join(
        0.16,
        ball(0, 0.64, 0.0, 0.74, 0.62, 0.62),
        ...pair(0.4, 0.4, 0.14, 0.34, 0.31, 0.36),
        ball(0, 0.5, 0.48, 0.24, 0.22, 0.3),
        ...pair(0.13, 0.4, 0.63, 0.18, 0.15, 0.17),
        ball(0, 0.25, 0.54, 0.16, 0.12, 0.14),
    );
    const ear = join(0.1, ...pair(0.56, 1.15, -0.04, 0.23, 0.26, 0.11));
    head = join(0.12, head, press(0.05, ear, join(0.01, ...pair(0.56, 1.17, 0.1, 0.14, 0.17, 0.12))));
    return press(0.06, head, join(0.01, ...pair(0.29, 0.7, 0.62, 0.14, 0.15, 0.14)));
};

const trunkShape = () =>
    join(
        0.2,
        ball(0, 0.68, 0, 0.56, 0.66, 0.48),
        ball(0, 1.12, 0.06, 0.42, 0.4, 0.36),
        ball(0.42, 0.32, 0.1, 0.27, 0.31, 0.38),
        ball(-0.42, 0.32, 0.1, 0.27, 0.31, 0.38),
        ball(0.45, 0.14, 0.52, 0.17, 0.14, 0.27),
        ball(-0.45, 0.14, 0.52, 0.17, 0.14, 0.27),
    );

const armShape = () => join(0.1, limb([0, 0, 0], [0, -0.72, 0], 0.17, 0.13), ball(0, -0.84, 0.06, 0.175, 0.14, 0.21));

const poses: Record<Mood, { pitch: number; roll: number; arms: number; mouth: number; lid: number; brow: number }> = {
    idle: { pitch: 0, roll: 0, arms: 0, mouth: 0.15, lid: 0.12, brow: 0 },
    think: { pitch: 0.05, roll: 0.13, arms: 0, mouth: 0, lid: 0.16, brow: 0.1 },
    happy: { pitch: -0.16, roll: -0.06, arms: 1, mouth: 1, lid: 0.3, brow: -0.1 },
    proud: { pitch: -0.2, roll: 0.05, arms: 1, mouth: 1, lid: 0.35, brow: -0.1 },
    oops: { pitch: 0.24, roll: -0.12, arms: 0, mouth: -0.6, lid: 0.42, brow: 0.45 },
};

function irisTexture() {
    return painted(256, 256, (c) => {
        // The middle of the picture sits at the front of the eye.
        c.fillStyle = '#fdf7ec';
        c.fillRect(0, 0, 256, 256);
        const round = c.createRadialGradient(128, 128, 8, 128, 128, 82);
        round.addColorStop(0, '#ffcf57');
        round.addColorStop(0.55, '#d98a14');
        round.addColorStop(0.92, '#6e3c06');
        round.addColorStop(1, '#2a1606');
        c.fillStyle = round;
        c.beginPath();
        c.arc(128, 128, 82, 0, 7);
        c.fill();
        c.strokeStyle = 'rgb(80 40 0 / .35)';
        for (let i = 0; i < 60; i++) {
            const a = (i / 60) * Math.PI * 2;
            c.beginPath();
            c.moveTo(128 + Math.cos(a) * 44, 128 + Math.sin(a) * 44);
            c.lineTo(128 + Math.cos(a) * (66 + (i % 3) * 6), 128 + Math.sin(a) * (66 + (i % 3) * 6));
            c.stroke();
        }
        c.fillStyle = '#0c0603';
        c.beginPath();
        c.arc(128, 128, 50, 0, 7);
        c.fill();
    });
}

/** What the tiger wears for each class or exam. */
function dress(level: string, head: Object3D, trunk: Object3D) {
    const worn: Object3D[] = [];
    const on = (parent: Object3D) => {
        const g = new Group();
        parent.add(g);
        worn.push(g);
        return g;
    };
    if (level === 'jobs') {
        const g = on(trunk);
        const silk = matte('#a3221c', 0.45);
        const shirt = matte('#fbfbf8', 0.8);
        put(g, new TorusGeometry(0.35, 0.07, 10, 40), shirt, 0, 1.36, 0.06).rotation.x = Math.PI / 2 - 0.12;
        put(g, new BoxGeometry(0.13, 0.11, 0.09), silk, 0, 1.3, 0.53);
        const tie = put(
            g,
            turned(
                [
                    [0, 0],
                    [0.13, 0.13],
                    [0.055, 0.66],
                    [0, 0.66],
                ],
                4,
            ),
            silk,
            0,
            0.6,
            0.6,
        );
        tie.scale.z = 0.3;
        tie.rotation.x = -0.06;
    } else {
        // A school scarf in the flag's green, with a red edge.
        const g = on(trunk);
        const wool = matte(level === 'primary' ? '#c8281e' : '#0a6b4b', 0.95, { bumpMap: cloth(), bumpScale: 2 });
        const edge = matte(level === 'primary' ? '#f6d255' : '#d0342c', 0.95);
        put(g, new TorusGeometry(0.36, 0.11, 12, 40), wool, 0, 1.35, 0.06).rotation.x = Math.PI / 2 - 0.12;
        const end = put(g, new BoxGeometry(0.2, 0.52, 0.07, 1, 4, 1), wool, 0.2, 1.07, 0.46);
        end.rotation.set(-0.1, 0.25, 0.12);
        put(end, new BoxGeometry(0.205, 0.07, 0.075), edge, 0, -0.2, 0);
    }
    if (level === 'ssc' || level === 'hsc' || level === 'jobs') {
        const g = on(head);
        const frame = metal(level === 'jobs' ? '#4a4d52' : '#c08a2c', 0.25);
        for (const side of [-1, 1]) {
            const ring = put(g, new TorusGeometry(0.225, 0.019, 10, 44), frame, side * 0.29, 0.69, 0.76);
            ring.rotation.y = side * 0.16;
            const lens = put(ring, new CylinderGeometry(0.22, 0.22, 0.008, 32), glass(0xffffff, 0.05));
            lens.rotation.x = Math.PI / 2;
            put(g, wire([side * 0.51, 0.7, 0.7], [side * 0.8, 0.74, 0.55], [side * 0.76, 0.74, 0.1], 0.016), frame);
        }
        put(g, wire([-0.08, 0.72, 0.8], [0, 0.77, 0.87], [0.08, 0.72, 0.8], 0.016), frame);
    }
    if (level === 'admission') {
        const g = on(head);
        g.position.set(0, 1.22, -0.05);
        g.rotation.set(-0.1, 0.35, -0.08);
        const felt = matte('#181d2b', 0.9, { bumpMap: cloth(), bumpScale: 1 });
        put(g, new CylinderGeometry(0.42, 0.47, 0.26, 40), felt);
        put(g, new BoxGeometry(1.15, 0.045, 1.15), felt, 0, 0.15, 0);
        const gold = matte('#e5a51f', 0.5);
        put(g, new CylinderGeometry(0.045, 0.045, 0.04, 16), gold, 0, 0.19, 0);
        put(g, wire([0, 0.19, 0], [0.4, 0.21, 0.3], [0.585, 0.17, 0.5], 0.014), gold);
        const tassel = put(g, new CylinderGeometry(0.018, 0.05, 0.4, 10), gold, 0.59, -0.03, 0.5);
        tassel.name = 'tassel';
    }
    if (level === 'primary' || level === 'middle') {
        // A school bag, its straps over the shoulders.
        const g = on(trunk);
        const canvas = matte(level === 'primary' ? '#2f6bd0' : '#c8432b', 0.9, { bumpMap: cloth(), bumpScale: 2 });
        const bag = put(g, new CapsuleGeometry(0.42, 0.34, 8, 24), canvas, 0, 0.85, -0.56);
        bag.scale.set(1.05, 1, 0.55);
        for (const side of [-1, 1])
            put(g, wire([side * 0.33, 1.32, -0.3], [side * 0.44, 1.5, 0.32], [side * 0.45, 0.8, 0.34], 0.045), canvas);
    }
    return worn;
}

/** The Prostuti tiger: a cub with real fur that watches, blinks, breathes and reacts. */
export async function makeTiger(layers: number, cell: number, wind: IUniform<number>) {
    const root = new Group();
    const scratch = new Color();
    const fur = (shape: ReturnType<typeof headShape>, c: number[], b: number[], coat: Coat, size = cell) =>
        furry(skin(shape, c, b, size), coat, scratch, layers, wind);

    const trunk = fur(trunkShape(), [0, 0.76, 0.1], [0.78, 0.82, 0.76], trunkCoat);
    root.add(trunk);
    const toe = matte('#3a2418', 0.8);
    for (const x of [-0.45, 0.45])
        for (const i of [-1, 1]) {
            const line = put(root, new CapsuleGeometry(0.008, 0.07, 2, 6), toe, x + i * 0.055, 0.17, 0.82);
            line.rotation.x = 0.5;
        }

    await breathe();
    const head = new Group();
    head.position.set(0, 1.36, 0.08);
    head.scale.setScalar(1.06);
    head.add(fur(headShape(), [0, 0.66, 0.08], [0.88, 0.82, 0.8], headCoat));
    root.add(head);

    const wet = (color: string) =>
        new MeshPhysicalMaterial({ color, roughness: 0.28, clearcoat: 1, clearcoatRoughness: 0.12 });
    const nose = put(head, new SphereGeometry(0.1, 24, 18), wet('#b5564c'), 0, 0.535, 0.835);
    nose.scale.set(1.12, 0.72, 0.62);
    const iris = irisTexture();
    const eyes = [-1, 1].map((side) => {
        const g = new Group();
        g.position.set(side * 0.29, 0.695, 0.5);
        head.add(g);
        const eye = put(
            g,
            new SphereGeometry(0.18, 32, 24, 0, Math.PI, 0, Math.PI),
            new MeshPhysicalMaterial({ map: iris, roughness: 0.12, clearcoat: 1, clearcoatRoughness: 0.03 }),
        );
        eye.castShadow = false;
        const lids = [1, -1].map((up) => {
            const hold = new Group();
            g.add(hold);
            const lid = put(
                hold,
                new SphereGeometry(0.192, 28, 12, 0, Math.PI * 2, 0, Math.PI / 2),
                matte(up > 0 ? '#d9741b' : '#f5dfc4', 0.95),
            );
            lid.castShadow = false;
            if (up < 0) lid.rotation.x = Math.PI;
            return hold;
        });
        return { eye, lids };
    });
    const ink = matte('#2a1710', 0.7);
    put(head, new CapsuleGeometry(0.01, 0.07, 2, 8), ink, 0, 0.445, 0.85);
    const smile = new Group();
    smile.position.set(0, 0.4, 0.845);
    head.add(smile);
    for (const side of [-1, 1])
        put(smile, wire([0, 0, 0.015], [side * 0.1, -0.09, 0.03], [side * 0.21, 0.015, -0.03], 0.0125), ink);
    const open = new Group();
    open.position.set(0, 0.365, 0.785);
    head.add(open);
    const mouth = put(open, new SphereGeometry(0.15, 28, 20), matte('#4d0f10', 0.6));
    mouth.scale.set(1.1, 0.95, 0.72);
    const tongue = put(open, new SphereGeometry(0.1, 20, 14), wet('#e0686c'), 0, -0.065, 0.055);
    tongue.scale.set(0.95, 0.55, 0.7);
    for (const side of [-1, 1]) {
        const tooth = put(open, new CylinderGeometry(0.02, 0.004, 0.06, 8), wet('#fffaf0'), side * 0.075, 0.075, 0.105);
        tooth.castShadow = false;
    }
    const hair = matte('#fffdf6', 0.5);
    for (const side of [-1, 1])
        for (let i = 0; i < 3; i++)
            put(
                head,
                wire(
                    [side * 0.2, 0.42 - i * 0.045, 0.74],
                    [side * 0.45, 0.47 - i * 0.07, 0.78],
                    [side * 0.74, 0.44 - i * 0.12, 0.62],
                    0.0042,
                    10,
                    4,
                ),
                hair,
            ).castShadow = false;

    await breathe();
    const arms = [-1, 1].map((side) => {
        const hold = new Group();
        hold.position.set(side * 0.38, 1.06, 0.2);
        hold.add(fur(armShape(), [0, -0.4, 0.02], [0.24, 0.64, 0.32], armCoat, cell * 0.85));
        root.add(hold);
        return hold;
    });

    // The tail is a chain, so it swings like one.
    const tail: Object3D[] = [];
    let last: Object3D = root;
    for (let i = 0; i < 12; i++) {
        const bone = new Group();
        bone.position.set(0, i ? 0.13 : 0.2, i ? 0 : -0.42);
        last.add(bone);
        const coat: Coat = (_x, _y, _z, out) => {
            out.copy(i % 3 === 2 || i === 11 ? dark : orange);
            return 0.06;
        };
        const r = 0.095 - i * 0.002;
        bone.add(furry(new SphereGeometry(r, 12, 10), coat, scratch, Math.min(layers, 10), wind));
        tail.push(bone);
        last = bone;
    }

    let worn: Object3D[] = [];
    let mood: Mood = 'idle';
    const now = { ...poses.idle };
    const look = new Vector3();
    let blink = 2;
    let shake = 0;

    return {
        root,
        dress(level: string) {
            for (const g of worn) g.removeFromParent();
            worn = dress(level, head, trunk);
        },
        feel(next: Mood) {
            if (next === 'oops' && mood !== 'oops') shake = 1;
            mood = next;
        },
        /** aim: where to look, as sideways and up angles. air: how fast it is rising, for the ears and arms. */
        update(time: number, dt: number, aim: { x: number; y: number }, air: number) {
            const goal = poses[mood];
            for (const key of Object.keys(now) as (keyof typeof now)[]) now[key] = damp(now[key], goal[key], 7, dt);
            look.x = damp(look.x, aim.x, 5, dt);
            look.y = damp(look.y, aim.y, 5, dt);
            shake = Math.max(0, shake - dt * 1.4);

            const breath = Math.sin(time * 1.9);
            trunk.scale.set(1 + breath * 0.008, 1 + breath * 0.012, 1 + breath * 0.016);
            head.position.y = 1.36 + breath * 0.012;
            head.rotation.set(
                now.pitch - look.y * 0.5 + Math.sin(time * 0.7) * 0.02,
                look.x * 0.75 + Math.sin(shake * 18) * shake * 0.35,
                now.roll + Math.sin(time * 0.53) * 0.03 - look.x * 0.08,
            );

            blink -= dt;
            if (blink < -0.16) blink = 1.8 + ((time * 7.3) % 3.4);
            const shut = blink < 0 ? Math.sin((-blink / 0.16) * Math.PI) : 0;
            for (const { eye, lids } of eyes) {
                eye.rotation.set(-look.y * 0.4, look.x * 0.35, 0);
                const closed = lerp(now.lid, 1, shut);
                lids[0].rotation.x = lerp(-0.95, 0.12, closed);
                lids[1].rotation.x = lerp(0.95, 0.1, closed * 0.75);
                lids[0].rotation.z = 0;
            }
            open.scale.setScalar(Math.max(0.001, clamp(now.mouth, 0, 1)));
            open.visible = now.mouth > 0.05;
            smile.scale.y = clamp(now.mouth < 0 ? now.mouth * 1.6 : 1, -1, 1) || 0.01;
            smile.position.y = now.mouth < 0 ? 0.35 : 0.4;

            arms.forEach((arm, i) => {
                const side = i ? 1 : -1;
                const up = clamp(now.arms + Math.max(0, air) * 0.12, 0, 1);
                const wave = Math.sin(time * 9 + i * 1.4) * 0.16 * now.arms;
                arm.rotation.set(lerp(-0.12, -0.5, up), 0, side * lerp(0.0, 2.5, up) + wave);
            });
            tail.forEach((bone, i) => {
                const flick = Math.sin(time * 1.6 - i * 0.42);
                bone.rotation.z = flick * (0.05 + i * 0.012) + (i < 5 ? -0.26 : 0.17);
                bone.rotation.x = i === 0 ? -0.6 : i < 6 ? 0.06 : -0.02;
            });
            const tassel = head.getObjectByName('tassel');
            if (tassel) tassel.rotation.z = Math.sin(time * 2) * 0.08 + look.x * 0.3 - air * 0.04;
        },
    };
}
