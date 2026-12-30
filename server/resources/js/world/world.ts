import {
    ACESFilmicToneMapping,
    BackSide,
    BufferAttribute,
    BufferGeometry,
    CircleGeometry,
    Color,
    DirectionalLight,
    DynamicDrawUsage,
    Fog,
    Group,
    HemisphereLight,
    InstancedMesh,
    type IUniform,
    Line,
    LineBasicMaterial,
    MathUtils,
    Mesh,
    MeshStandardMaterial,
    type Object3D,
    PCFSoftShadowMap,
    PerspectiveCamera,
    PMREMGenerator,
    PointLight,
    Points,
    PointsMaterial,
    Scene,
    ShaderMaterial,
    SphereGeometry,
    Sprite,
    SpriteMaterial,
    Vector3,
    WebGLRenderer,
} from 'three';
import type { Mood } from '@/components/home/Stage';
import { breathe, dice, painted } from './kit';
import { ground, lantern, makeLand } from './land';
import { belongings, book, enliven, type Level, makeBook } from './things';
import { makeTiger } from './tiger';

const { damp, lerp, clamp, smoothstep } = MathUtils;

export interface Study {
    level: Level;
    /** The names on the spines, from the bottom up; they start again when the tower grows past the last one. */
    titles: string[];
}

export interface WorldOptions {
    canvas: HTMLCanvasElement;
    /** Fills the window behind the page. */
    host: HTMLElement;
    /**
     * The page. Its sections with data-look are the stops of the camera, from top to bottom. A "tower" stop has a
     * data-frame box, where the tower stands and which it follows as the page moves, and data-books, how many books lie
     * under the tiger before it has earned any.
     */
    page: HTMLElement;
    study: Study;
    dark: boolean;
    /** A phone: fewer blades of grass and hairs. */
    light: boolean;
    /** Nothing moves by itself, and the camera cuts from stop to stop. */
    still: boolean;
    /** Called once the first picture is on the canvas. */
    onReady: () => void;
    /** Called if the device is too slow for this, or takes the graphics chip away, as phones do without memory. */
    onLost: () => void;
}

interface Laid {
    group: Object3D;
    /** When it was sent off, or began to slide in. */
    since: number;
    from: number;
    leaving: boolean;
    y: number;
    drop: number;
}

/** The light that everything reflects: a sky with a sun over a green field, or a night with a moon. */
function sky(renderer: WebGLRenderer, dark: boolean) {
    const scene = new Scene();
    const material = new ShaderMaterial({
        side: BackSide,
        uniforms: {
            top: { value: new Color(dark ? '#0a1f2b' : '#4f8fbd') },
            low: { value: new Color(dark ? '#23495a' : '#cda66a') },
            soil: { value: new Color(dark ? '#0b1a10' : '#2f4419') },
            sun: { value: new Color(dark ? '#9cc4ff' : '#fff0c4').multiplyScalar(dark ? 5 : 9) },
        },
        vertexShader:
            'varying vec3 way; void main() { way = position; gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.); }',
        fragmentShader: `varying vec3 way; uniform vec3 top; uniform vec3 low; uniform vec3 soil; uniform vec3 sun;
            void main() {
                vec3 d = normalize(way);
                vec3 c = d.y > 0. ? mix(low, top, pow(d.y, .55)) : mix(low * .5, soil, min(1., -d.y * 5.));
                c += sun * smoothstep(.965, .99, dot(d, normalize(vec3(-.55, .62, .55))));
                float cloud = smoothstep(.45, .8, sin(d.x * 5. + 1.) * sin(d.z * 4.) + sin(d.x * 11. + d.z * 7.) * .35);
                c += cloud * smoothstep(.1, .5, d.y) * low * .6;
                gl_FragColor = vec4(c, 1.);
            }`,
    });
    const dome = new Mesh(new SphereGeometry(10, 32, 24), material);
    scene.add(dome);
    const maker = new PMREMGenerator(renderer);
    const map = maker.fromScene(scene, 0.02);
    maker.dispose();
    material.dispose();
    dome.geometry.dispose();
    return map;
}

function clouds(rich: boolean) {
    const group = new Group();
    const puffs = [1, 2, 3].map((seed) => {
        const roll = dice(seed * 7);
        return painted(256, 128, (c) => {
            for (let i = 0; i < 46; i++) {
                const a = roll() * Math.PI * 2;
                const r = roll() ** 0.6;
                const x = 128 + Math.cos(a) * r * 84;
                const y = 74 + Math.sin(a) * r * 24 - (1 - Math.abs(x - 128) / 90) * 16;
                const size = 16 + roll() * 26 * (1 - r * 0.6);
                const soft = c.createRadialGradient(x, y - size * 0.2, 0, x, y, size);
                soft.addColorStop(0, 'rgb(255 255 255 / .34)');
                soft.addColorStop(0.5, 'rgb(255 253 246 / .16)');
                soft.addColorStop(1, 'rgb(255 250 235 / 0)');
                c.fillStyle = soft;
                c.fillRect(x - size, y - size, size * 2, size * 2);
            }
        });
    });
    const roll = dice(31);
    for (let i = 0; i < (rich ? 9 : 5); i++) {
        const material = new SpriteMaterial({
            map: puffs[i % 3],
            transparent: true,
            depthWrite: false,
            fog: false,
            toneMapped: false,
        });
        const cloud = new Sprite(material);
        const size = 4.5 + roll() * 4;
        cloud.scale.set(size, size * 0.5, 1);
        cloud.position.set(-13 + i * 3.3, 4.4 + (i % 3) * 1.7 + roll(), -11 - roll() * 5);
        cloud.userData.speed = 0.05 + roll() * 0.06;
        group.add(cloud);
    }
    return group;
}

/** White egrets, crossing the sky in a loose line. */
function egrets() {
    const group = new Group();
    const wing = new BufferGeometry();
    wing.setAttribute(
        'position',
        new BufferAttribute(
            new Float32Array([0, 0, -0.07, 0.2, 0.02, -0.05, 0, 0, 0.07, 0.2, 0.02, 0.05, 0.46, 0, 0.06]),
            3,
        ),
    );
    wing.setIndex([0, 2, 1, 1, 2, 3, 1, 3, 4]);
    wing.computeVertexNormals();
    const white = new MeshStandardMaterial({ color: '#fffef8', roughness: 0.7, side: 2 });
    const body = new SphereGeometry(0.05, 10, 8).scale(1, 0.8, 3.4);
    for (let i = 0; i < 6; i++) {
        const bird = new Group();
        const wings = [1, -1].map((side) => {
            const w = new Mesh(wing, white);
            w.scale.x = side;
            bird.add(w);
            return w;
        });
        bird.add(new Mesh(body, white));
        bird.userData = { wings, at: i };
        bird.position.set(-Math.abs(i - 2) * 0.55, (i % 2) * 0.22, (i - 2) * 0.62);
        bird.rotation.y = Math.PI / 2;
        group.add(bird);
    }
    group.scale.setScalar(0.62);
    return group;
}

function kite() {
    const group = new Group();
    const paper = painted(128, 128, (c) => {
        c.fillStyle = '#d8232f';
        c.fillRect(0, 0, 128, 128);
        c.fillStyle = '#ffd23c';
        c.fillRect(0, 0, 64, 64);
        c.fillRect(64, 64, 64, 64);
        c.strokeStyle = '#7a1015';
        c.lineWidth = 3;
        c.strokeRect(0, 0, 128, 128);
    });
    const g = new BufferGeometry();
    g.setAttribute(
        'position',
        new BufferAttribute(new Float32Array([0, 0.5, 0, -0.42, 0, 0.06, 0, -0.5, 0, 0.42, 0, 0.06]), 3),
    );
    g.setAttribute('uv', new BufferAttribute(new Float32Array([0, 1, 0, 0, 1, 0, 1, 1]), 2));
    g.setIndex([0, 1, 2, 0, 2, 3]);
    g.computeVertexNormals();
    const sail = new Mesh(g, new MeshStandardMaterial({ map: paper, side: 2, roughness: 0.6 }));
    group.add(sail);
    const thread = new BufferGeometry();
    thread.setAttribute('position', new BufferAttribute(new Float32Array(25 * 3), 3).setUsage(DynamicDrawUsage));
    const line = new Line(thread, new LineBasicMaterial({ color: '#fffaf0', transparent: true, opacity: 0.55 }));
    line.frustumCulled = false;
    const tail = new BufferGeometry();
    tail.setAttribute('position', new BufferAttribute(new Float32Array(20 * 3), 3).setUsage(DynamicDrawUsage));
    const ribbon = new Line(tail, new LineBasicMaterial({ color: '#d8232f' }));
    ribbon.frustumCulled = false;
    const all = new Group();
    all.add(group, line, ribbon);
    return {
        group: all,
        update(t: number, y: number) {
            const x = 1.75 + Math.sin(t * 0.31) * 0.5;
            const h = y + Math.sin(t * 0.47) * 0.45;
            const z = -4.6;
            group.position.set(x, h, z);
            group.rotation.set(-0.25, 0.1, -0.35 + Math.sin(t * 1.1) * 0.18);
            const from = [5.4, ground(5.4, -6) + 0.3, -6];
            for (let i = 0; i < 25; i++) {
                const s = i / 24;
                const sag = Math.sin(s * Math.PI) * -0.7;
                thread.attributes.position.setXYZ(
                    i,
                    lerp(from[0], x, s),
                    lerp(from[1], h, s) + sag,
                    lerp(from[2], z, s),
                );
            }
            thread.attributes.position.needsUpdate = true;
            for (let i = 0; i < 20; i++) {
                const s = i / 19;
                tail.attributes.position.setXYZ(
                    i,
                    x - 0.17 - s * 0.55 + Math.sin(t * 4 - s * 8) * 0.12 * s,
                    h - 0.47 - s * 1.0,
                    z + Math.cos(t * 3 - s * 6) * 0.08 * s,
                );
            }
            tail.attributes.position.needsUpdate = true;
        },
    };
}

/** Specks in the air: seeds in the sun, fireflies in the dark. */
function specks(count: number) {
    const dot = painted(32, 32, (c) => {
        const soft = c.createRadialGradient(16, 16, 0, 16, 16, 16);
        soft.addColorStop(0, 'rgb(255 255 255 / 1)');
        soft.addColorStop(0.3, 'rgb(255 255 255 / .55)');
        soft.addColorStop(1, 'rgb(255 255 255 / 0)');
        c.fillStyle = soft;
        c.fillRect(0, 0, 32, 32);
    });
    const g = new BufferGeometry();
    g.setAttribute('position', new BufferAttribute(new Float32Array(count * 3), 3).setUsage(DynamicDrawUsage));
    const roll = dice(77);
    const seeds = Array.from({ length: count }, () => [roll() * 10 - 5, roll() * 4 + 0.2, roll() * 6 - 3, roll() * 6]);
    const points = new Points(g, new PointsMaterial({ map: dot, size: 0.09, transparent: true, depthWrite: false }));
    points.frustumCulled = false;
    return {
        points,
        update(t: number) {
            seeds.forEach(([x, y, z, a], i) =>
                g.attributes.position.setXYZ(
                    i,
                    x + Math.sin(t * 0.4 + a) * 0.7,
                    y + Math.sin(t * 0.7 + a * 2) * 0.4,
                    z + Math.cos(t * 0.3 + a) * 0.6,
                ),
            );
            g.attributes.position.needsUpdate = true;
        },
    };
}

/** Answer-sheet bubbles that burst out when an answer is right. */
function bubbles() {
    const count = 90;
    const mesh = new InstancedMesh(
        new CircleGeometry(0.075, 20),
        new MeshStandardMaterial({ side: 2, roughness: 0.5 }),
        count,
    );
    const tones = ['#1c2521', '#0f9d5c', '#e0452b', '#ffffff', '#ffb80f'].map((c) => new Color(c));
    const parts = Array.from({ length: count }, (_, i) => {
        mesh.setColorAt(i, tones[i % tones.length]);
        return { x: 0, y: 0, z: 0, vx: 0, vy: 0, vz: 0, spin: 0 };
    });
    mesh.frustumCulled = false;
    mesh.visible = false;
    const seat = new Group();
    let age = 9;
    return {
        mesh,
        burst(y: number) {
            age = 0;
            for (const p of parts) {
                const a = Math.random() * Math.PI * 2;
                const force = 1.2 + Math.random() * 2.4;
                Object.assign(p, { x: 0, y, z: 0.2, vx: Math.cos(a) * force, vz: Math.sin(a) * force * 0.7 });
                p.vy = 3.2 + Math.random() * 3.4;
                p.spin = Math.random() * 14 - 7;
            }
        },
        update(dt: number) {
            age += dt;
            mesh.visible = age < 3 && dt > 0;
            if (!mesh.visible) return;
            parts.forEach((p, i) => {
                p.vy -= 7.5 * dt;
                const drag = Math.exp(-dt * 1.1);
                p.vx *= drag;
                p.vz *= drag;
                p.vy = Math.max(p.vy, -2.4);
                p.x += p.vx * dt;
                p.y += p.vy * dt;
                p.z += p.vz * dt;
                seat.position.set(p.x, p.y, p.z);
                seat.rotation.set(age * p.spin, age * p.spin * 0.7, i);
                seat.scale.setScalar(clamp((3 - age) * 2, 0, 1));
                seat.updateMatrix();
                mesh.setMatrixAt(i, seat.matrix);
            });
            mesh.instanceMatrix.needsUpdate = true;
        },
    };
}

interface Look {
    at: [number, number, number];
    yaw: number;
    /** How high above the target the camera stands, as an angle. */
    lift: number;
    /** How far away it stands: near ones show depth, far ones look flat. */
    far: number;
    /** How much of the world fits in the window from top to bottom. */
    view: number;
    /** On a wide window, the side that the text leaves free: -1 left, 1 right. */
    side: number;
}

/** The places the camera visits between the two towers. */
const looks: Record<string, Look> = {
    things: { at: [-0.2, 1.75, 0], yaw: 0.5, lift: 0.1, far: 10, view: 5.6, side: 1 },
    pond: { at: [-3.7, 0.55, -0.9], yaw: -0.35, lift: 0.26, far: 8, view: 4.4, side: -1 },
    field: { at: [4.1, 1.35, -3.6], yaw: 0.8, lift: 0.1, far: 10, view: 6, side: 1 },
    school: { at: [-4.4, 0.75, -6.3], yaw: -0.4, lift: 0.14, far: 9, view: 4.8, side: -1 },
};

export type World = Awaited<ReturnType<typeof makeWorld>>;

/**
 * The hill on the front page. A tiger sits on the books of the visitor's class; each right answer slides one more book
 * under it. Light follows the clock in Bangladesh by day, and a lantern burns when the site is dark.
 */
export async function makeWorld(options: WorldOptions) {
    const { canvas, host, page, light: small, still } = options;
    let { dark, study } = options;
    let base = 3;
    host.append(canvas);
    const renderer = new WebGLRenderer({
        canvas,
        alpha: true,
        antialias: true,
        powerPreference: 'high-performance',
        // Without a graphics chip this fails, and the page keeps its picture of the tiger.
        failIfMajorPerformanceCaveat: true,
    });
    renderer.toneMapping = ACESFilmicToneMapping;
    renderer.shadowMap.enabled = true;
    renderer.shadowMap.type = PCFSoftShadowMap;
    const scene = new Scene();
    const camera = new PerspectiveCamera(30, 1, 0.5, 90);
    const wind: IUniform<number> = { value: 4 };

    const world = new Group();
    scene.add(world);
    const land = await makeLand(!small, wind);
    world.add(land.group);
    const lamp = lantern();
    lamp.group.position.set(1.42, ground(1.42, 1.35), 1.35);
    world.add(lamp.group);

    const sun = new DirectionalLight('#fff', 1);
    sun.castShadow = true;
    sun.shadow.mapSize.setScalar(small ? 1024 : 2048);
    sun.shadow.camera.near = 1;
    sun.shadow.camera.far = 40;
    Object.assign(sun.shadow.camera, { left: -6.5, right: 6.5, top: 7.5, bottom: -5 });
    sun.shadow.bias = -0.0006;
    sun.shadow.normalBias = 0.03;
    sun.shadow.radius = 5;
    const fill = new HemisphereLight('#fff', '#fff', 1);
    const rim = new DirectionalLight('#fff', 1);
    rim.position.set(4, 5, -8);
    scene.add(sun, sun.target, fill, rim);
    // By night the lantern's light on the tiger's face.
    const glow = new PointLight('#ffb469', 0, 9, 1.4);
    world.add(glow);
    const fog = new Fog('#fff', 22, 75);
    scene.fog = fog;

    await breathe();
    const tiger = await makeTiger(small ? 11 : 20, small ? 0.044 : 0.034, wind);
    world.add(tiger.root);
    const [sails, birds, float, dust, party] = [clouds(!small), egrets(), kite(), specks(small ? 26 : 60), bubbles()];
    world.add(sails, birds, float.group, dust.points, party.mesh);

    await breathe();
    let map = sky(renderer, dark);
    /** Where the sun or moon stands, seen from what the camera looks at. */
    const from = new Vector3();
    function shine() {
        map.dispose();
        map = sky(renderer, dark);
        scene.environment = map.texture;
        if (dark) {
            sun.color.set('#a9c8ff');
            sun.intensity = 2.1;
            from.set(-6, 11, 7);
            fill.color.set('#6b93b8');
            fill.groundColor.set('#1a2b1c');
            fill.intensity = 0.9;
            rim.color.set('#8fb8ff');
            rim.intensity = 2.6;
            fog.color.set('#173a31');
            renderer.toneMappingExposure = 0.95;
        } else {
            // The sun stands where it stands over Bangladesh now, and is never lower than a good photo allows.
            const hour = ((Date.now() / 3.6e6 + 6) % 24) - 12;
            const across = clamp(hour / 6, -1, 1);
            const low = Math.abs(across);
            sun.color.set('#fff3d6').lerp(new Color('#ffb765'), smoothstep(low, 0.45, 1));
            sun.intensity = 4.2;
            from.set(across * 9 || -3, 12 - low * 5, 9);
            fill.color.set('#cfe8ff');
            fill.groundColor.set('#8a8a3c');
            fill.intensity = 0.35;
            rim.color.set('#ffd48a');
            rim.intensity = 2.2;
            fog.color.set('#f3dcae');
            renderer.toneMappingExposure = 0.98;
        }
        lamp.light.intensity = dark ? 9 : 0;
        glow.intensity = dark ? 13 : 0;
        lamp.flame.emissiveIntensity = dark ? 6 : 0;
        for (const cloud of sails.children) {
            const m = (cloud as Sprite).material;
            m.color.set(dark ? '#5d8a86' : '#ffffff');
            m.opacity = dark ? 0.28 : 0.9;
        }
        const air = dust.points.material as PointsMaterial;
        air.color.set(dark ? '#ffe27a' : '#fffbe8');
        air.opacity = dark ? 0.95 : 0.55;
        air.size = dark ? 0.12 : 0.055;
    }

    let tower: Laid[] = [];
    let gone: Laid[] = [];
    let things: { group: Object3D; since: number; home: number; leaving: boolean }[] = [];
    let earned = 0;
    let made = 0;
    let time = 0;
    const seat = { y: 0, vy: 0, squash: 0 };
    /** How far the camera has gone up with the tower. */
    const climb = () => Math.max(0, tower.length - base) * book.h * 0.78;
    let reached = 0;
    let turn = 0;
    let turned = 0;
    let poked = -9;
    let mood: Mood = 'idle';
    /** What the quiz last asked for. The tower at the end of the page is not about the quiz. */
    const wish = { mood: 'idle' as Mood, right: 0 };
    const aim = { x: 0, y: 0 };
    let aimed = -9;

    const free = (group: Object3D) => {
        group.removeFromParent();
        group.traverse((o) => {
            if (!(o instanceof Mesh)) return;
            o.geometry.dispose();
            for (const m of [o.material].flat() as MeshStandardMaterial[]) {
                // The page and cloth pictures are shared by all books; three draws them again when they are needed.
                m.map?.dispose();
                m.dispose();
            }
        });
    };

    function lay(delay = 0, side = 1) {
        const at = tower.length;
        const roll = dice(made * 13 + 5);
        const group = makeBook(study.titles[at % Math.max(1, study.titles.length)] ?? '', made++);
        group.position.set(still ? 0 : side * 9, at * book.h, (roll() - 0.5) * 0.1);
        group.rotation.y = (roll() - 0.5) * 0.17;
        group.userData.x = (roll() - 0.5) * 0.14;
        world.add(group);
        tower.push({ group, since: time + delay, from: side * 9, leaving: false, y: at * book.h, drop: 0 });
    }
    function send(b: Laid, i: number) {
        b.leaving = true;
        b.from = -b.from;
        b.since = time + i * 0.05;
        gone.push(b);
    }
    /** At the end of the page everyone has made it, cap and all. */
    const dressed = (): Level => (base > 3 ? 'admission' : study.level);
    function setStudy(next: Study) {
        study = next;
        for (const thing of things) {
            thing.leaving = true;
            thing.since = time;
        }
        things.push(
            ...belongings(dressed()).map((group, i) => {
                const home = group.position.y + ground(group.position.x, group.position.z);
                world.add(group);
                group.position.y = still ? home : 9;
                return { group, since: time + 0.25 + i * 0.12, home, leaving: false };
            }),
        );
        tower.forEach(send);
        tower = [];
        made = 0;
        for (let i = 0; i < base; i++) lay(0.1 + i * 0.09, i % 2 ? 1 : -1);
        tiger.dress(dressed());
        earned = 0;
        if (seat.vy === 0) seat.vy = 5.2;
    }

    /** Shows the study at once, with nothing falling or sliding in. */
    function settle() {
        for (const b of tower) b.since = -9;
        for (const thing of things) if (!thing.leaving) thing.since = -9;
        for (const b of gone) b.since = -9;
        seat.y = tower.length * book.h;
        seat.vy = 0;
        reached = climb();
        step(0.016);
    }

    function play(next: Mood, right: number) {
        if (base > 3) {
            mood = 'proud';
            return;
        }
        if (right > earned) {
            for (let i = earned; i < right; i++) lay(0.12, i % 2 ? 1 : -1);
            seat.vy = 7;
            party.burst(seat.y + 1.6);
        } else if (right < earned) {
            tower.splice(base + right).forEach(send);
        } else if (next === 'proud' && mood !== 'proud') {
            seat.vy = 6;
            party.burst(seat.y + 1.6);
        }
        earned = right;
        mood = next;
    }

    /** Height of the books that have arrived under the tiger. */
    const top = () => {
        const there = tower.filter((b) => time - b.since > 0.3 || still).length;
        return Math.max(there, 0) * book.h;
    };

    interface Stop {
        section: HTMLElement;
        frame: HTMLElement | null;
        books: number;
        look: Look;
    }
    let stops: Stop[] = [];
    function readStops() {
        stops = [...page.querySelectorAll<HTMLElement>('[data-look]')].map((section) => ({
            section,
            frame: section.querySelector<HTMLElement>('[data-frame]'),
            books: Number(section.dataset.books ?? 3),
            look: looks[section.dataset.look ?? ''] ?? looks.things,
        }));
    }

    const size = { w: 0, h: 0 };
    /** What the camera would show at one stop now. x and y move the target away from the middle of the window. */
    function shot({ section, frame, books, look }: Stop): Look & { px: number; py: number } {
        const { w, h } = size;
        if (frame) {
            const box = frame.getBoundingClientRect();
            const view = Math.max(3.9 + 3 * book.h, (3.9 * box.height) / box.width);
            const up = view / 2 - 0.62 + Math.max(0, books - 3) * book.h + (books === base ? reached : 0);
            return {
                at: [0, up, 0],
                yaw: 0,
                lift: 0.15,
                far: 21,
                view: view * (h / box.height),
                side: 0,
                px: box.left + box.width / 2 - w / 2,
                py: box.top + box.height / 2 - h / 2,
            };
        }
        // The camera walks around a place while its section passes.
        const box = section.getBoundingClientRect();
        const passed = clamp((h / 2 - box.top) / box.height, 0, 1) - 0.5;
        const wide = w >= 1024;
        return {
            ...look,
            yaw: look.yaw + (still ? 0 : passed * 0.6),
            // A narrow window shows as much from side to side as it can without losing the place.
            view: look.view * (wide ? 1 : 1.25),
            px: wide ? look.side * w * 0.3 : 0,
            py: h * 0.08,
        };
    }

    const target = new Vector3();
    /** Puts the camera where the page is scrolled to. */
    function aimCamera() {
        const w = host.clientWidth;
        const h = host.clientHeight;
        if (!w || !stops.length) return;
        if (w !== size.w || h !== size.h) {
            Object.assign(size, { w, h });
            renderer.setSize(w, h, false);
        }
        // How far the page is between two stops: the next one takes over as its section comes up the window.
        let along = 0;
        for (const stop of stops.slice(1)) {
            const { top } = stop.section.getBoundingClientRect();
            along += clamp((h * 0.95 - top) / (h * 0.8), 0, 1);
        }
        if (still) along = Math.round(along);
        const last = stops.length - 1;
        const i = Math.min(Math.floor(along), Math.max(0, last - 1));
        const t = smoothstep(along - i, 0, 1);

        // The tower for the end of the page is built while nobody is looking at the first one.
        const end = stops[last];
        const books = end.frame && last > 1 && along > last - 1.5 ? end.books : stops[0].books;
        if (books !== base) {
            base = books;
            setStudy(study);
            settle();
            play(wish.mood, wish.right);
            if (still) settle();
        }

        const a = shot(stops[i]);
        const b = last ? shot(stops[i + 1]) : a;
        const mix = (from: number, to: number) => lerp(from, to, t);
        target.set(mix(a.at[0], b.at[0]), mix(a.at[1], b.at[1]), mix(a.at[2], b.at[2]));
        const yaw = mix(a.yaw, b.yaw);
        const lift = mix(a.lift, b.lift);
        const far = Math.exp(mix(Math.log(a.far), Math.log(b.far)));
        const view = Math.exp(mix(Math.log(a.view), Math.log(b.view)));
        camera.fov = MathUtils.radToDeg(2 * Math.atan(view / 2 / far));
        camera.aspect = w / h;
        camera.setViewOffset(w, h, -mix(a.px, b.px), -mix(a.py, b.py), w, h);
        camera.position.set(
            target.x + Math.sin(yaw) * Math.cos(lift) * far,
            target.y + Math.sin(lift) * far,
            target.z + Math.cos(yaw) * Math.cos(lift) * far,
        );
        camera.lookAt(target);
        camera.updateProjectionMatrix();
        sun.target.position.copy(target);
        sun.position.copy(target).add(from);
    }

    function step(dt: number) {
        time += dt;
        wind.value += dt;
        land.update();

        for (const b of tower) {
            const s = still ? 1 : clamp((time - b.since) / 0.5, 0, 1);
            const ease = 1 - (1 - s) ** 3;
            b.group.position.x = lerp(b.from, b.group.userData.x, ease);
            b.group.visible = s > 0;
        }
        gone = gone.filter((b) => {
            const s = clamp((time - b.since) / 0.55, 0, 1);
            b.group.position.x = lerp(b.group.userData.x, b.from, s * s);
            b.group.rotation.z = -Math.sign(b.from) * s * 0.4;
            if (s < 1 && !still) return true;
            free(b.group);
            return false;
        });
        things = things.filter((thing) => {
            const s = clamp((time - thing.since) / (thing.leaving ? 0.3 : 0.75), 0, 1);
            if (thing.leaving) {
                thing.group.scale.multiplyScalar(1 - s * 0.35);
                if (s < 1 && !still) return true;
                free(thing.group);
                return false;
            }
            // Falls from the sky and bounces twice.
            const fall = s < 0.5 ? 1 - (s / 0.5) ** 2 : s < 0.8 ? 0.09 * (1 - ((s - 0.65) / 0.15) ** 2) : 0;
            thing.group.position.y = thing.home + (still ? 0 : fall * 7);
            thing.group.visible = s > 0 || still;
            return true;
        });
        enliven(
            things.map((thing) => thing.group),
            time,
        );

        // The tiger obeys gravity: it jumps, a book slides in, and it lands on it.
        const floor = top();
        if (still) {
            seat.y = floor;
            seat.vy = 0;
        } else {
            const before = seat.vy;
            seat.vy -= 17 * dt;
            seat.y += seat.vy * dt;
            if (seat.y <= floor) {
                if (before < -2) seat.squash = Math.min(0.2, -before * 0.022);
                seat.y = floor;
                seat.vy = 0;
            }
        }
        seat.squash = damp(seat.squash, 0, 9, dt);
        const stretch = clamp(seat.vy * 0.012, -0.05, 0.08);
        tiger.root.position.y = seat.y;
        tiger.root.scale.set(1 + seat.squash - stretch, 1 - seat.squash + stretch, 1 + seat.squash - stretch);
        const wobble = mood === 'oops' ? Math.sin(time * 11) * 0.012 : 0;
        tiger.root.rotation.z = damp(tiger.root.rotation.z, wobble, 6, dt);

        // It watches the pointer; left alone, it looks around.
        const idle = time - aimed > 4;
        const x = idle ? Math.sin(time * 0.42) * 0.45 + (mood === 'think' ? 0.3 : 0) : aim.x;
        const y = idle ? Math.sin(time * 0.31) * 0.12 - (mood === 'think' ? 0.12 : 0) : aim.y;
        const glad = time - poked < 1.1;
        tiger.feel(glad ? 'happy' : mood);
        tiger.update(time, dt, { x, y }, seat.vy);

        sails.children.forEach((cloud) => {
            cloud.position.x += cloud.userData.speed * dt;
            if (cloud.position.x > 17) cloud.position.x = -17;
        });
        birds.position.set(
            ((time * 0.75 + 9) % 34) - 15,
            6.3 + (tower.length > 7 ? 2 : reached * 0.6) + Math.sin(time * 0.3) * 0.3,
            -7.5,
        );
        for (const bird of birds.children) {
            const flap = Math.sin(time * 6.5 + bird.userData.at * 1.3) * 0.6;
            const [r, l] = bird.userData.wings as Object3D[];
            r.rotation.z = flap;
            l.rotation.z = -flap;
        }
        float.update(time, 5.25 + (tower.length > 7 ? 2.3 : reached * 0.7));
        dust.update(time);
        party.update(still ? 9 : dt);
        if (dark) {
            glow.position.set(1.7, seat.y + 1.5, 3);
            const flicker = 0.9 + Math.sin(time * 9) * 0.05 + Math.sin(time * 23) * 0.04;
            lamp.light.intensity = 9 * flicker;
            lamp.fire.scale.set(1, 0.92 + flicker * 0.1, 1);
        }

        turned = still ? turn : damp(turned, turn, 5, dt);
        world.rotation.y = turned + (idle ? Math.sin(time * 0.17) * 0.025 : aim.x * 0.05);
        const rise = climb();
        reached = still ? rise : damp(reached, rise, 2.6, dt);
    }

    // Slow devices first lose sharpness, then shadows and part of the grass and fur, and in the end the movement.
    let ratio = Math.min(window.devicePixelRatio, small ? 1.75 : 2);
    let ease = 0;
    let frames = 0;
    let spent = 0;
    function lighten() {
        ease++;
        if (ease === 1) {
            ratio = Math.min(ratio, 1);
            renderer.setPixelRatio(ratio);
            size.w = 0;
        } else if (ease === 2) {
            sun.shadow.autoUpdate = false;
            sun.shadow.map?.setSize(sun.shadow.mapSize.x, sun.shadow.mapSize.y);
            sun.shadow.needsUpdate = true;
            scene.traverse((o) => {
                if (o instanceof InstancedMesh && o.count > 300) o.count = Math.floor(o.count * 0.5);
                if (o instanceof Mesh && o.geometry.instanceCount > 8 && o.geometry.attributes.layer)
                    o.geometry.instanceCount = Math.ceil(o.geometry.instanceCount * 0.8);
            });
        } else lost();
    }

    let request = 0;
    let last = 0;
    let visible = true;
    let scrolled = 0;
    const draw = () => renderer.render(scene, camera);
    function tick(now: number) {
        request = 0;
        if (!visible) return;
        // Phones draw 30 pictures a second to save the battery, and every one they can while the page moves.
        if (small && now - scrolled > 300 && last && now - last < 28) {
            request = requestAnimationFrame(tick);
            return;
        }
        const gap = last ? (now - last) / 1000 : 0;
        last = now;
        step(Math.min(gap, 0.05));
        aimCamera();
        draw();
        if (gap && gap < 3) {
            frames++;
            spent += gap;
            // A machine that needs a quarter of a second for one picture should not be asked for more.
            if (frames === 4 && spent > 1) ease = 2;
            if (frames === 45 || (frames === 4 && spent > 1)) {
                if (spent / frames > (small ? [0.042, 0.055, 0.09] : [0.03, 0.045, 0.09])[ease]) lighten();
                frames = spent = 0;
            }
        }
        if (visible && !request) request = requestAnimationFrame(tick);
    }
    function wake() {
        if (still) {
            if (!ready) return;
            settle();
            step(0.3);
            aimCamera();
            draw();
            return;
        }
        if (visible && ready && !request) {
            last = 0;
            request = requestAnimationFrame(tick);
        }
    }

    renderer.setPixelRatio(ratio);
    shine();
    readStops();
    base = stops[0]?.books ?? 3;
    setStudy(study);
    settle();
    aimCamera();
    let ended = false;
    let ready = false;
    void renderer.compileAsync(scene, camera).then(() => {
        if (ended) return;
        ready = true;
        wake();
        draw();
        options.onReady();
    });

    const sizes = new ResizeObserver(() => {
        readStops();
        if (still) wake();
    });
    sizes.observe(page);
    sizes.observe(host);
    const scroll = () => {
        scrolled = performance.now();
        if (!still || !ready) return;
        aimCamera();
        draw();
    };
    window.addEventListener('scroll', scroll, { passive: true });
    const point = (e: PointerEvent) => {
        if (e.pointerType === 'touch') return;
        aim.x = clamp((e.clientX / size.w) * 2 - 1, -1, 1);
        aim.y = clamp(0.4 - (e.clientY / size.h) * 1.2, -0.6, 0.6);
        aimed = time;
    };
    window.addEventListener('pointermove', point, { passive: true });
    const lost = () => {
        visible = ready = false;
        options.onLost();
    };
    canvas.addEventListener('webglcontextlost', lost);

    return {
        setStudy(next: Study) {
            setStudy(next);
            wake();
        },
        /** The tiger's face, and how many answers are right in this round. */
        play(next: Mood, right: number) {
            Object.assign(wish, { mood: next, right });
            play(next, right);
            wake();
        },
        poke() {
            if (seat.vy === 0) seat.vy = 5;
            poked = time;
            wake();
        },
        /** Turns the hill by hand; let go, it swings back. */
        turn(by: number | null) {
            turn = by === null ? 0 : clamp(turn + by, -1.1, 1.1);
            wake();
        },
        setDark(next: boolean) {
            if (next === dark) return;
            dark = next;
            shine();
            wake();
        },
        /** For the screenshots in tests, and for measuring. */
        info: () => ({ ease, still, ...renderer.info.render }),
        destroy() {
            ended = true;
            visible = false;
            cancelAnimationFrame(request);
            sizes.disconnect();
            window.removeEventListener('scroll', scroll);
            window.removeEventListener('pointermove', point);
            scene.traverse((o) => {
                if (o instanceof Mesh) o.geometry.dispose();
            });
            map.dispose();
            canvas.removeEventListener('webglcontextlost', lost);
            renderer.dispose();
            renderer.forceContextLoss();
            canvas.remove();
        },
    };
}
