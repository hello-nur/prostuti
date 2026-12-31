import { NodeIO, getBounds } from '@gltf-transform/core';
import { ALL_EXTENSIONS } from '@gltf-transform/extensions';
import {
    weld,
    simplify,
    meshopt,
    prune,
    dedup,
    textureCompress,
    mergeDocuments,
    unpartition,
} from '@gltf-transform/functions';
import { MeshoptEncoder as E, MeshoptDecoder as D, MeshoptSimplifier as S } from 'meshoptimizer';
import sharp from 'sharp';
import d from 'draco3dgltf';
import fs from 'fs';
await E.ready;
await S.ready;
const io = new NodeIO().registerExtensions(ALL_EXTENSIONS).registerDependencies({
    'meshopt.encoder': E,
    'meshopt.decoder': D,
    'draco3d.decoder': await d.createDecoderModule(),
});
const O = '/home/user/prostuti/server/public/images/home/hall/';
fs.mkdirSync(O, { recursive: true });
const L = {
    triceratops: [['trike'], [-0.7018562, 0, 0, 0.7123187], 0.42],
    shuttle: [['shuttle'], [-0.6601129, 0.335421, 0.2990063, 0.601946], 0.3],
    bell: [['bell'], [0, 1, 0, 0.0002037], 0.5],
    apollo: [['apollo1', 'apollo2'], null, 0.22],
    morse: [['morse'], null, 0.3],
    coil: [['coil'], null, 0.35],
};
for (const n of process.argv[2]?.split(',') ?? Object.keys(L)) {
    const [f, q, r] = L[n];
    const x = await io.read(`/tmp/as/gl/${f[0]}_u.glb`);
    for (const g of f.slice(1)) mergeDocuments(x, await io.read(`/tmp/as/gl/${g}_u.glb`));
    const ss = x.getRoot().listScenes();
    const kids = ss.flatMap((s) => s.listChildren());
    ss.slice(1).forEach((s) => s.dispose());
    const s = ss[0];
    const root = x.createNode(n),
        turn = x.createNode('turn');
    kids.forEach((k) => turn.addChild(k));
    if (q) turn.setRotation(q);
    root.addChild(turn);
    s.addChild(root);
    const b = getBounds(s);
    const w = Math.max(b.max[0] - b.min[0], b.max[2] - b.min[2]),
        k = 2 / w;
    root.setScale([k, k, k]).setTranslation([
        (-(b.min[0] + b.max[0]) / 2) * k,
        -b.min[1] * k,
        (-(b.min[2] + b.max[2]) / 2) * k,
    ]);
    await x.transform(
        dedup(),
        weld(),
        simplify({ simplifier: S, ratio: r, error: 0.002 }),
        prune(),
        unpartition(),
        textureCompress({ encoder: sharp, targetFormat: 'webp', resize: [1024, 1024], quality: 78 }),
        meshopt({ encoder: E, level: 'medium' }),
    );
    await io.write(O + n + '.glb', x);
    const c = getBounds(s);
    console.log(
        n,
        ((fs.statSync(O + n + '.glb').size / 1024) | 0) + 'KB',
        c.max.map((v) => v.toFixed(2)),
        x
            .getRoot()
            .listMeshes()
            .flatMap((m) => m.listPrimitives().map((p) => (p.getIndices().getCount() / 3) | 0)),
        x
            .getRoot()
            .listMaterials()
            .map((m) =>
                [
                    !!m.getBaseColorTexture(),
                    !!m.getNormalTexture(),
                    !!m.getMetallicRoughnessTexture(),
                    !!m.getOcclusionTexture(),
                    m.getMetallicFactor(),
                    m.getRoughnessFactor(),
                ].join(),
            ),
    );
}
