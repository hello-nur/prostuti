import { NodeIO } from '@gltf-transform/core';
import { ALL_EXTENSIONS } from '@gltf-transform/extensions';
import { weld, meshopt, prune, dedup } from '@gltf-transform/functions';
import { MeshoptEncoder as E, MeshoptDecoder as D } from 'meshoptimizer';
import fs from 'fs';
await E.ready;
const io = new NodeIO()
    .registerExtensions(ALL_EXTENSIONS)
    .registerDependencies({ 'meshopt.encoder': E, 'meshopt.decoder': D });
for (const n of process.argv.slice(2)) {
    const x = await io.read(`/tmp/bl/out/${n}.glb`);
    await x.transform(
        dedup(),
        weld(),
        prune({ keepAttributes: true, keepLeaves: true }),
        meshopt({ encoder: E, level: 'medium', quantizeTexcoord: 14 }),
    );
    const o = `/home/user/prostuti/server/public/images/home/${n}/${n}.glb`;
    await io.write(o, x);
    console.log(
        n,
        fs.statSync(o).size >> 10,
        'KB',
        x
            .getRoot()
            .listNodes()
            .map((n) => n.getName())
            .join(),
    );
}
