import * as THREE from 'three';
import { clamp, glow, makeStudio, type MakeScene } from './studio';

const rad = Math.PI / 180;
/** A place on a ball of radius 1, as three wraps a picture of the world round it. */
const spotOn = (lat: number, lon: number) =>
    new THREE.Vector3(
        Math.cos(lat * rad) * Math.cos(lon * rad),
        Math.sin(lat * rad),
        -Math.cos(lat * rad) * Math.sin(lon * rad),
    );
const home = spotOn(23.8, 90.4);

/** The Earth from NASA's pictures, over Asia. Night comes, the lights go on, and Bangladesh has a mark of its own. */
export const makeScene: MakeScene<{ name: string }> = async (options) => {
    const studio = makeStudio(options, { side: 0.9, low: -0.35, high: 0.35 });
    const { scene, still, camera } = studio;
    const [day, night, asiaDay, asiaNight, clouds] = await Promise.all([
        studio.picture('earth/earth-day', { flip: true }),
        studio.picture('earth/earth-night', { flip: true }),
        studio.picture('earth/asia-day', { flip: true }),
        studio.picture('earth/asia-night', { flip: true }),
        studio.picture('earth/clouds', { flip: true, data: true }),
    ]);
    scene.background = new THREE.Color('#010308');
    const sun = { value: new THREE.Vector3() };
    const drift = { value: 0 };
    const vertexShader = `varying vec2 u;varying vec3 n,at;void main(){u=uv;n=normalize(mat3(modelMatrix)*normal);vec4 p=modelMatrix*vec4(position,1.);at=p.xyz;gl_Position=projectionMatrix*viewMatrix*p;}`;
    const end = '\n#include <tonemapping_fragment>\n#include <colorspace_fragment>\n';
    const globe = new THREE.Group();
    const ball = new THREE.Mesh(
        new THREE.SphereGeometry(1, 128, 96),
        new THREE.ShaderMaterial({
            uniforms: {
                day: { value: day },
                night: { value: night },
                asiaDay: { value: asiaDay },
                asiaNight: { value: asiaNight },
                clouds: { value: clouds },
                sun,
                drift,
            },
            vertexShader,
            fragmentShader: `varying vec2 u;varying vec3 n,at;uniform sampler2D day,night,asiaDay,asiaNight,clouds;uniform vec3 sun;uniform float drift;
                void main(){vec2 g=vec2(u.x*360.-180.,u.y*180.-90.),a=(g-vec2(48.,-22.))/vec2(84.,78.);
                vec2 e=min(a,1.-a);float near=smoothstep(0.,.06,min(e.x,e.y));
                vec3 land=mix(texture2D(day,u).rgb,texture2D(asiaDay,a).rgb,near);
                vec3 lamps=mix(texture2D(night,u).rgb,texture2D(asiaNight,a).rgb,near);
                vec3 m=normalize(n),v=normalize(cameraPosition-at);float l=dot(m,sun);
                float white=texture2D(clouds,vec2(u.x+drift,u.y)).r,veil=texture2D(clouds,vec2(u.x+drift+.0016,u.y+.0012)).r;
                float sea=smoothstep(.02,.10,land.b-land.r);
                vec3 c=land*(1.-veil*.5)*max(l,0.)*2.9;
                c+=sea*pow(max(dot(reflect(-sun,m),v),0.),42.)*vec3(1.,.82,.58)*1.0*step(0.,l);
                float dusk=smoothstep(.10,-.12,l);
                float lit=smoothstep(.09,.95,max(lamps.r,lamps.g));
                c+=(vec3(1.,.66,.30)*(lit*2.6+pow(lit,3.)*3.)+lamps*vec3(.12,.2,.42)+land*vec3(.012,.018,.035))*dusk*(1.-white*.72);
                float s=smoothstep(-.06,.32,l);
                c=mix(c,vec3(1.)*max(l,0.)*2.5+vec3(1.,.42,.16)*smoothstep(-.10,.04,l)*smoothstep(.26,.04,l)*.55,white*.9*s);
                float rim=pow(1.-max(dot(m,v),0.),3.2);
                c+=mix(vec3(.03,.06,.16),vec3(.30,.62,1.5),smoothstep(-.18,.3,l))*rim;
                gl_FragColor=vec4(c,1.);${end}}`,
        }),
    );
    globe.add(ball);
    const air = new THREE.Mesh(
        new THREE.SphereGeometry(1.035, 96, 64),
        new THREE.ShaderMaterial({
            uniforms: { sun },
            vertexShader,
            fragmentShader: `varying vec3 n,at;uniform vec3 sun;void main(){vec3 m=normalize(n),v=normalize(cameraPosition-at);float l=dot(-m,sun);
                float h=max(dot(m,-v)*-1.,0.);float a=pow(clamp(-dot(m,v)*3.6,0.,1.),2.4);
                vec3 c=mix(vec3(.05,.10,.28),vec3(.28,.60,1.6),smoothstep(-.3,.35,dot(m,sun)));
                c+=vec3(1.4,.5,.16)*smoothstep(.28,0.,abs(dot(m,sun)+.04))*.45;gl_FragColor=vec4(c*a+h*0.,a);${end}}`,
            side: THREE.BackSide,
            transparent: true,
            blending: THREE.AdditiveBlending,
            depthWrite: false,
        }),
    );
    globe.add(air);
    scene.add(globe);

    // ---- the mark on Bangladesh
    const mark = new THREE.Group();
    mark.position.copy(home).multiplyScalar(1.003);
    mark.quaternion.setFromUnitVectors(new THREE.Vector3(0, 0, 1), home);
    const ring = (r: number, w: number) =>
        new THREE.Mesh(
            new THREE.RingGeometry(r - w, r, 64),
            new THREE.MeshBasicMaterial({ color: '#ffd25e', transparent: true, depthWrite: false, toneMapped: false }),
        );
    const still1 = ring(0.034, 0.0022);
    const wave = ring(0.034, 0.0022);
    const shine = glow('#ffc65a', 0.09);
    shine.position.z = 0.004;
    mark.add(still1, wave, shine);
    const sign = Object.assign(document.createElement('canvas'), { width: 640, height: 160 });
    const c = sign.getContext('2d')!;
    const signMap = new THREE.CanvasTexture(sign);
    signMap.colorSpace = THREE.SRGBColorSpace;
    const write = (name: string) => {
        c.clearRect(0, 0, 640, 160);
        c.font = '800 96px "Anek Bangla", sans-serif';
        c.textBaseline = 'middle';
        c.shadowColor = 'rgba(0,0,0,.9)';
        c.shadowBlur = 22;
        c.fillStyle = '#fff3cf';
        c.fillText(name, 26, 88);
        signMap.needsUpdate = true;
    };
    write(options.input.name);
    const label = new THREE.Sprite(
        new THREE.SpriteMaterial({ map: signMap, depthTest: false, depthWrite: false, toneMapped: false }),
    );
    label.center.set(0, 0.5);
    label.scale.set(0.46, 0.115, 1);
    label.renderOrder = 5;
    label.position.set(0.046, 0.006, 0.01);
    mark.add(label);
    globe.add(mark);

    const stars = new THREE.BufferGeometry();
    const many = 900;
    const places = new Float32Array(many * 3);
    const shades = new Float32Array(many * 3);
    const p = new THREE.Vector3();
    for (let i = 0; i < many; i++) {
        p.randomDirection()
            .multiplyScalar(14)
            .toArray(places, i * 3);
        const b = Math.random() ** 3 * 0.9 + 0.12;
        const warm = Math.random();
        shades.set([b * (0.8 + 0.2 * warm), b * 0.9, b * (1.05 - 0.2 * warm)], i * 3);
    }
    stars.setAttribute('position', new THREE.BufferAttribute(places, 3));
    stars.setAttribute('color', new THREE.BufferAttribute(shades, 3));
    const sky = new THREE.Points(
        stars,
        new THREE.PointsMaterial({ size: 2.1, sizeAttenuation: false, vertexColors: true, toneMapped: false }),
    );
    scene.add(sky);

    let turn = 0;
    let push = 0;
    const at = new THREE.Vector3();
    const facing = new THREE.Vector3();
    const upright = new THREE.Euler();
    studio.start((dt) => {
        const { time } = studio;
        turn += push;
        push *= Math.exp(-(studio.dragging ? 30 : 2.2) * dt);
        // It always comes back to Bangladesh.
        if (!studio.dragging) turn *= Math.exp(-0.35 * dt);
        const slow = still ? 0 : Math.sin(time * 0.11) * 0.1;
        // Bangladesh faces the visitor when the globe has turned by its own longitude.
        upright.set(0.3, -(90.4 + 90) * rad + turn + slow, 0);
        globe.rotation.copy(upright);
        globe.updateMatrixWorld(true);
        // It begins in the afternoon, and the lights of the cities go on a few seconds later.
        const hour = still ? 1.2 : 0.5 + time * 0.085;
        const swing = Math.sin(hour) * 1.6 + 0.4;
        sun.value.set(Math.sin(-swing), 0.28, Math.cos(swing)).normalize();
        drift.value = still ? 0 : time * 0.00035;
        const beat = still ? 0.4 : (time * 0.55) % 1;
        wave.scale.setScalar(1 + beat * 1.5);
        (wave.material as THREE.MeshBasicMaterial).opacity = 0.8 * (1 - beat);
        facing.copy(home).applyQuaternion(globe.quaternion);
        const front = clamp((facing.dot(camera.position.clone().normalize()) - 0.25) * 4, 0, 1);
        label.material.opacity = front;
        sky.rotation.y = still ? 0 : time * 0.002;
        const wide = camera.aspect > 1.2;
        studio.fit(wide ? 0.5 : 0.52, wide ? 0.72 : 0.5);
        studio.look(at.set(0, 0, 0), wide ? 3.1 : 3.3, 0, wide ? -0.2 : 0, wide ? -0.02 : -0.24, studio.side * 0.35);
    });

    return {
        set: ({ name }) => write(name),
        turn(by) {
            studio.turn(by && { x: 0, y: by.y * 0.6 });
            if (by) push = by.x * 1.6;
        },
        destroy: studio.destroy,
    };
};
