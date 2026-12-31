import * as THREE from 'three';
import { beyond, clamp, glow, laid, makeStudio, type MakeScene, mix, part, shadeOnly, shadowLight } from './studio';

/** Scanned by the Smithsonian and free for all to use (CC0). Width on the stand, and the side that faces the visitor first. */
const objects = {
    triceratops: { size: 0.56, face: 0.5 },
    bell: { size: 0.56, face: 0.7 },
    apollo: { size: 0.37, face: 0.3 },
    shuttle: { size: 0.57, face: 0.7 },
    coil: { size: 0.4, face: 1.1 },
    morse: { size: 0.47, face: 0.35 },
};
export type HallObject = keyof typeof objects;

/** A dark museum hall. The object on the stand turns with the visitor's finger; when it changes, the lights go out first. */
export const makeScene: MakeScene<HallObject> = async (options) => {
    const studio = makeStudio(options, { side: 0.4, low: -0.12, high: 0.3, shadows: true });
    const { scene, still } = studio;
    const get = async (name: HallObject) => {
        const thing = await studio.model(`hall/${name}`);
        thing.traverse((o) => {
            if (!(o instanceof THREE.Mesh)) return;
            o.castShadow = o.receiveShadow = true;
            const m = o.material as THREE.MeshStandardMaterial;
            m.envMapIntensity = 2.4;
            m.metalness = name === 'morse' || name === 'coil' ? 0.35 : 0.05;
            m.side = THREE.DoubleSide;
        });
        const { size, face } = objects[name];
        thing.scale.setScalar(size);
        thing.rotation.y = face;

        return thing;
    };
    let wanted = options.input;
    const [room, wallMap, floorMap, standMap, env, first] = await Promise.all([
        studio.model('hall/hall'),
        studio.picture('hall/wall', { mirrored: true }),
        studio.picture('hall/floor', { flip: true, mirrored: true }),
        studio.picture('hall/stand'),
        studio.picture('hall/env', { flip: true }),
        get(wanted),
    ]);
    scene.environment = studio.surround(env);
    const wall = studio.lit(wallMap, 0.6);
    const ground = studio.lit(floorMap, 0.7, 0.35, 0.8);
    const stone = studio.lit(standMap, 1.5, 0.4, 0.25);
    (room.getObjectByName('wall') as THREE.Mesh).material = wall;
    (room.getObjectByName('stand') as THREE.Mesh).material = stone;
    const floor = beyond(laid(18, 9.8, ground, 0, -0.8, 2.7));
    scene.add(room, floor);

    const table = new THREE.Group();
    table.add(first);
    scene.add(table);
    let shown: HallObject = wanted;

    const key = shadowLight('#ffdcb0', 5.4, 1.6);
    key.position.set(-1.5, 2.9, 1.6);
    key.shadow.mapSize.set(1024, 1024);
    key.shadow.bias = -0.0008;
    key.shadow.normalBias = 0.004;
    const cool = new THREE.DirectionalLight('#9dc4ff', 1.7);
    cool.position.set(1.9, 2.4, -0.9);
    const shade = shadeOnly(0.62);
    const catcher = new THREE.Mesh(new THREE.CircleGeometry(0.61, 64), shade);
    catcher.rotation.x = -Math.PI / 2;
    catcher.position.y = 0.002;
    catcher.receiveShadow = true;
    scene.add(key, cool, catcher);
    // The air in the beam of the lamp.
    const beam = glow('#ffcf96', 2.6);
    beam.position.set(-0.1, 0.5, -0.7);
    beam.material.opacity = 0.22;
    scene.add(beam);

    let next: Promise<THREE.Object3D> | null = null;
    let ready: THREE.Object3D | null = null;
    let dim = 0;
    let turn = 0;
    let push = 0;
    const at = new THREE.Vector3();
    studio.scene.background = new THREE.Color('#050b0a');
    studio.start((dt) => {
        if (wanted !== shown && !next) {
            const name = wanted;
            next = get(name);
            next.then(
                (thing) => {
                    ready = thing;
                    shown = name;
                },
                () => {
                    // It didn't load: the one on the stand stays.
                    wanted = shown;
                    next = null;
                },
            );
        }
        dim = clamp(dim + (next ? 3.2 : -1.5) * dt, 0, 1);
        if (ready && dim === 1) {
            for (const old of table.children.slice()) {
                table.remove(old);
                old.traverse((o) => {
                    if (!(o instanceof THREE.Mesh)) return;
                    o.geometry.dispose();
                    const m = o.material as THREE.MeshStandardMaterial;
                    for (const map of [m.map, m.normalMap, m.aoMap]) map?.dispose();
                    m.dispose();
                });
            }
            table.add(ready);
            turn = -0.9;
            ready = null;
            next = null;
        }
        const on = 1 - part(dim, 0, 1) * 0.97;
        key.intensity = 5.4 * on;
        cool.intensity = 1.7 * on;
        wall.emissiveIntensity = mix(0.2, 0.6, on);
        ground.emissiveIntensity = 0.7 * on;
        stone.emissiveIntensity = 1.5 * on;
        shade.opacity = 0.62 * on;
        beam.material.opacity = 0.22 * on;
        if (!still && !studio.dragging) turn += dt * 0.16;
        turn += push;
        push *= Math.exp(-(studio.dragging ? 30 : 3.5) * dt);
        table.rotation.y = turn;
        const wide = studio.camera.aspect > 1.2;
        studio.fit(1.36 / 3.3, wide ? 0.62 : 0.5);
        studio.look(at.set(0, 0.2, 0), 3.3, 0.24, wide ? -0.2 : 0, wide ? -0.02 : -0.06);
    });

    return {
        set(name) {
            wanted = name;
        },
        turn(by) {
            studio.turn(by && { x: 0, y: by.y * 0.5 });
            if (by) push = by.x * 4.2;
        },
        destroy: studio.destroy,
    };
};
