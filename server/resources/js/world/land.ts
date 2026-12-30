import {
    BufferAttribute,
    BufferGeometry,
    CircleGeometry,
    Color,
    CylinderGeometry,
    BoxGeometry,
    Group,
    InstancedMesh,
    type IUniform,
    MeshPhysicalMaterial,
    MeshStandardMaterial,
    Object3D,
    PlaneGeometry,
    PointLight,
    Quaternion,
    RepeatWrapping,
    SphereGeometry,
    TorusGeometry,
    Vector3,
} from 'three';
import { breathe, dice, glass, grain, matte, metal, painted, put, turned, wire } from './kit';

/** The hill is the top of a big ball, so it falls away to every side. */
const R = 34;
export const ground = (x: number, z: number) => Math.sqrt(R * R - x * x - z * z) - R;
const up = new Vector3(0, 1, 0);

/** Stands a thing on the hill. */
function stand<T extends Object3D>(thing: T, x: number, z: number, lean = 1) {
    thing.position.set(x, ground(x, z), z);
    const normal = new Vector3(x, R + thing.position.y, z).normalize();
    thing.quaternion.premultiply(new Quaternion().setFromUnitVectors(up, up.clone().lerp(normal, lean).normalize()));
    return thing;
}

const pond = { x: -3.7, z: -0.9, rx: 1.75, rz: 1.25 };
const inPond = (x: number, z: number, grow = 1) =>
    Math.hypot((x - pond.x) / (pond.rx * grow), (z - pond.z) / (pond.rz * grow)) < 1;

/** Makes a plant's tips move with the wind; its roots stay still. */
function sway(material: MeshStandardMaterial, wind: IUniform<number>, much: number, tall: number) {
    material.onBeforeCompile = (shader) => {
        shader.uniforms.wind = wind;
        shader.vertexShader = shader.vertexShader
            .replace('#include <common>', '#include <common>\nuniform float wind; varying float vTip;')
            .replace(
                '#include <begin_vertex>',
                `#include <begin_vertex>
                vTip = clamp(position.y / ${tall.toFixed(2)}, 0., 1.);
                vec2 root = instanceMatrix[3].xz;
                float gust = sin(wind * 1.3 + root.x * .55 + root.y * .35) * .6 + sin(wind * 3.1 + root.x * 1.9 - root.y) * .25 + .25;
                transformed.x += gust * vTip * vTip * ${much.toFixed(3)};
                transformed.z += gust * vTip * vTip * ${(much * 0.4).toFixed(3)};`,
            );
        shader.fragmentShader = shader.fragmentShader
            .replace('#include <common>', '#include <common>\nvarying float vTip;')
            // Both sides of a blade take the same light, or half of the field would be black.
            .replace(
                '#include <normal_fragment_begin>',
                'float faceDirection = 1.; vec3 normal = normalize(vNormal); vec3 nonPerturbedNormal = normal;',
            )
            .replace('#include <color_fragment>', '#include <color_fragment>\ndiffuseColor.rgb *= .5 + vTip * .75;');
    };
    return material;
}

function meadow(count: number, reach: number, wind: IUniform<number>) {
    const roll = dice(3);
    const blade = new BufferGeometry();
    blade.setAttribute(
        'position',
        new BufferAttribute(
            new Float32Array([-0.022, 0, 0, 0.022, 0, 0, -0.016, 0.13, 0.01, 0.016, 0.13, 0.01, 0, 0.26, 0.05]),
            3,
        ),
    );
    // All normals point up, so the blades take the light of the hill as one soft field.
    blade.setAttribute('normal', new BufferAttribute(new Float32Array(Array(5).fill([0, 1, 0.25]).flat()), 3));
    blade.setIndex([0, 1, 2, 1, 3, 2, 2, 3, 4]);
    const grass = new InstancedMesh(blade, sway(matte('#ffffff', 0.9, { side: 2 }), wind, 0.13, 0.26), count);
    grass.receiveShadow = true;
    const shades = ['#4c8a22', '#659f2b', '#3a7520', '#82b238', '#2f661f'].map((c) => new Color(c));
    const seat = new Object3D();
    const tint = new Color();
    for (let i = 0; i < count;) {
        const x = (roll() + roll() - 1) * reach;
        const z = 5 - roll() ** 0.8 * 15;
        if (inPond(x, z, 1.04)) continue;
        // Shorter under the books and around the things that lie on it.
        const near = Math.hypot(x / 1.3, (z - 0.1) / 1.05);
        if (near < 0.93) continue;
        seat.position.set(x, ground(x, z) - 0.01, z);
        seat.rotation.set((roll() - 0.5) * 0.5, (roll() - 0.5) * 2, (roll() - 0.5) * 0.6);
        const tall = (0.55 + roll() * 0.6) * (z > -0.1 && z < 2 && Math.abs(x) < 2.5 ? 0.42 : 1);
        seat.scale.set(1 + roll() * 0.6, tall, 1);
        seat.updateMatrix();
        grass.setMatrixAt(i, seat.matrix);
        const patch = Math.sin(x * 0.9 + z * 0.5) * 0.5 + 0.5;
        tint.copy(shades[Math.floor(roll() * shades.length)]).lerp(shades[3], patch * 0.35);
        grass.setColorAt(i, tint);
        i++;
    }
    grass.frustumCulled = false;
    return grass;
}

/** Mustard in flower, as the fields are in winter. */
function mustard(count: number, reach: number, wind: IUniform<number>) {
    const roll = dice(21);
    const group = new Group();
    const stem = new CylinderGeometry(0.006, 0.01, 0.4, 4).translate(0, 0.2, 0);
    const petals = new BufferGeometry();
    const at: number[] = [];
    for (let i = 0; i < 9; i++) {
        const a = i * 2.4;
        const r = 0.02 + (i % 3) * 0.018;
        const y = 0.36 + (i / 9) * 0.1;
        const [cx, cz] = [Math.cos(a) * r, Math.sin(a) * r];
        for (let k = 0; k < 4; k++) {
            const b = a + (k / 4) * Math.PI * 2;
            at.push(cx, y, cz);
            at.push(cx + Math.cos(b - 0.5) * 0.034, y + 0.012, cz + Math.sin(b - 0.5) * 0.034);
            at.push(cx + Math.cos(b + 0.5) * 0.034, y + 0.012, cz + Math.sin(b + 0.5) * 0.034);
        }
    }
    petals.setAttribute('position', new BufferAttribute(new Float32Array(at), 3));
    petals.setAttribute('normal', new BufferAttribute(new Float32Array(at.map((_, i) => [0, 0.95, 0.3][i % 3])), 3));
    const stems = new InstancedMesh(stem, sway(matte('#6f9a35', 0.9), wind, 0.16, 0.46), count);
    const flowers = new InstancedMesh(petals, sway(matte('#ffd21c', 0.7, { side: 2 }), wind, 0.16, 0.46), count);
    const seat = new Object3D();
    for (let i = 0; i < count;) {
        // Two fields: one behind the pond, one to the right of the books.
        const right = roll() > 0.45;
        const x = right ? 2.2 + roll() * (reach - 2) : -1.9 - roll() * (reach - 1.4);
        const z = (right ? -1.2 : -3) - roll() * 6;
        if (inPond(x, z, 1.15)) continue;
        seat.position.set(x, ground(x, z), z);
        seat.rotation.set(0, roll() * 6, 0);
        seat.scale.setScalar(0.75 + roll() * 0.6);
        seat.updateMatrix();
        stems.setMatrixAt(i, seat.matrix);
        flowers.setMatrixAt(i, seat.matrix);
        i++;
    }
    stems.frustumCulled = flowers.frustumCulled = false;
    group.add(stems, flowers);
    return group;
}

function frond() {
    const at: number[] = [];
    const middle = (s: number) => [s * 1.35, Math.sin(s * 2.5) * 0.42 - s * s * 0.75, 0];
    for (let i = 0; i < 30; i++) {
        const s = 0.06 + (i / 30) * 0.92;
        const [x, y] = middle(s);
        const [x2, y2] = middle(s + 0.022);
        const long = Math.sin(Math.min(1, s * 1.25 + 0.1) * Math.PI) * 0.42 + 0.07;
        for (const side of [-1, 1]) {
            at.push(x, y, 0, x2, y2, 0, x + 0.17, y - long * 0.62, side * long);
        }
        at.push(x, y + 0.012, 0.012, x2, y2 + 0.012, 0.012, x2, y2, -0.012);
    }
    const g = new BufferGeometry();
    g.setAttribute('position', new BufferAttribute(new Float32Array(at), 3));
    g.computeVertexNormals();
    return g;
}

function palms(wind: IUniform<number>) {
    const leaf = frond();
    const green = matte('#4f8a2f', 0.6, { side: 2 });
    const old = matte('#8d8a3a', 0.8, { side: 2 });
    const bark = matte('#8a7358', 0.95, {
        bumpScale: 5,
        bumpMap: painted(
            8,
            256,
            (c) => {
                for (let y = 0; y < 256; y++) {
                    const v = y % 16 < 3 ? 40 : 130 + (y % 16) * 7;
                    c.fillStyle = `rgb(${v},${v},${v})`;
                    c.fillRect(0, y, 8, 1);
                }
            },
            false,
        ),
    });
    const nut = matte('#6d7f2c', 0.5);
    const crowns: Group[] = [];
    const roll = dice(8);
    const tree = (tall: number, bend: number, size: number) => {
        const g = new Group();
        const trunk = put(g, wire([0, -0.1, 0], [bend * 0.2, tall * 0.55, 0], [bend, tall, 0], 0.075, 24, 10), bark);
        trunk.geometry.attributes.uv.needsUpdate = true;
        const crown = new Group();
        crown.position.set(bend, tall, 0);
        g.add(crown);
        for (let i = 0; i < 15; i++) {
            const f = put(crown, leaf, i > 12 ? old : green);
            f.rotation.set(0, i * 2.4, (i > 12 ? -0.75 : 0.35) - (i % 3) * 0.32, 'YXZ');
            f.scale.setScalar(0.85 + roll() * 0.3);
        }
        for (let i = 0; i < 5; i++)
            put(
                crown,
                new SphereGeometry(0.085, 14, 10),
                nut,
                Math.cos(i * 1.3) * 0.12,
                -0.12,
                Math.sin(i * 1.3) * 0.12,
            );
        g.scale.setScalar(size);
        crowns.push(crown);
        return g;
    };
    const group = new Group();
    group.add(
        stand(tree(3.7, 0.7, 1), 2.55, -2.9, 0.4),
        stand(tree(3.0, -0.6, 0.9), -2.3, -4.6, 0.4),
        stand(tree(3.3, -0.4, 0.95), 5.4, -5.2, 0.4),
        stand(tree(3.4, 0.6, 0.9), 8.4, -4.4, 0.4),
    );
    return {
        group,
        update() {
            crowns.forEach((crown, i) => {
                crown.rotation.z = Math.sin(wind.value * 0.9 + i) * 0.05;
                crown.rotation.x = Math.sin(wind.value * 1.3 + i * 2) * 0.03;
                crown.children.forEach((f, k) => {
                    if (k < 13) f.rotation.x = Math.sin(wind.value * 1.8 + k * 1.7 + i) * 0.06;
                });
            });
        },
    };
}

/** Village trees far behind, each a cloud of real leaves. */
function grove(leaves: number) {
    const roll = dice(14);
    const leaf = new CircleGeometry(0.075, 4).scale(1, 0.5, 1);
    const mesh = new InstancedMesh(leaf, matte('#ffffff', 0.85, { side: 2 }), leaves);
    const spots: [number, number, number][] = [
        [-10.5, -13, 1.0], [-8.2, -13, 0.85], [-6.3, -13, 1.05], [-4.4, -12.5, 0.95], [4.2, -12, 1.2],
        [6.2, -11, 1.55], [8.4, -12, 1.25], [10.6, -11, 1.5], [0.8, -13, 1.0], [-1.6, -13, 1.15],
    ]; // prettier-ignore
    const seat = new Object3D();
    const tint = new Color();
    const shades = ['#2f5f24', '#477a2c', '#234c1f', '#638d35'].map((c) => new Color(c));
    for (let i = 0; i < leaves; i++) {
        const [x, z, size] = spots[i % spots.length];
        const puff = Math.floor(roll() * 6);
        const px = Math.cos(puff * 1.05) * 0.62 * size;
        const py = (puff % 3) * 0.42 * size;
        const a = roll() * Math.PI * 2;
        const b = Math.acos(2 * roll() - 1);
        const r = size * 0.62 * (0.8 + roll() * 0.25);
        const n = new Vector3(Math.sin(b) * Math.cos(a), Math.cos(b), Math.sin(b) * Math.sin(a));
        seat.position.set(x + px + n.x * r, ground(x, z) + size * 1.1 + py + n.y * r, z + n.z * r);
        seat.lookAt(
            seat.position
                .clone()
                .add(n)
                .add(new Vector3(roll() - 0.5, roll() - 0.2, roll() - 0.5)),
        );
        seat.rotateZ(roll() * 6);
        seat.scale.setScalar(1.3 + roll() * 0.8);
        seat.updateMatrix();
        mesh.setMatrixAt(i, seat.matrix);
        tint.copy(shades[Math.floor(roll() * 4)]).multiplyScalar(0.62 + n.y * 0.42);
        mesh.setColorAt(i, tint);
    }
    mesh.frustumCulled = false;
    const group = new Group();
    group.add(mesh);
    const bark = matte('#5a4632', 0.95);
    for (const [x, z, size] of spots)
        put(
            group,
            new CylinderGeometry(0.08 * size, 0.14 * size, 1.4 * size, 8),
            bark,
            x,
            ground(x, z) + size * 0.6,
            z,
        );
    return group;
}

function hull() {
    const [along, around] = [36, 12];
    const at: number[] = [];
    const faces: number[] = [];
    for (let i = 0; i <= along; i++) {
        const u = (i / along) * 2 - 1;
        const wide = 0.23 * (1 - Math.abs(u) ** 2.6) + 0.006;
        const rise = Math.abs(u) ** 2.8 * 0.34;
        for (let k = 0; k <= around; k++) {
            const a = (k / around) * Math.PI;
            at.push(u * 1.05, rise - Math.sin(a) ** 0.7 * 0.17 * (1 - Math.abs(u) ** 3), Math.cos(a) * wide);
            if (i && k) {
                const p = i * (around + 1) + k;
                faces.push(p, p - 1, p - around - 1, p - 1, p - around - 2, p - around - 1);
            }
        }
    }
    const g = new BufferGeometry();
    g.setAttribute('position', new BufferAttribute(new Float32Array(at), 3));
    g.setAttribute(
        'uv',
        new BufferAttribute(new Float32Array(at.flatMap((v, i) => (i % 3 ? [] : [v, at[i + 1] * 3]))), 2),
    );
    g.setIndex(faces);
    g.computeVertexNormals();
    return g;
}

/** A pond with a country boat and water lilies, the national flower. */
function water(wind: IUniform<number>) {
    const group = new Group();
    const ripple = painted(
        256,
        256,
        (c) => {
            // A normal map of small waves that repeats without a seam.
            const image = c.createImageData(256, 256);
            const h = (x: number, y: number) => {
                const [u, v] = [(x / 256) * Math.PI * 2, (y / 256) * Math.PI * 2];
                return (
                    Math.sin(u * 3 + Math.sin(v * 2) * 1.4) +
                    Math.sin(v * 5 + Math.sin(u * 3) * 1.1) * 0.7 +
                    Math.sin(u * 7 + v * 6) * 0.35 +
                    Math.sin(u * 11 - v * 9) * 0.2
                );
            };
            for (let y = 0; y < 256; y++)
                for (let x = 0; x < 256; x++) {
                    const i = (y * 256 + x) * 4;
                    image.data[i] = 128 + (h(x - 1, y) - h(x + 1, y)) * 150;
                    image.data[i + 1] = 128 + (h(x, y - 1) - h(x, y + 1)) * 150;
                    image.data[i + 2] = 235;
                    image.data[i + 3] = 255;
                }
            c.putImageData(image, 0, 0);
        },
        false,
    );
    ripple.wrapS = ripple.wrapT = RepeatWrapping;
    ripple.repeat.set(2.4, 2);
    const surface = new MeshPhysicalMaterial({
        color: '#0d4048',
        roughness: 0.07,
        metalness: 0.15,
        normalMap: ripple,
        envMapIntensity: 1.5,
    });
    surface.normalScale.set(0.13, 0.13);
    const lake = put(group, new CircleGeometry(1, 56), surface, 0, 0.035, 0);
    lake.rotation.x = -Math.PI / 2;
    lake.scale.set(pond.rx, pond.rz, 1);
    lake.castShadow = false;
    const bank = put(group, new TorusGeometry(1, 0.045, 8, 70), matte('#6b5434', 1), 0, 0.01, 0);
    bank.rotation.x = -Math.PI / 2;
    bank.scale.set(pond.rx, pond.rz, 1);

    const wood = matte('#ffffff', 0.7, { map: grain('#7a4a26', '#2f1a0b'), side: 2 });
    const boat = new Group();
    put(boat, hull(), wood, 0, 0.12, 0);
    const cane = matte('#c69a56', 0.9, { side: 2, map: grain('#cda464', '#7d5a28') });
    const hood = put(boat, new CylinderGeometry(0.235, 0.235, 0.62, 22, 1, true, 0, Math.PI), cane, 0.12, 0.13, 0);
    hood.rotation.set(0, 0, Math.PI / 2);
    for (const x of [-0.62, -0.42, 0.62]) put(boat, new BoxGeometry(0.07, 0.015, 0.34), wood, x, 0.13, 0);
    const oar = put(boat, new CylinderGeometry(0.011, 0.011, 0.95, 8), wood, -0.75, 0.22, 0.12);
    oar.rotation.set(0.7, 0, 0.5);
    group.add(boat);

    const pad = new CircleGeometry(0.15, 26, 0.2, Math.PI * 2 - 0.4);
    const leaf = matte('#3f7f35', 0.45, { side: 2 });
    const petal = new SphereGeometry(0.03, 10, 8);
    petal.scale(0.8, 2.1, 0.45);
    petal.translate(0, 0.05, 0);
    const white = matte('#fffafc', 0.5);
    const lilies: Object3D[] = [];
    const spots = [[1.02, 0.62], [0.6, 0.86], [1.3, 0.2], [-0.95, 0.72], [-0.45, 0.95], [0.1, 0.98], [-1.35, 0.1]]; // prettier-ignore
    spots.forEach(([x, z], i) => {
        const lily = new Group();
        lily.position.set(x, 0.05, z);
        const flat = put(lily, pad, leaf);
        flat.rotation.set(-Math.PI / 2, 0, i * 1.7);
        if (i % 2 === 0) {
            for (let ring = 0; ring < 3; ring++)
                for (let k = 0; k < 8; k++) {
                    const p = put(lily, petal, white, 0, 0.02, 0);
                    p.rotation.set(0, (k + ring / 2) * (Math.PI / 4), 0, 'YXZ');
                    p.rotateX(1.15 - ring * 0.38);
                }
            put(lily, new SphereGeometry(0.022, 10, 8), matte('#ffc21a', 0.8), 0, 0.055, 0);
        }
        group.add(lily);
        lilies.push(lily);
    });
    stand(group, pond.x, pond.z, 0.75);
    return {
        group,
        update() {
            const t = wind.value;
            ripple.offset.set(t * 0.02, t * 0.035);
            boat.position.set(-0.15 + Math.sin(t * 0.13) * 0.42, 0.02 + Math.sin(t * 1.5) * 0.012, -0.2);
            boat.rotation.set(Math.sin(t * 1.2) * 0.04, 0.22 + Math.sin(t * 0.13 + 1) * 0.1, Math.sin(t * 0.9) * 0.025);
            lilies.forEach((lily, i) => (lily.position.y = 0.045 + Math.sin(t * 1.4 + i) * 0.008));
        },
    };
}

/** The national flag, flying. */
function flag(wind: IUniform<number>) {
    const group = new Group();
    put(group, new CylinderGeometry(0.022, 0.03, 3.6, 10), matte('#d9d6cc', 0.5), 0, 1.8, 0);
    put(group, new SphereGeometry(0.045, 14, 10), metal('#d8a531'), 0, 3.62, 0);
    const weave = painted(200, 120, (c) => {
        c.fillStyle = '#006a4e';
        c.fillRect(0, 0, 200, 120);
        c.fillStyle = '#f42a41';
        c.beginPath();
        c.arc(90, 60, 40, 0, 7);
        c.fill();
    });
    const sheet = new PlaneGeometry(1.25, 0.75, 22, 8).translate(0.625, 0, 0);
    const still = Float32Array.from(sheet.attributes.position.array);
    const silk = put(group, sheet, matte('#ffffff', 0.65, { map: weave, side: 2 }), 0.02, 3.18, 0);
    silk.frustumCulled = false;
    stand(group, -1.75, -3.1, 0);
    return {
        group,
        update() {
            const place = sheet.attributes.position;
            for (let i = 0; i < place.count; i++) {
                const x = still[i * 3];
                const y = still[i * 3 + 1];
                const free = x / 1.25;
                place.setZ(i, Math.sin(x * 5 - wind.value * 5 + y * 1.4) * 0.12 * free);
                place.setY(i, y - free * free * 0.1 + Math.sin(x * 4 - wind.value * 4) * 0.03 * free);
            }
            place.needsUpdate = true;
            sheet.computeVertexNormals();
        },
    };
}

/** A village school with a tin roof. */
function school() {
    const g = new Group();
    const wall = matte('#f0dfbd', 0.95);
    const wood = matte('#1e6a55', 0.8);
    put(g, new BoxGeometry(2.8, 0.95, 1.1), wall, 0, 0.47, 0);
    put(g, new BoxGeometry(3.1, 0.1, 1.7), matte('#b56a45', 0.95), 0, 0.03, 0.2);
    const waves = painted(
        256,
        8,
        (c) => {
            for (let x = 0; x < 256; x++) {
                const v = 128 + Math.sin((x / 256) * Math.PI * 2 * 26) * 120;
                c.fillStyle = `rgb(${v},${v},${v})`;
                c.fillRect(x, 0, 1, 8);
            }
        },
        false,
    );
    const tin = matte('#c9ced0', 0.42, { metalness: 0.65, bumpMap: waves, bumpScale: 6 });
    for (const side of [-1, 1]) {
        const roof = put(g, new BoxGeometry(3.3, 0.03, 1.05), tin, 0, 1.16, side * 0.44);
        roof.rotation.x = side * 0.48;
    }
    for (const x of [-1.0, 0.98]) put(g, new BoxGeometry(0.4, 0.4, 0.04), wood, x, 0.52, 0.56);
    put(g, new BoxGeometry(0.38, 0.72, 0.04), wood, 0, 0.38, 0.56);
    for (const x of [-1.4, -0.5, 0.5, 1.4]) put(g, new CylinderGeometry(0.03, 0.03, 0.95, 8), wall, x, 0.5, 0.95);
    g.rotation.y = 0.35;
    return stand(g, -4.6, -6.6, 0.3);
}

/** A hurricane lamp, for studying after dark. It is lit when the site is dark. */
export function lantern() {
    const g = new Group();
    const tin = metal('#8f3324', 0.42);
    put(
        g,
        turned([
            [0, 0],
            [0.2, 0],
            [0.21, 0.03],
            [0.21, 0.13],
            [0.15, 0.17],
            [0.09, 0.19],
            [0.09, 0.23],
            [0, 0.23],
        ]),
        tin,
    );
    put(
        g,
        turned([
            [0.09, 0.56],
            [0.13, 0.57],
            [0.12, 0.62],
            [0.06, 0.67],
            [0.06, 0.73],
            [0.08, 0.74],
            [0, 0.78],
        ]),
        tin,
    );
    const flame = matte('#ffd9a0', 1, { emissive: '#ff9a2e', emissiveIntensity: 0 });
    const fire = put(
        g,
        turned(
            [
                [0, 0],
                [0.03, 0.035],
                [0.024, 0.08],
                [0, 0.16],
            ],
            12,
        ),
        flame,
        0,
        0.25,
        0,
    );
    fire.castShadow = false;
    put(
        g,
        turned([
            [0.09, 0.23],
            [0.135, 0.32],
            [0.13, 0.44],
            [0.085, 0.56],
        ]),
        glass('#fff4dc', 0.25),
    );
    for (const side of [-1, 1])
        put(g, wire([side * 0.19, 0.1, 0], [side * 0.27, 0.42, 0], [side * 0.1, 0.62, 0], 0.013), tin);
    put(g, wire([-0.16, 0.6, 0], [0, 1.12, 0], [0.16, 0.6, 0], 0.009), metal('#777'));
    const light = new PointLight('#ff9b3d', 0, 9, 1.6);
    light.position.set(0, 0.42, 0.15);
    g.add(light);
    return { group: g, flame, light, fire };
}

export async function makeLand(rich: boolean, wind: IUniform<number>) {
    const group = new Group();
    const roll = dice(2);
    const soil = painted(512, 512, (c) => {
        c.fillStyle = '#5a8f30';
        c.fillRect(0, 0, 512, 512);
        for (let i = 0; i < 9000; i++) {
            c.fillStyle = ['#4a7d28', '#6fa53a', '#3f6f26', '#7d8f3c'][Math.floor(roll() * 4)];
            c.globalAlpha = 0.35;
            c.fillRect(roll() * 512, roll() * 512, 2, 3 + roll() * 6);
        }
    });
    soil.wrapS = soil.wrapT = RepeatWrapping;
    soil.repeat.set(26, 26);
    const hill = put(
        group,
        new SphereGeometry(R, 120, 60, 0, Math.PI * 2, 0, 0.75),
        matte('#ffffff', 1, { map: soil }),
        0,
        -R,
        0,
    );
    hill.castShadow = false;
    await breathe();
    group.add(meadow(rich ? 26000 : 9000, rich ? 10 : 5, wind));
    await breathe();
    group.add(mustard(rich ? 900 : 380, rich ? 8 : 4, wind));
    await breathe();
    group.add(grove(rich ? 15000 : 6000), school());
    await breathe();
    const [trees, lake, colors] = [palms(wind), water(wind), flag(wind)];
    group.add(trees.group, lake.group, colors.group);
    return {
        group,
        update() {
            trees.update();
            lake.update();
            colors.update();
        },
    };
}
