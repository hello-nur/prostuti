import * as THREE from 'three';
import { flat, glow, laid, makeStudio, type MakeScene, part, vapour } from './studio';

/** Colors the liquid turns to, one drop after the other. */
const colors = ['#1f7fd6', '#12a878', '#ee8a1c', '#cf2f78'];
/** Where the flask stands. */
const place = new THREE.Vector3(-0.035, 0, -0.031);
const level = 0.066;
const inside = (y: number) => 0.0662 - ((y - 0.0105) / (0.117 - 0.0105)) * 0.0442;

const around = `uniform sampler2D room;
    vec3 see(vec3 d){return texture2D(room,vec2(atan(d.z,d.x)*.15915494+.5,asin(clamp(d.y,-1.,1.))*.31830989+.5)).rgb*6.;}`;
const vertex = `varying vec3 at,facing;void main(){vec4 p=modelMatrix*vec4(position,1.);at=p.xyz;
    facing=normalize(mat3(modelMatrix)*normal);gl_Position=projectionMatrix*viewMatrix*p;}`;
const finish = '\n#include <tonemapping_fragment>\n#include <colorspace_fragment>\n';

/** Clear glass: only what it mirrors, and a dark edge where one looks along it. */
const glassLook = (room: THREE.Texture, side: THREE.Side) =>
    new THREE.ShaderMaterial({
        uniforms: { room: { value: room } },
        vertexShader: vertex,
        fragmentShader: `varying vec3 at,facing;${around}
            void main(){vec3 v=normalize(at-cameraPosition),n=normalize(facing);if(dot(v,n)>0.)n=-n;
            float edge=1.-abs(dot(v,n)),f=.04+.96*pow(edge,5.);
            vec3 c=see(reflect(v,n))*f*1.15+see(refract(v,n,.72))*.05*edge;
            gl_FragColor=vec4(c,clamp(pow(edge,3.)*.62+.03,0.,1.));${finish}gl_FragColor.a=clamp(pow(edge,3.)*.62+.03,0.,1.);}`,
        side,
        transparent: true,
        depthWrite: false,
        blending: THREE.CustomBlending,
        blendSrc: THREE.OneFactor,
        blendDst: THREE.OneMinusSrcAlphaFactor,
    });

/** A chemistry bench in the evening. Drops fall into the flask, and its color turns; a tap lets one fall. */
export const makeScene: MakeScene<null> = async (options) => {
    const studio = makeStudio(options, { side: 0.42, low: -0.1, high: 0.4 });
    const { scene, still } = studio;
    const [things, bench, back, coil, iron, room] = await Promise.all([
        studio.model('lab/lab'),
        studio.picture('lab/bench', { flip: true }),
        studio.picture('lab/back', { flip: true, mirrored: true }),
        studio.picture('lab/coil'),
        studio.picture('lab/iron'),
        studio.picture('lab/env', { flip: true }),
    ]);
    scene.environment = studio.surround(room.clone());
    const shelf = flat(2.934 * 2, 1.222, new THREE.MeshBasicMaterial({ map: back }));
    const uv = shelf.geometry.attributes.uv;
    for (let i = 0; i < uv.count; i++) uv.setX(i, uv.getX(i) * 2 - 0.5);
    shelf.position.set(0, 0.235, -0.6);
    (shelf.material as THREE.MeshBasicMaterial).color.setScalar(1.6);
    (things.getObjectByName('coil') as THREE.Mesh).material = studio.lit(coil, 1.5, 0.4, 0.3);
    (things.getObjectByName('iron') as THREE.Mesh).material = studio.lit(iron, 1, 0.35, 0.6);
    scene.add(things, shelf, laid(2, 0.92, studio.lit(bench, 0.5, 0.2, 1.1), 0, 0, 0.04));

    // ---- the flask and the glass the drops come from
    const flask = new THREE.Group();
    flask.position.copy(place);
    const outline = [
        [0, 0],
        [0.06, 0],
        [0.066, 0.002],
        [0.0688, 0.008],
        [0.0682, 0.013],
        [0.0245, 0.116],
        [0.0228, 0.123],
        [0.0225, 0.13],
        [0.0225, 0.155],
        [0.0235, 0.159],
        [0.0262, 0.161],
        [0.0262, 0.1635],
        [0.0245, 0.165],
        [0.0212, 0.1635],
        [0.0208, 0.155],
        [0.0208, 0.125],
    ].map(([x, y]) => new THREE.Vector2(x, y));
    const shape = new THREE.LatheGeometry(outline, 72);
    const backGlass = new THREE.Mesh(shape, glassLook(room, THREE.BackSide));
    const frontGlass = new THREE.Mesh(shape, glassLook(room, THREE.FrontSide));
    backGlass.renderOrder = 1;
    frontGlass.renderOrder = 6;

    const tint = {
        room: { value: room },
        time: { value: 0 },
        from: { value: new THREE.Color(colors[0]) },
        to: { value: new THREE.Color(colors[1]) },
        turned: { value: 0 },
        hit: { value: 9 },
        foot: { value: place },
    };
    const noise = `float h(vec3 p){return fract(sin(dot(p,vec3(127.1,311.7,74.7)))*43758.5);}
        float ns(vec3 p){vec3 i=floor(p),f=fract(p);f=f*f*(3.-2.*f);return mix(mix(mix(h(i),h(i+vec3(1,0,0)),f.x),mix(h(i+vec3(0,1,0)),h(i+vec3(1,1,0)),f.x),f.y),mix(mix(h(i+vec3(0,0,1)),h(i+vec3(1,0,1)),f.x),mix(h(i+vec3(0,1,1)),h(i+vec3(1,1,1)),f.x),f.y),f.z);}`;
    const liquid = new THREE.ShaderMaterial({
        uniforms: tint,
        vertexShader: vertex,
        fragmentShader:
            `varying vec3 at,facing;uniform float time,turned,hit;uniform vec3 from,to,foot;${around}${noise}
            void main(){vec3 p=at-foot,v=normalize(at-cameraPosition),n=normalize(facing);
            float top=smoothstep(.9,.99,n.y);
            if(top>.5){float r=length(p.xz);n=normalize(vec3(p.x/max(r,.001)*sin(r*420.-hit*34.)*.22*exp(-hit*1.4)+(n1(p.xz*90.+time*.7)-.5)*.10,1.,p.z/max(r,.001)*sin(r*420.-hit*34.)*.22*exp(-hit*1.4)));}
            float f=.02+.98*pow(1.-max(dot(-v,n),0.),5.);
            // The color goes down from the drop in threads and clouds, then everywhere.
            float cloud=ns(vec3(p.x*46.,p.y*38.+time*.32,p.z*46.))*.65+ns(p*130.+vec3(0,time*.5,0))*.35;
            float depth=(${level.toFixed(4)}-p.y)/${level.toFixed(4)}+length(p.xz)*5.;
            float here=smoothstep(0.,.35,turned*2.35-depth*.9-(1.-cloud)*.75);
            vec3 color=mix(from,to,here);
            // A round body of water shows the room behind it upside down, the more colored the more there is of it.
            vec3 d=refract(v,n,.75);d=normalize(vec3(-d.x*1.2,d.y,d.z));
            float thick=top>.5?.75:pow(max(dot(-v,n),0.),.7)*mix(1.25,.62,p.y/${level.toFixed(4)});
            vec3 clear=exp(-(1.-color)*(1.-color)*thick*2.3);
            vec3 behind=see(d)*.75+.09;
            // Light from the lamp on the left goes through and gathers on the far side, low down.
            float through=pow(clamp(dot(n,normalize(vec3(.75,-.35,.45)))*.5+.5,0.,1.),3.);
            vec3 pale=mix(color,vec3(1.),.22);
            vec3 c=behind*clear*1.9+pale*pale*(.02+.85*through*through)+color*.055*(.4+.6*cloud);
            c*=mix(1.,.55,pow(1.-max(dot(-v,n),0.),2.)*(1.-top));
            c=mix(c,see(reflect(v,n)),f);
            gl_FragColor=vec4(c,1.);${finish}}`.replace(
                'void main',
                'float n1(vec2 p){return ns(vec3(p,time*.4));}void main',
            ),
    });
    const water = new THREE.Mesh(
        new THREE.LatheGeometry(
            [
                [0, 0.003],
                [0.059, 0.0032],
                [0.0652, 0.006],
                [0.0664, 0.011],
                [inside(level) - 0.0004, level - 0.0006],
                [inside(level), level],
            ].map(([x, y]) => new THREE.Vector2(x, y)),
            72,
        ),
        liquid,
    );
    const surface = new THREE.Mesh(new THREE.CircleGeometry(inside(level), 64), liquid);
    surface.rotation.x = -Math.PI / 2;
    surface.position.y = level;
    water.renderOrder = surface.renderOrder = 2;
    flask.add(backGlass, water, surface, frontGlass);

    // ---- bubbles: each rises from the bottom along the glass, grows, and stays a moment at the top
    const count = 70;
    const seeds = Array.from({ length: count }, () => [Math.random(), Math.random(), Math.random(), Math.random()]);
    const bubbles = new THREE.InstancedMesh(
        new THREE.SphereGeometry(1, 12, 8),
        new THREE.ShaderMaterial({
            uniforms: { room: { value: room }, tone: { value: new THREE.Color() } },
            vertexShader: vertex
                .replace('modelMatrix*vec4(position,1.)', 'modelMatrix*instanceMatrix*vec4(position,1.)')
                .replace('*normal)', '*mat3(instanceMatrix)*normal)'),
            fragmentShader: `varying vec3 at,facing;uniform vec3 tone;${around}void main(){vec3 v=normalize(at-cameraPosition),n=normalize(facing);
                float edge=1.-abs(dot(v,n));vec3 c=see(reflect(v,n))*(.12+pow(edge,2.)*.6)+tone*(.25+edge*.6);float a=clamp(.16+pow(edge,1.6)*.75,0.,1.);
                gl_FragColor=vec4(c,a);${finish}}`,
            transparent: true,
            depthWrite: false,
            depthTest: false,
        }),
        count,
    );
    bubbles.renderOrder = 4;
    bubbles.frustumCulled = false;
    flask.add(bubbles);
    scene.add(flask);

    const pipe = new THREE.Group();
    pipe.position.copy(place);
    const tube = new THREE.LatheGeometry(
        [
            [0, 0.236],
            [0.0012, 0.2362],
            [0.0016, 0.245],
            [0.0046, 0.262],
            [0.0048, 0.35],
            [0.0058, 0.351],
            [0.0058, 0.354],
        ].map(([x, y]) => new THREE.Vector2(x, y)),
        32,
    );
    const pull = new THREE.Mesh(
        new THREE.LatheGeometry(
            [
                [0.0062, 0.35],
                [0.0066, 0.352],
                [0.0066, 0.362],
                [0.0102, 0.374],
                [0.0108, 0.392],
                [0.0078, 0.405],
                [0, 0.4085],
            ].map(([x, y]) => new THREE.Vector2(x, y)),
            32,
        ),
        new THREE.MeshStandardMaterial({ color: '#7c2418', roughness: 0.55, envMapIntensity: 2.2 }),
    );
    const fill = new THREE.Mesh(
        new THREE.CylinderGeometry(0.0038, 0.0038, 0.062, 24).translate(0, 0.294, 0),
        new THREE.MeshStandardMaterial({
            color: colors[1],
            roughness: 0.15,
            envMapIntensity: 2.2,
            emissive: colors[1],
            emissiveIntensity: 0.12,
        }),
    );
    const tubeGlass = new THREE.Mesh(tube, glassLook(room, THREE.FrontSide));
    tubeGlass.renderOrder = 6;
    pipe.add(pull, fill, tubeGlass);
    const drop = new THREE.Mesh(new THREE.SphereGeometry(0.0034, 20, 14), fill.material);
    drop.renderOrder = 3;
    pipe.add(drop);
    scene.add(pipe);

    // ---- light through the liquid falls on the bench, and under the glass it is dark
    const under = glow('#000', 1).material.map!;
    const shadow = laid(
        0.3,
        0.24,
        new THREE.MeshBasicMaterial({
            color: '#000',
            alphaMap: under,
            map: under,
            transparent: true,
            opacity: 0.95,
            depthWrite: false,
        }),
        place.x + 0.02,
        0.0008,
        place.z + 0.01,
    );
    const cast = laid(
        0.34,
        0.2,
        new THREE.MeshBasicMaterial({
            map: under,
            transparent: true,
            blending: THREE.AdditiveBlending,
            depthWrite: false,
        }),
        place.x + 0.075,
        0.0012,
        place.z + 0.045,
    );
    scene.add(shadow, cast);
    const steam = vapour(0.09, 0.2, 0.22);
    steam.mesh.position.set(place.x, 0.262, place.z);
    steam.mesh.renderOrder = 7;
    scene.add(steam.mesh);

    let index = 0;
    /** Seconds since the drop began to fall. */
    let since = still ? 99 : -2.2;
    const letFall = () => {
        if (since < 4 && since > 0) return;
        if (since > 4) {
            index = (index + 1) % colors.length;
            tint.from.value.set(colors[index]);
            tint.to.value.set(colors[(index + 1) % colors.length]);
            tint.turned.value = 0;
        }
        since = 0;
        const next = fill.material;
        next.color.copy(tint.to.value);
        next.emissive.copy(tint.to.value);
    };
    const matrix = new THREE.Matrix4();
    const now = new THREE.Color();
    const at = new THREE.Vector3();
    studio.start((dt) => {
        const { time } = studio;
        since += dt;
        if (since > 8 && !still) letFall();
        tint.time.value = still ? 1 : time;
        const grown = part(since, 0, 0.7);
        const fall = Math.max(0, since - 0.75);
        const y = 0.2345 - 4.9 * fall * fall;
        drop.visible = since >= 0 && y > level;
        drop.position.y = y;
        drop.scale.set(grown, grown * (fall ? 1.12 : 1.3), grown);
        const hit = since - 0.75 - 0.185;
        tint.hit.value = hit > 0 ? hit : 9;
        tint.turned.value = still && since > 90 ? 0 : part(hit, 0, 3);
        now.copy(tint.from.value).lerp(tint.to.value, part(hit, 0.6, 2.6));
        (cast.material as THREE.MeshBasicMaterial).color.copy(now).multiplyScalar(0.9);
        (bubbles.material as THREE.ShaderMaterial).uniforms.tone.value.copy(now);
        const busy = hit > 0 && hit < 3.4;
        seeds.forEach(([a, b, c, d], i) => {
            const life = still ? c : (time * (0.16 + 0.2 * b) + c) % 1;
            const climb = Math.min(1, life * 1.12);
            const high = 0.006 + climb * climb * (level - 0.0075);
            const r = inside(high) * (0.2 + 0.72 * Math.sqrt(a));
            const round = d * Math.PI * 2 + Math.sin(time * 2 + i) * 0.05;
            const show = busy || i < 34 ? 1 : 0;
            const size =
                (0.0007 + 0.0019 * a * b + 0.0009 * climb) * Math.min(1, life * 9) * (life > 0.97 ? 0 : 1) * show;
            matrix.makeScale(size, size, size).setPosition(Math.cos(round) * r, high, Math.sin(round) * r);
            bubbles.setMatrixAt(i, matrix);
        });
        bubbles.instanceMatrix.needsUpdate = true;
        steam.power.value = 0.16 + (busy ? 0.3 * part(hit, 0, 0.6) * (1 - part(hit, 2, 3.4)) : 0);
        steam.rise(still ? 0 : time, studio.camera);
        const wide = studio.camera.aspect > 1.2;
        studio.fit(0.4, wide ? 0.56 : 0.56);
        studio.look(at.set(0, 0.145, 0), 0.8, 0.11, wide ? -0.2 : 0.02, wide ? 0 : -0.03);
    });

    return { set: () => undefined, turn: studio.turn, tap: letFall, destroy: studio.destroy };
};
