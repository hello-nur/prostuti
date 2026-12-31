import { NodeIO } from '@gltf-transform/core';
import { ALL_EXTENSIONS } from '@gltf-transform/extensions';
import d from 'draco3dgltf';
const io = new NodeIO()
    .registerExtensions(ALL_EXTENSIONS)
    .registerDependencies({ 'draco3d.decoder': await d.createDecoderModule() });
for (const n of process.argv.slice(2)) {
    const x = await io.read(`/tmp/as/gl/${n}.glb`);
    x.getRoot()
        .listExtensionsUsed()
        .filter((e) => /draco/i.test(e.extensionName))
        .forEach((e) => e.dispose());
    await io.write(`/tmp/as/gl/${n}_u.glb`, x);
    console.log(n);
}
