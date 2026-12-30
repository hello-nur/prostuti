import {
    BufferAttribute,
    BufferGeometry,
    type Color,
    type IUniform,
    InstancedBufferAttribute,
    InstancedBufferGeometry,
    Mesh,
    MeshStandardMaterial,
    Vector3,
} from 'three';

/** How far a point is from a surface: below zero inside it. */
export type Shape = (x: number, y: number, z: number) => number;

export function ball(cx: number, cy: number, cz: number, rx: number, ry = rx, rz = rx): Shape {
    return (x, y, z) => {
        const a = (x - cx) / rx;
        const b = (y - cy) / ry;
        const c = (z - cz) / rz;
        const near = Math.hypot(a, b, c);
        if (near < 0.001) return -Math.min(rx, ry, rz);
        return (near * (near - 1)) / Math.hypot(a / rx, b / ry, c / rz);
    };
}

/** A limb between two points, thicker at one end. */
export function limb(from: number[], to: number[], r1: number, r2: number): Shape {
    const [ax, ay, az] = from;
    const [bx, by, bz] = [to[0] - ax, to[1] - ay, to[2] - az];
    const long = bx * bx + by * by + bz * bz;
    return (x, y, z) => {
        const at = Math.min(1, Math.max(0, ((x - ax) * bx + (y - ay) * by + (z - az) * bz) / long));
        return Math.hypot(x - ax - bx * at, y - ay - by * at, z - az - bz * at) - (r1 + (r2 - r1) * at);
    };
}

/** Joins shapes like clay, with no seam between them. */
export function join(soft: number, ...shapes: Shape[]): Shape {
    return (x, y, z) => {
        let d = shapes[0](x, y, z);
        for (let i = 1; i < shapes.length; i++) {
            const e = shapes[i](x, y, z);
            const h = Math.max(soft - Math.abs(d - e), 0) / soft;
            d = Math.min(d, e) - (h * h * soft) / 4;
        }
        return d;
    };
}

/** Presses the second shape out of the first. */
export function press(soft: number, from: Shape, out: Shape): Shape {
    return (x, y, z) => {
        const d = from(x, y, z);
        const e = -out(x, y, z);
        const h = Math.max(soft - Math.abs(d - e), 0) / soft;
        return Math.max(d, e) + (h * h * soft) / 4;
    };
}

/** The skin around a shape, as a mesh (naive surface nets). box is its half size around the center. */
export function skin(shape: Shape, center: number[], box: number[], cell: number): BufferGeometry {
    const n = box.map((b) => Math.ceil((2 * b) / cell) + 2);
    const o = center.map((c, i) => c - box[i] - cell / 2);
    const [nx, ny, nz] = n;
    const at = (i: number, j: number, k: number) => i + nx * (j + ny * k);
    const field = new Float32Array(nx * ny * nz);
    // Blocks that lie wholly inside or outside are filled at once, so a phone does this in a moment.
    const step = 5;
    const reach = cell * step * 1.35;
    for (let k = 0; k < nz; k += step)
        for (let j = 0; j < ny; j += step)
            for (let i = 0; i < nx; i += step) {
                const half = (step - 1) / 2;
                const mid = shape(o[0] + (i + half) * cell, o[1] + (j + half) * cell, o[2] + (k + half) * cell);
                const far = Math.abs(mid) > reach;
                for (let c = k; c < Math.min(k + step, nz); c++)
                    for (let b = j; b < Math.min(j + step, ny); b++)
                        for (let a = i; a < Math.min(i + step, nx); a++)
                            field[at(a, b, c)] = far ? mid : shape(o[0] + a * cell, o[1] + b * cell, o[2] + c * cell);
            }

    const ids = new Int32Array(nx * ny * nz).fill(-1);
    const points: number[] = [];
    for (let k = 0; k < nz - 1; k++)
        for (let j = 0; j < ny - 1; j++)
            for (let i = 0; i < nx - 1; i++) {
                let hits = 0;
                let sx = 0;
                let sy = 0;
                let sz = 0;
                for (let e = 0; e < 12; e++) {
                    // Each of the cell's 12 edges: an axis, and which of the 4 edges along it.
                    const axis = e >> 2;
                    const u = e & 1;
                    const v = (e >> 1) & 1;
                    const a = [0, 0, 0];
                    a[(axis + 1) % 3] = u;
                    a[(axis + 2) % 3] = v;
                    const b = [...a];
                    b[axis] = 1;
                    const fa = field[at(i + a[0], j + a[1], k + a[2])];
                    const fb = field[at(i + b[0], j + b[1], k + b[2])];
                    if (fa < 0 === fb < 0) continue;
                    const m = fa / (fa - fb);
                    sx += a[0] + (b[0] - a[0]) * m;
                    sy += a[1] + (b[1] - a[1]) * m;
                    sz += a[2] + (b[2] - a[2]) * m;
                    hits++;
                }
                if (!hits) continue;
                ids[at(i, j, k)] = points.length / 3;
                points.push(
                    o[0] + (i + sx / hits) * cell,
                    o[1] + (j + sy / hits) * cell,
                    o[2] + (k + sz / hits) * cell,
                );
            }

    const faces: number[] = [];
    const strides = [1, nx, nx * ny];
    for (let k = 1; k < nz - 1; k++)
        for (let j = 1; j < ny - 1; j++)
            for (let i = 1; i < nx - 1; i++) {
                const here = at(i, j, k);
                for (let axis = 0; axis < 3; axis++) {
                    const inside = field[here] < 0;
                    if (inside === field[here + strides[axis]] < 0) continue;
                    const u = strides[(axis + 1) % 3];
                    const v = strides[(axis + 2) % 3];
                    const [a, b, c, d] = [ids[here], ids[here - u], ids[here - u - v], ids[here - v]];
                    if (inside) faces.push(a, b, c, a, c, d);
                    else faces.push(a, c, b, a, d, c);
                }
            }

    const normals = new Float32Array(points.length);
    const e = cell * 0.5;
    const normal = new Vector3();
    for (let i = 0; i < points.length; i += 3) {
        const [x, y, z] = [points[i], points[i + 1], points[i + 2]];
        normal
            .set(
                shape(x + e, y, z) - shape(x - e, y, z),
                shape(x, y + e, z) - shape(x, y - e, z),
                shape(x, y, z + e) - shape(x, y, z - e),
            )
            .normalize()
            .toArray(normals, i);
    }
    const geometry = new BufferGeometry();
    geometry.setAttribute('position', new BufferAttribute(new Float32Array(points), 3));
    geometry.setAttribute('normal', new BufferAttribute(normals, 3));
    geometry.setIndex(faces);
    return geometry;
}

/** The color of the coat at a point, and how long the fur is there. */
export type Coat = (x: number, y: number, z: number, out: Color) => number;

/**
 * Fur: the skin drawn again in thin layers, each a little further out, with only the hairs left on it.
 * wind is shared by the whole scene.
 */
export function furry(geometry: BufferGeometry, coat: Coat, scratch: Color, layers: number, wind: IUniform<number>) {
    const place = geometry.getAttribute('position');
    const colors = new Float32Array(place.count * 3);
    const lengths = new Float32Array(place.count);
    for (let i = 0; i < place.count; i++) {
        lengths[i] = coat(place.getX(i), place.getY(i), place.getZ(i), scratch);
        scratch.toArray(colors, i * 3);
    }
    geometry.setAttribute('color', new BufferAttribute(colors, 3));
    geometry.setAttribute('fur', new BufferAttribute(lengths, 1));

    const base = new Mesh(geometry, new MeshStandardMaterial({ vertexColors: true, roughness: 0.95, color: 0xbdb0a4 }));
    base.castShadow = true;
    base.receiveShadow = true;

    const shells = new InstancedBufferGeometry();
    shells.index = geometry.index;
    for (const name of ['position', 'normal', 'color', 'fur']) shells.setAttribute(name, geometry.getAttribute(name));
    shells.setAttribute(
        'layer',
        new InstancedBufferAttribute(
            Float32Array.from({ length: layers }, (_, i) => (i + 1) / layers),
            1,
        ),
    );
    shells.instanceCount = layers;
    const hair = new MeshStandardMaterial({ vertexColors: true, roughness: 0.8 });
    hair.onBeforeCompile = (shader) => {
        shader.uniforms.wind = wind;
        shader.vertexShader = shader.vertexShader
            .replace(
                '#include <common>',
                '#include <common>\nattribute float fur; attribute float layer; uniform float wind; varying float vLayer; varying vec3 vRoot; varying float vFur;',
            )
            .replace(
                '#include <begin_vertex>',
                `vec3 transformed = position + normal * fur * layer;
                float bend = layer * layer * fur;
                transformed.y -= bend * .55;
                transformed.x += bend * .3 * sin(wind * 1.7 + position.y * 3. + position.x * 2.);
                vLayer = layer; vRoot = position; vFur = fur;`,
            );
        shader.fragmentShader = shader.fragmentShader
            .replace(
                '#include <common>',
                `#include <common>
                varying float vLayer; varying vec3 vRoot; varying float vFur;
                float hash(vec3 p) { p = fract(p * .3183099 + .1); p *= 17.; return fract(p.x * p.y * p.z * (p.x + p.y + p.z)); }`,
            )
            .replace(
                '#include <color_fragment>',
                `#include <color_fragment>
                if (vFur < .004) discard;
                vec3 grid = vRoot * 62.;
                vec3 cell = floor(grid);
                float one = hash(cell);
                vec3 off = fract(grid) - .5 - (vec3(one, hash(cell + 7.), hash(cell + 13.)) - .5) * .5;
                if (vLayer > .35 + one * .65 || length(off) > .78 * (1. - vLayer * .72)) discard;
                diffuseColor.rgb *= mix(.5, 1.12, vLayer) * (.86 + one * .28);`,
            );
    };
    const fur = new Mesh(shells, hair);
    fur.frustumCulled = false;
    fur.receiveShadow = true;
    base.add(fur);
    return base;
}
