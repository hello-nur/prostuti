import {
    CanvasTexture,
    CurvePath,
    LatheGeometry,
    type Material,
    Mesh,
    MeshPhysicalMaterial,
    MeshStandardMaterial,
    type BufferGeometry,
    type Object3D,
    QuadraticBezierCurve3,
    RepeatWrapping,
    SRGBColorSpace,
    TubeGeometry,
    Vector2,
    Vector3,
} from 'three';

/** Lets the page answer a tap or a scroll between two pieces of heavy work. */
export const breathe = () => new Promise<void>((next) => setTimeout(next));

/** A repeatable stream of random numbers, so the hill looks the same on every visit. */
export function dice(seed: number) {
    let a = seed;
    return () => {
        a = (a + 0x6d2b79f5) | 0;
        let t = Math.imul(a ^ (a >>> 15), 1 | a);
        t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
        return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
}

export function painted(w: number, h: number, paint: (c: CanvasRenderingContext2D) => void, color = true) {
    const canvas = document.createElement('canvas');
    canvas.width = w;
    canvas.height = h;
    paint(canvas.getContext('2d')!);
    const texture = new CanvasTexture(canvas);
    if (color) texture.colorSpace = SRGBColorSpace;
    texture.anisotropy = 4;
    return texture;
}

export const matte = (color: number | string, roughness = 0.75, extra = {}) =>
    new MeshStandardMaterial({ color, roughness, ...extra });
export const metal = (color: number | string, roughness = 0.3) =>
    new MeshStandardMaterial({ color, roughness, metalness: 0.9 });
export const glass = (color: number | string = 0xe8fbff, opacity = 0.28) =>
    new MeshPhysicalMaterial({
        color,
        roughness: 0.04,
        transparent: true,
        opacity,
        clearcoat: 1,
        side: 2,
        depthWrite: false,
    });

/** A mesh that throws and takes shadows, set in place. */
export function put(parent: Object3D, geometry: BufferGeometry, material: Material, x = 0, y = 0, z = 0) {
    const mesh = new Mesh(geometry, material);
    mesh.position.set(x, y, z);
    mesh.castShadow = !material.transparent;
    mesh.receiveShadow = true;
    parent.add(mesh);
    return mesh;
}

/** A turned shape, such as a flask: pairs of radius and height. */
export const turned = (points: number[][], sides = 32) =>
    new LatheGeometry(
        points.map(([r, y]) => new Vector2(r, y)),
        sides,
    );

/** A rounded line through three points. */
export function wire(a: number[], b: number[], c: number[], r: number, parts = 14, sides = 6) {
    const path = new CurvePath<Vector3>();
    path.add(new QuadraticBezierCurve3(new Vector3(...a), new Vector3(...b), new Vector3(...c)));
    return new TubeGeometry(path as never, parts, r, sides);
}

/** Fine woven cloth, for book covers. */
export function cloth() {
    const roll = dice(5);
    const texture = painted(
        128,
        128,
        (c) => {
            c.fillStyle = '#808080';
            c.fillRect(0, 0, 128, 128);
            for (let y = 0; y < 128; y += 2)
                for (let x = 0; x < 128; x += 2) {
                    const v = 105 + ((x + y) % 4 ? 46 : 0) + roll() * 40;
                    c.fillStyle = `rgb(${v},${v},${v})`;
                    c.fillRect(x, y, 2, 2);
                }
        },
        false,
    );
    texture.wrapS = texture.wrapT = RepeatWrapping;
    texture.repeat.set(4, 4);
    return texture;
}

/** The long grain of cut wood. */
export function grain(light: string, dark: string) {
    const roll = dice(11);
    const texture = painted(256, 128, (c) => {
        c.fillStyle = light;
        c.fillRect(0, 0, 256, 128);
        c.strokeStyle = dark;
        for (let i = 0; i < 46; i++) {
            const y = roll() * 128;
            c.globalAlpha = 0.12 + roll() * 0.3;
            c.lineWidth = 0.5 + roll() * 1.8;
            c.beginPath();
            c.moveTo(0, y);
            c.bezierCurveTo(80, y + roll() * 12 - 6, 170, y + roll() * 12 - 6, 256, y);
            c.stroke();
        }
    });
    texture.wrapS = texture.wrapT = RepeatWrapping;
    return texture;
}
