import { NodeIO } from '@gltf-transform/core';
import { ALL_EXTENSIONS } from '@gltf-transform/extensions';
import { weld, meshopt, prune, dedup } from '@gltf-transform/functions';
import { MeshoptEncoder as E, MeshoptDecoder as D } from 'meshoptimizer';
await E.ready;
const io = new NodeIO()
    .registerExtensions(ALL_EXTENSIONS)
    .registerDependencies({ 'meshopt.encoder': E, 'meshopt.decoder': D });
const x = await io.read('/tmp/bl/out/desk.glb');
for (const m of x.getRoot().listMeshes())
    console.log(
        m.getName(),
        m
            .listPrimitives()
            .map((p) => [p.getAttribute('POSITION').getCount(), p.listSemantics().join()])
            .join(' '),
    );
await x.transform(
    dedup(),
    weld(),
    prune({ keepAttributes: true, keepLeaves: true }),
    meshopt({ encoder: E, level: 'medium', quantizePosition: 14, quantizeTexcoord: 14 }),
);
await io.write('/home/user/prostuti/server/public/images/home/desk/desk.glb', x);
