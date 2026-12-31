import * as THREE from 'three';
import { MeshoptDecoder } from 'three/examples/jsm/libs/meshopt_decoder.module.js';
import { GLTFLoader } from 'three/examples/jsm/loaders/GLTFLoader.js';

export interface SceneOptions<T> {
    canvas: HTMLCanvasElement;
    /** The box the scene fills. */
    host: HTMLElement;
    dark: boolean;
    /** Phones: fewer pixels and frames. */
    light: boolean;
    /** The visitor asked for less movement: nothing moves by itself, but a scene still answers to touch. */
    still: boolean;
    input: T;
    onReady: () => void;
    onLost: () => void;
}

export interface LiveScene<T> {
    set: (input: T) => void;
    setDark?: (dark: boolean) => Promise<void>;
    /** A drag, in parts of the scene's size; null when the finger lets go. */
    turn: (by: { x: number; y: number } | null) => void;
    tap?: () => void;
    destroy: () => void;
}

export type MakeScene<T> = (options: SceneOptions<T>) => Promise<LiveScene<T>>;

interface StudioSettings {
    /** How far a drag, the mouse or a tilt of the phone can go round, in radians. */
    side: number;
    low: number;
    high: number;
    shadows?: boolean;
}

export const clamp = THREE.MathUtils.clamp;
export const mix = THREE.MathUtils.lerp;
export const ease = (t: number) => t * t * (3 - 2 * t);
/** 0 before `from`, 1 after `to`, smooth between. */
export const part = (t: number, from: number, to: number) => ease(clamp((t - from) / (to - from), 0, 1));

/** Pixels for each point of the screen that this device keeps up with; found once, for all scenes. */
let sharpness = Infinity;

/**
 * What every 3D scene of the front page shares: drawing only while on screen, the visitor's way to look round, and
 * fewer pixels for a device that can't keep up. The light in the scenes was calculated in Blender (scripts/scenes), so
 * most surfaces only show their picture.
 */
export function makeStudio(options: Omit<SceneOptions<unknown>, 'input'>, settings: StudioSettings) {
    const { canvas, host, light, still } = options;
    const renderer = new THREE.WebGLRenderer({ canvas, antialias: true, powerPreference: 'high-performance' });
    renderer.toneMapping = THREE.ACESFilmicToneMapping;
    if (settings.shadows) {
        renderer.shadowMap.enabled = true;
        renderer.shadowMap.type = THREE.PCFSoftShadowMap;
    }
    const scene = new THREE.Scene();
    const camera = new THREE.PerspectiveCamera(40, 1, 0.05, 30);
    const loader = new THREE.TextureLoader();
    const models = new GLTFLoader();
    models.setMeshoptDecoder(MeshoptDecoder);
    const owned = new Set<{ dispose: () => void }>();
    let gone = false;

    /** A picture from public/images/home. Those for a model's own coordinates start at the top, a plane's at the bottom. */
    const picture = async (path: string, { flip = false, mirrored = false, data = false } = {}) => {
        const map = await loader.loadAsync(`/images/home/${path}.webp`);
        if (!data) map.colorSpace = THREE.SRGBColorSpace;
        map.anisotropy = 8;
        map.flipY = flip;
        if (mirrored) map.wrapS = map.wrapT = THREE.MirroredRepeatWrapping;
        owned.add(map);

        return map;
    };
    const model = async (path: string) => (await models.loadAsync(`/images/home/${path}.glb`)).scene;
    /** The room's own light, for reflections. */
    const surround = (map: THREE.Texture) => {
        map.mapping = THREE.EquirectangularReflectionMapping;
        const maker = new THREE.PMREMGenerator(renderer);
        const target = maker.fromEquirectangular(map);
        maker.dispose();
        owned.add(target);

        return target.texture;
    };
    /** A surface that shows its calculated light; `strength` is what the picture was divided by. */
    const lit = (map: THREE.Texture | null, strength: number, roughness = 1, shine = 0) =>
        new THREE.MeshStandardMaterial({
            color: 0,
            emissive: '#fff',
            emissiveMap: map,
            emissiveIntensity: strength,
            roughness,
            envMapIntensity: shine,
        });

    const studio = {
        renderer,
        scene,
        camera,
        still,
        picture,
        model,
        surround,
        lit,
        /** Freed with the scene. */
        keep<K extends { dispose: () => void }>(thing: K) {
            owned.add(thing);

            return thing;
        },
        width: 1,
        height: 1,
        time: 0,
        /** Where the visitor looks from: round the scene, and up or down. */
        side: 0,
        rise: 0,
        dragging: false,
        gone: () => gone,
        /** Sets the opening angle so that a box of this size, 1 away, fits any screen. */
        fit: (w: number, h: number) => {
            camera.fov = 2 * THREE.MathUtils.radToDeg(Math.atan(Math.max(h / 2, w / 2 / camera.aspect)));
            camera.updateProjectionMatrix();
        },
        /** Puts the camera `away` from a place, round by side and up by rise, with the picture moved by parts of its size. */
        look: (at: THREE.Vector3, away: number, up: number, right = 0, lower = 0, turn?: number): void => {
            const round = turn ?? studio.side;
            const high = up + studio.rise;
            camera.position
                .set(Math.sin(round) * Math.cos(high), Math.sin(high), Math.cos(round) * Math.cos(high))
                .multiplyScalar(away)
                .add(at);
            camera.lookAt(at);
            const { width: w, height: h } = studio;
            camera.setViewOffset(w, h, w * right, h * lower, w, h);
        },
        start,
        turn: (by: { x: number; y: number } | null): void => {
            studio.dragging = !!by;
            if (!by) return;
            pull.x = clamp(pull.x - by.x * 1.7, -settings.side, settings.side);
            pull.y = clamp(pull.y + by.y, settings.low, settings.high);
        },
        destroy: (): void => {
            gone = true;
            cancelAnimationFrame(frame);
            sizes.disconnect();
            seen.disconnect();
            document.removeEventListener('visibilitychange', wake);
            removeEventListener('pointermove', hover);
            removeEventListener('deviceorientation', tilt);
            canvas.removeEventListener('webglcontextlost', lost);
            scene.traverse((o) => {
                if (!(o instanceof THREE.Mesh || o instanceof THREE.Points || o instanceof THREE.Sprite)) return;
                (o.geometry as THREE.BufferGeometry).dispose();
                for (const m of [o.material].flat() as THREE.Material[]) {
                    for (const value of Object.values(m)) if (value instanceof THREE.Texture) value.dispose();
                    m.dispose();
                }
            });
            owned.forEach((thing) => thing.dispose());
            renderer.dispose();
            renderer.forceContextLoss();
            canvas.remove();
        },
    };

    const pull = { x: 0, y: 0 };
    const from = { x: 0, y: 0 };
    let step: (dt: number) => void = () => undefined;
    let ratio = Math.min(devicePixelRatio, light ? 1.75 : 2, sharpness);
    const fit = () => {
        studio.width = host.clientWidth;
        studio.height = host.clientHeight;
        if (!studio.width || !studio.height) return;
        renderer.setPixelRatio(ratio);
        renderer.setSize(studio.width, studio.height, false);
        camera.aspect = studio.width / studio.height;
        camera.updateProjectionMatrix();
    };
    const sizes = new ResizeObserver(fit);
    sizes.observe(host);
    fit();

    let frame = 0;
    let last = 0;
    let visible = true;
    let running = false;
    let shown = false;
    let slow = 0;
    let frames = 0;
    const gap = light ? 1000 / 34 : 0;
    const draw = (now: number) => {
        frame = 0;
        if (gone || !visible || document.hidden) return;
        frame = requestAnimationFrame(draw);
        if (now - last < gap) return;
        const took = now - last;
        last = now;
        const dt = Math.min(0.05, took / 1000);
        studio.time += dt;
        const sway = still ? 0 : Math.sin(studio.time * 0.32) * 0.1;
        if (!studio.dragging) {
            pull.x *= Math.exp(-0.9 * dt);
            pull.y *= Math.exp(-0.9 * dt);
        }
        const pace = 1 - Math.exp(-(studio.dragging ? 14 : 2.4) * dt);
        studio.side = mix(studio.side, clamp(pull.x + from.x * 0.28 + sway, -settings.side, settings.side), pace);
        studio.rise = mix(studio.rise, clamp(pull.y + from.y * 0.12, settings.low, settings.high), pace);
        step(dt);
        renderer.render(scene, camera);
        if (!shown) {
            shown = true;
            options.onReady();
        }
        // A phone that can't keep up gets fewer pixels, never a picture instead.
        frames++;
        if (took > 48 && took < 400) slow++;
        if (frames === 60) {
            if (slow > 30 && ratio > 0.8) {
                sharpness = ratio = Math.max(0.8, ratio * 0.78);
                fit();
            }
            frames = 0;
            slow = 0;
        }
    };
    function wake() {
        if (frame || gone || !running) return;
        last = performance.now();
        frame = requestAnimationFrame(draw);
    }
    /** Begins to draw; `move` runs before every frame, with the seconds since the last. */
    function start(move: (dt: number) => void): void {
        step = move;
        running = true;
        wake();
    }
    const seen = new IntersectionObserver(([entry]) => {
        visible = entry.isIntersecting;
        if (visible) wake();
    });
    seen.observe(host);
    document.addEventListener('visibilitychange', wake);
    const hover = (e: PointerEvent) => {
        if (e.pointerType !== 'mouse') return;
        from.x = (e.clientX / innerWidth - 0.5) * 2;
        from.y = (e.clientY / innerHeight - 0.5) * 2;
    };
    addEventListener('pointermove', hover, { passive: true });
    // Tilting the phone looks round the scene. The first reading is how the visitor holds it.
    let held: { x: number; y: number } | null = null;
    const tilt = (e: DeviceOrientationEvent) => {
        if (e.gamma === null || e.beta === null) return;
        held ??= { x: e.gamma, y: e.beta };
        from.x = clamp((e.gamma - held.x) / 18, -1.6, 1.6);
        from.y = clamp((held.y - e.beta) / 22, -1.2, 1.2);
    };
    if (light) addEventListener('deviceorientation', tilt);
    function lost(e: Event) {
        e.preventDefault();
        options.onLost();
    }
    canvas.addEventListener('webglcontextlost', lost);

    return studio;
}

export type Studio = ReturnType<typeof makeStudio>;

export const flat = (w: number, h: number, material: THREE.Material) =>
    new THREE.Mesh(new THREE.PlaneGeometry(w, h), material);

/** A flat thing that lies down, facing up. */
export const laid = (w: number, h: number, material: THREE.Material, x = 0, y = 0, z = 0) => {
    const mesh = flat(w, h, material);
    mesh.rotation.x = -Math.PI / 2;
    mesh.position.set(x, y, z);

    return mesh;
};

/** Doubles a plane's picture over its edges, mirrored, for very wide screens. */
export const beyond = (mesh: THREE.Mesh) => {
    const uv = mesh.geometry.attributes.uv;
    for (let i = 0; i < uv.count; i++) uv.setXY(i, uv.getX(i) * 2 - 0.5, uv.getY(i) * 2 - 1);

    return mesh;
};

/** Shows only the shadows that fall on it, for the few things that move. */
export const shadeOnly = (opacity: number) =>
    new THREE.ShadowMaterial({ opacity, depthWrite: false, polygonOffset: true, polygonOffsetFactor: -4 });

/** Light with a real shadow, over a square of this size. */
export function shadowLight(color: string, intensity: number, size: number) {
    const lamp = new THREE.DirectionalLight(color, intensity);
    lamp.castShadow = true;
    lamp.shadow.mapSize.set(512, 512);
    lamp.shadow.radius = 3;
    const h = size / 2;
    Object.assign(lamp.shadow.camera, { left: -h, right: h, top: h, bottom: -h, near: size * 0.1, far: size * 5 });

    return lamp;
}

/** Steam that rises and bends, on a plane that turns to the camera. */
export function vapour(w: number, h: number, power: number) {
    const material = new THREE.ShaderMaterial({
        vertexShader:
            'varying vec2 u;void main(){u=uv;gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.);}',
        fragmentShader: `varying vec2 u;uniform float time,power;
            float h(vec2 p){return fract(sin(dot(p,vec2(41.3,289.1)))*43758.5);}
            float n(vec2 p){vec2 i=floor(p),f=fract(p);f=f*f*(3.-2.*f);
                return mix(mix(h(i),h(i+vec2(1,0)),f.x),mix(h(i+vec2(0,1)),h(i+vec2(1,1)),f.x),f.y);}
            void main(){float bend=(n(vec2(u.y*2.2-time*.35,3.))-.5)*.75*u.y;float x=(u.x-.5-bend)*2.;
                float a=n(vec2(x*3.2,u.y*3.-time*.55))*.6+n(vec2(x*7.,u.y*6.-time*.9))*.4;
                float wide=mix(.4,.95,u.y);a*=smoothstep(wide,0.,abs(x))*smoothstep(0.,.12,u.y)*smoothstep(1.,.3,u.y);
                gl_FragColor=vec4(vec3(1.,.97,.93),smoothstep(.05,.75,a)*power);}`,
        uniforms: { time: { value: 3 }, power: { value: power } },
        transparent: true,
        depthWrite: false,
    });
    const mesh = new THREE.Mesh(new THREE.PlaneGeometry(w, h), material);

    return {
        mesh,
        power: material.uniforms.power as { value: number },
        rise(time: number, camera: THREE.Camera) {
            material.uniforms.time.value = time + 3;
            mesh.rotation.y = Math.atan2(camera.position.x - mesh.position.x, camera.position.z - mesh.position.z);
        },
    };
}

/** A soft round light. */
export function glow(color: string, size: number) {
    const canvas = Object.assign(document.createElement('canvas'), { width: 128, height: 128 });
    const c = canvas.getContext('2d')!;
    const fade = c.createRadialGradient(64, 64, 0, 64, 64, 64);
    fade.addColorStop(0, 'rgba(255,255,255,.55)');
    fade.addColorStop(0.25, 'rgba(255,255,255,.2)');
    fade.addColorStop(1, 'rgba(255,255,255,0)');
    c.fillStyle = fade;
    c.fillRect(0, 0, 128, 128);
    const sprite = new THREE.Sprite(
        new THREE.SpriteMaterial({
            map: new THREE.CanvasTexture(canvas),
            color,
            blending: THREE.AdditiveBlending,
            depthWrite: false,
        }),
    );
    sprite.scale.setScalar(size);

    return sprite;
}
