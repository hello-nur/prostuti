import * as THREE from 'three';
import { laid, makeStudio, type MakeScene, part, shadeOnly, shadowLight } from './studio';

const square = (file: number, rank: number) => new THREE.Vector3((file - 4.5) * 0.05, 0.0003, (4.5 - rank) * 0.05);
const start = square(4, 1);
const goal = square(4, 8);
const throne = square(7, 8);
/** Seconds the whole move takes, from the rook's lift to the pieces standing as before. */
const whole = 11;

/** A chess board late at night, one move before the end: the rook goes to the last rank, and the king falls. */
export const makeScene: MakeScene<null> = async (options) => {
    const studio = makeStudio(options, { side: 0.6, low: -0.18, high: 0.5, shadows: true });
    const { scene, still } = studio;
    const [pieces, board, table, baked, env] = await Promise.all([
        studio.model('chess/chess'),
        studio.picture('chess/board', { flip: true }),
        studio.picture('chess/table', { flip: true, mirrored: true }),
        studio.picture('chess/pieces'),
        studio.picture('chess/env', { flip: true }),
    ]);
    scene.environment = studio.surround(env);
    scene.background = new THREE.Color('#040507');
    const find = (name: string) => pieces.getObjectByName(name) as THREE.Mesh;
    find('pieces').material = studio.lit(baked, 1.2, 0.22, 0.5);
    const wood = (color: number[], roughness: number) =>
        new THREE.MeshStandardMaterial({
            color: new THREE.Color().setRGB(color[0], color[1], color[2], THREE.LinearSRGBColorSpace),
            roughness,
            envMapIntensity: 1.6,
        });
    // The file keeps a piece's own size and place in its mesh, so what moves is a group round it.
    const mover = (name: string, material: THREE.Material) => {
        const mesh = find(name);
        mesh.material = material;
        mesh.castShadow = mesh.receiveShadow = true;
        const group = new THREE.Group();
        group.add(mesh);
        scene.add(group);

        return group;
    };
    const rook = mover('mover', wood([0.66, 0.385, 0.155], 0.3));
    const king = mover('king', wood([0.05, 0.025, 0.016], 0.24));
    const side = new THREE.Mesh(
        new THREE.BoxGeometry(0.4505, 0.018, 0.4505),
        new THREE.MeshStandardMaterial({ color: '#1a0c07', roughness: 0.3, envMapIntensity: 1.2 }),
    );
    side.position.y = -0.0092;
    // The board's picture has an empty border of a few millimeters.
    const top = laid(0.451, 0.451, studio.lit(board, 0.8, 0.26, 0.25), 0, 0.0002, 0);
    const edges = top.geometry.attributes.uv;
    for (let i = 0; i < edges.count; i++) {
        edges.setXY(i, 0.5 + ((edges.getX(i) - 0.5) * 0.451) / 0.46, 0.5 + ((edges.getY(i) - 0.5) * 0.451) / 0.46);
    }
    scene.add(pieces, side, top, laid(3.6, 1.5, studio.lit(table, 0.36, 0.6, 0.4), 0, -0.0178, -0.15));
    // The table's picture is mirrored to the left and right only.
    const uv = (scene.children.at(-1) as THREE.Mesh).geometry.attributes.uv;
    for (let i = 0; i < uv.count; i++) uv.setX(i, uv.getX(i) * 2 - 0.5);

    const lamp = shadowLight('#ffbb78', 5.2, 0.62);
    lamp.position.set(-0.62, 0.78, -0.55);
    lamp.shadow.mapSize.set(1024, 1024);
    lamp.shadow.bias = -0.0006;
    lamp.shadow.normalBias = 0.0008;
    const moon = new THREE.DirectionalLight('#7aa8ff', 0.4);
    moon.position.set(0.8, 0.45, -0.75);
    const catcher = laid(0.45, 0.45, shadeOnly(0.66), 0, 0.0006, 0);
    catcher.receiveShadow = true;
    scene.add(lamp, moon, catcher);

    // The king turns over the edge of its foot, away from the rook.
    const edge = 0.0172;
    const down = new THREE.Vector3(1, 0, 0.12).normalize();
    const axis = new THREE.Vector3(down.z, 0, -down.x);
    const pivot = new THREE.Vector3();
    const place = (t: number) => {
        const go = part(t, 0.5, 1.9) - part(t, 8.6, 9.9);
        const lift = 0.022 * (part(t, 0, 0.5) - part(t, 1.9, 2.2) + part(t, 8.2, 8.6) - part(t, 9.9, 10.3));
        rook.position.lerpVectors(start, goal, go).setY(0.0003 + lift);
        rook.rotation.z = Math.sin(part(t, 0.5, 1.9) * Math.PI) * -0.05;
        // It trembles, then falls faster and faster, and bounces a little on the wood.
        const shake = t > 2.3 && t < 3.1 ? Math.sin((t - 2.3) * 24) * 0.05 * (t - 2.3) : 0;
        const f = Math.max(0, t - 3.1);
        const flat = 1.45;
        let angle = Math.min(flat, 0.05 * (Math.exp(f * 5) - 1));
        const landed = f - Math.log(flat / 0.05 + 1) / 5;
        if (landed > 0) angle = flat - Math.abs(Math.sin(landed * 13)) * 0.13 * Math.exp(-landed * 5);
        angle = (angle + shake) * (1 - part(t, 8.4, 9.6));
        pivot.copy(down).multiplyScalar(edge);
        king.quaternion.setFromAxisAngle(axis.set(down.z, 0, -down.x), -angle);
        king.position.copy(pivot).applyQuaternion(king.quaternion).multiplyScalar(-1).add(pivot).add(throne);
    };
    let clock = still ? 99 : -1.6;
    const at = new THREE.Vector3();
    place(-1);
    studio.start((dt) => {
        clock += dt;
        if (clock > whole + 3 && !still) clock = 0;
        place(clock > whole ? -1 : clock);
        const wide = studio.camera.aspect > 1.2;
        // While the rook moves, the camera follows it a little.
        const close = still ? 0 : part(clock, 0.4, 3) - part(clock, 7.6, 9.8);
        studio.fit(0.5 - close * 0.06, wide ? 0.68 : 0.5);
        studio.look(
            at.set(0.02 + close * 0.03, 0.01, -close * 0.05),
            0.74,
            0.5,
            wide ? 0.2 : 0,
            wide ? 0.0 : -0.05,
            studio.side - 0.42,
        );
    });

    return {
        set: () => undefined,
        turn: studio.turn,
        tap() {
            if (clock < 0 || clock > whole) clock = 0;
        },
        destroy: studio.destroy,
    };
};
