import * as THREE from 'three';
import { clamp, laid, makeStudio, type MakeScene, mix, shadeOnly, shadowLight } from './studio';

/** A question as the book prints it: with a label that says where it comes from. */
export interface Printed {
    subject: string;
    stem: string;
    options: string[];
    label: string;
}
export interface BookInput {
    title: string;
    questions: Printed[];
}

const letters = ['ক', 'খ', 'গ', 'ঘ'];
const face = '"Anek Bangla", serif';
const half = 0.158;
const tall = 0.222;

/** Two pages, printed. Returns the places of the labels, as parts of the spread. */
function print(canvas: HTMLCanvasElement, { title, questions }: BookInput) {
    const c = canvas.getContext('2d')!;
    const { width: w, height: h } = canvas;
    const u = w / 2048;
    c.setTransform(1, 0, 0, 1, 0, 0);
    c.fillStyle = '#fffdf6';
    c.fillRect(0, 0, w, h);
    c.scale(u, u);
    c.textBaseline = 'alphabetic';
    const labels: { x: number; y: number }[] = [];
    const lines = (text: string, width: number) => {
        const out: string[] = [];
        let line = '';
        for (const word of text.split(/\s+/)) {
            const longer = line ? `${line} ${word}` : word;
            if (line && c.measureText(longer).width > width) {
                out.push(line);
                line = word;
            } else line = longer;
        }

        return [...out, line];
    };
    let n = 0;
    for (const page of [0, 1]) {
        const left = page ? 1024 + 110 : 90;
        const width = 824;
        c.fillStyle = '#7a1f2b';
        c.font = `700 34px ${face}`;
        c.textAlign = page ? 'right' : 'left';
        c.fillText(page ? title : 'প্রস্তুতি', page ? left + width : left, 104);
        c.fillRect(left, 124, width, 3);
        c.textAlign = 'left';
        let y = 200;
        for (; n < questions.length; n++) {
            const q = questions[n];
            c.font = `700 41px ${face}`;
            const stem = lines(`${(n + 1).toLocaleString('bn-BD')}. ${q.stem}`, width);
            const tallness = stem.length * 54 + 150 + 84;
            if (y + tallness > 1400) break;
            c.fillStyle = '#1b1a1f';
            for (const line of stem) {
                c.fillText(line, left, y);
                y += 54;
            }
            c.font = `500 36px ${face}`;
            c.fillStyle = '#2e2d33';
            q.options.slice(0, 4).forEach((option, i) => {
                const x = left + 24 + (i % 2) * 410;
                const row = y + 6 + Math.floor(i / 2) * 54;
                let text = `${letters[i]}) ${option}`;
                while (c.measureText(text).width > 392 && text.length > 6) text = `${text.slice(0, -2)}…`;
                c.fillText(text, x, row);
            });
            y += 112;
            c.font = `700 30px ${face}`;
            const wide = c.measureText(q.label).width + 44;
            c.fillStyle = '#0c6b49';
            c.beginPath();
            c.roundRect(left + 24, y - 14, wide, 50, 25);
            c.fill();
            c.fillStyle = '#fff';
            c.fillText(q.label, left + 46, y + 21);
            labels.push({ x: (left + 24 + wide / 2) / 2048, y: ((y + 10) * u) / h });
            y += 112;
        }
        c.fillStyle = '#6b675c';
        c.font = `600 30px ${face}`;
        c.textAlign = 'center';
        c.fillText((page + 24).toLocaleString('bn-BD'), left + width / 2, 1395);
    }

    return labels;
}

/** An open book in the last sun of the day. The glass goes from label to label, and with the visitor's finger. */
export const makeScene: MakeScene<BookInput> = async (options) => {
    const studio = makeStudio(options, { side: 0.3, low: -0.12, high: 0.22, shadows: true });
    const { scene, still, camera } = studio;
    const [things, light, table, parts, env] = await Promise.all([
        studio.model('book/book'),
        studio.picture('book/page'),
        studio.picture('book/table', { flip: true }),
        studio.picture('book/parts'),
        studio.picture('book/env', { flip: true }),
    ]);
    scene.environment = studio.surround(env);
    const canvas = Object.assign(document.createElement('canvas'), { width: 2048, height: 1439 });
    const text = new THREE.CanvasTexture(canvas);
    text.colorSpace = THREE.SRGBColorSpace;
    text.flipY = false;
    text.anisotropy = 8;
    let labels = print(canvas, options.input);
    const strength = 1.6;
    const page = things.getObjectByName('page') as THREE.Mesh;
    page.material = new THREE.MeshBasicMaterial({ map: text, lightMap: light, lightMapIntensity: strength * Math.PI });
    (things.getObjectByName('parts') as THREE.Mesh).material = studio.lit(parts, 1.1, 0.4, 0.3);
    const cloth = laid(2.2, 1.9, studio.lit(table, 0.17, 0.5, 0.3), 0, 0, -0.05);
    scene.add(things, cloth);

    const tool = things.getObjectByName('magnifier')!;
    tool.traverse((o) => {
        if (!(o instanceof THREE.Mesh)) return;
        o.castShadow = true;
        const handle = o.name === 'han';
        o.material = new THREE.MeshStandardMaterial({
            color: handle ? '#5b2413' : '#e2b45c',
            metalness: handle ? 0 : 1,
            roughness: handle ? 0.28 : 0.2,
            envMapIntensity: handle ? 2 : 3.2,
        });
    });
    const lens = new THREE.Mesh(
        new THREE.CircleGeometry(0.0425, 72),
        new THREE.ShaderMaterial({
            uniforms: {
                page: { value: text },
                light: { value: light },
                table: { value: table },
                room: { value: env },
                middle: { value: new THREE.Vector3() },
                up: { value: new THREE.Vector3() },
            },
            vertexShader: `varying vec3 at;varying vec2 u;void main(){u=uv*2.-1.;vec4 p=modelMatrix*vec4(position,1.);at=p.xyz;gl_Position=projectionMatrix*viewMatrix*p;}`,
            fragmentShader: `varying vec3 at;varying vec2 u;uniform sampler2D page,light,table,room;uniform vec3 middle,up;
                const float deep=.0125;
                vec2 meet(vec3 p){vec3 v=normalize(p-cameraPosition);return (p+v*((deep-p.y)/v.y)).xz;}
                vec3 see(vec2 q){vec2 w=vec2(q.x/${(half * 2).toFixed(3)}+.5,q.y/${tall.toFixed(3)}+.5);
                    vec3 cloth=texture2D(table,vec2((q.x+1.1)/2.2,(-q.y+.9)/1.9)).rgb*.17;
                    float on=step(0.,w.x)*step(w.x,1.)*step(0.,w.y)*step(w.y,1.);
                    return mix(cloth,texture2D(page,w).rgb*texture2D(light,w).rgb*${strength.toFixed(2)},on);}
                void main(){float r=length(u);vec2 c=meet(middle),q=meet(at);
                    // Strongest in the middle; near the rim the picture bends and its colors part.
                    float zoom=mix(.50,.74,pow(r,4.));vec2 d=q-c;float split=.012*r*r*r;
                    vec3 col=vec3(see(c+d*(zoom-split)).r,see(c+d*zoom).g,see(c+d*(zoom+split)).b);
                    col*=mix(1.07,.62,smoothstep(.86,1.,r));
                    vec3 v=normalize(at-cameraPosition),n=normalize(up+vec3(u.x,0.,-u.y)*.34);
                    vec3 m=reflect(v,n);float f=.03+.97*pow(1.-max(dot(-v,n),0.),5.);
                    col+=texture2D(room,vec2(atan(m.z,m.x)*.15915494+.5,asin(clamp(m.y,-1.,1.))*.31830989+.5)).rgb*6.*f*.7;
                    gl_FragColor=vec4(col,1.);
                    #include <tonemapping_fragment>
                    #include <colorspace_fragment>
                }`,
        }),
    );
    lens.rotation.x = -Math.PI / 2;
    tool.add(lens);

    const sun = shadowLight('#ffc27d', 4.6, 0.5);
    const shade = shadeOnly(0.55);
    const onPage = new THREE.Mesh(page.geometry, shade);
    page.updateMatrixWorld();
    onPage.applyMatrix4(page.matrixWorld);
    const onTable = laid(0.9, 0.7, shade, 0, 0.0008, 0);
    onPage.receiveShadow = onTable.receiveShadow = true;
    scene.add(sun, sun.target, onPage, onTable);

    const spot = new THREE.Vector3(0.08, 0.055, 0.02);
    const goal = new THREE.Vector3();
    const own = { x: 0, y: 0, until: -9 };
    const at = new THREE.Vector3();
    const lift = { low: 0.05, high: 0.068 };
    const { uniforms } = lens.material;
    studio.start((dt) => {
        const { time } = studio;
        const wide = camera.aspect > 1.2;
        if (time > own.until) {
            const label = labels[still ? 0 : Math.floor(time / 3.4) % Math.max(1, labels.length)] ?? { x: 0.7, y: 0.4 };
            // The lens hangs over the page, so it stands a little nearer to the eye than what it shows.
            goal.set((label.x - 0.5) * half * 2, 0, (label.y - 0.5) * tall + 0.043);
        } else goal.set(own.x, 0, own.y);
        const pace = 1 - Math.exp(-(time > own.until ? 2.1 : 13) * dt);
        const far = Math.hypot(goal.x - spot.x, goal.z - spot.z);
        spot.x = mix(spot.x, goal.x, pace);
        spot.z = mix(spot.z, goal.z, pace);
        spot.y = mix(spot.y, lift.low + clamp(far * 0.3, 0, lift.high - lift.low), 1 - Math.exp(-4 * dt));
        tool.position.copy(spot);
        const breath = still ? 0 : 1;
        tool.position.y += Math.sin(time * 1.4) * 0.0012 * breath;
        tool.rotation.set(
            0.12 + Math.sin(time * 0.9) * 0.02 * breath,
            -0.62 + (spot.x - goal.x) * 0.6,
            -0.05 + (goal.x - spot.x) * 0.9,
        );
        tool.updateMatrixWorld(true);
        lens.getWorldPosition(uniforms.middle.value as THREE.Vector3);
        (uniforms.up.value as THREE.Vector3).set(0, 0, 1).transformDirection(lens.matrixWorld);
        sun.target.position.set(spot.x, 0, spot.z);
        sun.position
            .set(spot.x - 0.8, 0.42, spot.z - 0.42)
            .sub(sun.target.position)
            .setLength(0.7)
            .add(sun.target.position);
        studio.fit(wide ? 0.5 : 0.41, wide ? 0.54 : 0.5);
        // On a phone the page is wider than the screen: the view goes along with the glass.
        const along = wide ? 0 : clamp(spot.x * 0.85, -0.075, 0.075);
        studio.look(at.set(along, 0, 0.012), 0.68, 0.8, wide ? -0.2 : 0, wide ? 0.02 : -0.12, studio.side * 0.6);
    });

    return {
        set(input) {
            labels = print(canvas, input);
            text.needsUpdate = true;
        },
        turn(by) {
            if (!by) return void (own.until = studio.time + 2.5);
            if (studio.time > own.until) [own.x, own.y] = [spot.x, spot.z];
            own.until = Infinity;
            own.x = clamp(own.x + by.x * 0.42, -half, half);
            own.y = clamp(own.y + by.y * 0.5, -tall / 2, tall / 2 + 0.03);
        },
        destroy: studio.destroy,
    };
};
