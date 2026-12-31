import bpy,math,random
from mathutils import Vector as V, Matrix
bpy.ops.wm.read_factory_settings(use_empty=True)
S=bpy.context.scene;C=S.collection
def link(o):C.objects.link(o);return o
def mat(n,col=(.8,.8,.8),r=.5,metal=0):
    m=bpy.data.materials.new(n);m.use_nodes=True;b=m.node_tree.nodes['Principled BSDF'];b.inputs['Base Color'].default_value=(*col,1);b.inputs['Roughness'].default_value=r;b.inputs['Metallic'].default_value=metal;return m
def N(m,t,**k):
    n=m.node_tree.nodes.new(t)
    for a,v in k.items():
        if hasattr(n,a):setattr(n,a,v)
        else:n.inputs[a.replace('_',' ')].default_value=v
    return n
def L(m,a,b):m.node_tree.links.new(a,b)
def ramp(m,pts):
    r=N(m,'ShaderNodeValToRGB');e=r.color_ramp.elements
    while len(e)<len(pts):e.new(.5)
    for x,(p,c) in zip(e,pts):x.position=p;x.color=(*c,1)
    return r
def mesh(n,vs,fs,m,smooth=False):
    d=bpy.data.meshes.new(n);d.from_pydata(vs,[],fs);d.update();o=link(bpy.data.objects.new(n,d));d.materials.append(m)
    if smooth:
        for p in d.polygons:p.use_smooth=True
    return o
def box(n,size,m,loc=(0,0,0),bev=.0006,seg=2):
    x,y,z=[s/2 for s in size];vs=[(a*x,b*y,c*z) for a in(-1,1) for b in(-1,1) for c in(-1,1)]
    o=mesh(n,vs,[(0,1,3,2),(4,6,7,5),(0,4,5,1),(2,3,7,6),(0,2,6,4),(1,5,7,3)],m);o.location=loc
    if bev:
        b=o.modifiers.new('b','BEVEL');b.width=bev;b.segments=seg
    return o
def lathe(n,prof,m,seg=64):
    vs=[];fs=[]
    for i in range(seg):
        a=2*math.pi*i/seg
        vs+=[(r*math.cos(a),r*math.sin(a),z) for r,z in prof]
    k=len(prof)
    for i in range(seg):
        j=(i+1)%seg
        for p in range(k-1):fs.append((i*k+p,j*k+p,j*k+p+1,i*k+p+1))
    return mesh(n,vs,fs,m,True)
# ---- wood
def wood():
    m=mat('wood',r=.42);b=m.node_tree.nodes['Principled BSDF']
    tc=N(m,'ShaderNodeTexCoord');sep=N(m,'ShaderNodeSeparateXYZ');L(m,tc.outputs['Object'],sep.inputs[0])
    # boards run along x, 14 cm deep
    fl=N(m,'ShaderNodeMath',operation='FLOOR');dv=N(m,'ShaderNodeMath',operation='DIVIDE');dv.inputs[1].default_value=.145
    L(m,sep.outputs[1],dv.inputs[0]);L(m,dv.outputs[0],fl.inputs[0])
    wn=N(m,'ShaderNodeTexWhiteNoise',noise_dimensions='1D');L(m,fl.outputs[0],wn.inputs['W'])
    mp=N(m,'ShaderNodeMapping');L(m,tc.outputs['Object'],mp.inputs[0]);mp.inputs['Scale'].default_value=(1.5,15,15)
    sc=N(m,'ShaderNodeVectorMath',operation='SCALE');L(m,wn.outputs['Color'],sc.inputs[0]);sc.inputs['Scale'].default_value=30
    ad=N(m,'ShaderNodeVectorMath',operation='ADD');L(m,mp.outputs[0],ad.inputs[0]);L(m,sc.outputs[0],ad.inputs[1])
    n1=N(m,'ShaderNodeTexNoise',Scale=1.6,Detail=3,Distortion=.6);L(m,ad.outputs[0],n1.inputs['Vector'])
    # growth rings: contour lines of smooth noise
    mu=N(m,'ShaderNodeMath',operation='MULTIPLY');mu.inputs[1].default_value=17;L(m,n1.outputs['Fac'] if 'Fac' in n1.outputs else n1.outputs[0],mu.inputs[0])
    fr=N(m,'ShaderNodeMath',operation='PINGPONG');fr.inputs[1].default_value=1;L(m,mu.outputs[0],fr.inputs[0])
    mp2=N(m,'ShaderNodeMapping');mp2.inputs['Scale'].default_value=(11,620,620);L(m,tc.outputs['Object'],mp2.inputs[0])
    ad2=N(m,'ShaderNodeVectorMath',operation='ADD');L(m,mp2.outputs[0],ad2.inputs[0]);L(m,sc.outputs[0],ad2.inputs[1])
    n2=N(m,'ShaderNodeTexNoise',Scale=1,Detail=5,Roughness=.65);L(m,ad2.outputs[0],n2.inputs['Vector'])
    c1=ramp(m,[(0,(.20,.085,.032)),(.35,(.33,.155,.062)),(1,(.44,.225,.10))]);L(m,fr.outputs[0],c1.inputs[0])
    c2=ramp(m,[(.3,(.42,.36,.32)),(.52,(1,1,1)),(1,(1.12,1.08,1.04))]);L(m,n2.outputs[0],c2.inputs[0])
    mx=N(m,'ShaderNodeMix',data_type='RGBA',blend_type='MULTIPLY');mx.inputs[0].default_value=.85;L(m,c1.outputs[0],mx.inputs[6]);L(m,c2.outputs[0],mx.inputs[7])
    hs=N(m,'ShaderNodeHueSaturation');vr=N(m,'ShaderNodeMapRange');L(m,wn.outputs['Value'],vr.inputs[0]);vr.inputs[3].default_value=.78;vr.inputs[4].default_value=1.18
    L(m,vr.outputs[0],hs.inputs['Value']);L(m,mx.outputs[2],hs.inputs['Color']);L(m,hs.outputs[0],b.inputs['Base Color'])
    rr=ramp(m,[(.3,(.6,.6,.6)),(.7,(.34,.34,.34))]);L(m,n2.outputs[0],rr.inputs[0]);L(m,rr.outputs[0],b.inputs['Roughness'])
    bp=N(m,'ShaderNodeBump',Strength=.18,Distance=.0006);L(m,n2.outputs[0],bp.inputs['Height']);L(m,bp.outputs[0],b.inputs['Normal'])
    return m
W=wood()
for i in range(-4,4):   # separate boards, so the joints are real
    box(f'desk{i+4}',(1.9,.1444,.03),W,(0,(i+.5)*.145,-.015),.0012)
    o=bpy.data.objects[f'desk{i+4}'];o.data.transform(Matrix.Translation(o.location));o.location=(0,0,0)
# ---- wall
P=mat('wall',(.62,.60,.53),.9);b=P.node_tree.nodes['Principled BSDF']
tc=N(P,'ShaderNodeTexCoord');n=N(P,'ShaderNodeTexNoise',Scale=9,Detail=8,Roughness=.6);L(P,tc.outputs['Object'],n.inputs['Vector'])
r=ramp(P,[(.25,(.60,.57,.49)),(.75,(.72,.69,.61))]);L(P,n.outputs[0],r.inputs[0]);L(P,r.outputs[0],b.inputs['Base Color'])
n2=N(P,'ShaderNodeTexNoise',Scale=70,Detail=6);L(P,tc.outputs['Object'],n2.inputs['Vector']);bp=N(P,'ShaderNodeBump',Strength=.25,Distance=.002);L(P,n2.outputs[0],bp.inputs['Height']);L(P,bp.outputs[0],b.inputs['Normal'])
mesh('wall',[(-1.4,.51,-.4),(1.4,.51,-.4),(1.4,.51,1.7),(-1.4,.51,1.7)],[(0,1,2,3)],P)
# ---- paper
paper=mat('paper',(.86,.85,.80),.85)
seg=24;vs=[];fs=[]
for j in range(seg+1):
    for i in range(seg+1):
        u,v=i/seg,j/seg;x=(u-.5)*.21;y=(v-.5)*.297
        z=.0009+.006*max(0,u+v-1.72)**2*4+.003*max(0,(1-u)+(1-v)-1.75)**2*4
        vs.append((x,y,z))
for j in range(seg):
    for i in range(seg):a=j*(seg+1)+i;fs.append((a,a+1,a+seg+2,a+seg+1))
sheet=mesh('sheet',vs,fs,paper,True);uv=sheet.data.uv_layers.new(name='UVMap')
for l in sheet.data.loops:
    q=l.vertex_index;uv.data[l.index].uv=((q%(seg+1))/seg,(q//(seg+1))/seg)
sheet.location=(-.005,-.20,0);sheet.rotation_euler[2]=math.radians(-5)
# ---- books
def cloth(n,c,c2):
    m=mat(n,c,.72);b=m.node_tree.nodes['Principled BSDF'];tc=N(m,'ShaderNodeTexCoord')
    a=N(m,'ShaderNodeTexWave',Scale=900,bands_direction='X');bb=N(m,'ShaderNodeTexWave',Scale=900,bands_direction='Y')
    for w in(a,bb):L(m,tc.outputs['Object'],w.inputs['Vector'])
    no=N(m,'ShaderNodeTexNoise',Scale=26,Detail=8,Roughness=.7);L(m,tc.outputs['Object'],no.inputs['Vector'])
    r=ramp(m,[(.32,c2),(.6,c)]);L(m,no.outputs[0],r.inputs[0]);L(m,r.outputs[0],b.inputs['Base Color'])
    mu=N(m,'ShaderNodeMath',operation='MULTIPLY');L(m,a.outputs[1],mu.inputs[0]);L(m,bb.outputs[1],mu.inputs[1])
    bp=N(m,'ShaderNodeBump',Strength=.3,Distance=.0004);L(m,mu.outputs[0],bp.inputs['Height']);L(m,bp.outputs[0],b.inputs['Normal']);return m
pages=mat('pages',(.78,.72,.58),.9);b=pages.node_tree.nodes['Principled BSDF'];tc=N(pages,'ShaderNodeTexCoord');mp=N(pages,'ShaderNodeMapping');mp.inputs['Scale'].default_value=(3,3,2600);L(pages,tc.outputs['Object'],mp.inputs[0])
n=N(pages,'ShaderNodeTexNoise',Scale=1,Detail=3);L(pages,mp.outputs[0],n.inputs['Vector']);r=ramp(pages,[(.3,(.46,.38,.26)),(.6,(.84,.78,.64))]);L(pages,n.outputs[0],r.inputs[0]);L(pages,r.outputs[0],b.inputs['Base Color'])
books=[]
def book(i,w,d,h,c,c2,loc,rot):
    """spine faces -y; w along the spine, d deep, h thick"""
    m=cloth(f'cloth{i}',c,c2);t=.0028
    # cover: one bent sheet round the spine
    prof=[(d,0)]+[(0,0)]+[(-.0065*math.sin(math.pi*k/10),h*k/10) for k in range(1,10)]+[(0,h),(d,h)]
    inn=[(d,t)]+[(t*.7,t)]+[(-.0065*math.sin(math.pi*k/10)+t*.7,t+(h-2*t)*k/10) for k in range(1,10)]+[(t*.7,h-t),(d,h-t)]
    k=len(prof);vs=[];
    for x in(-w/2,w/2):
        vs+=[(x,a,z) for a,z in prof]+[(x,a,z) for a,z in inn]
    fs=[]
    for q in range(k-1):
        fs+=[(q,q+2*k,q+1+2*k,q+1),(k+q,k+q+1,3*k+q+1,3*k+q),(q,q+1,k+q+1,k+q),(2*k+q,3*k+q,3*k+q+1,2*k+q+1)]
    fs+=[(0,k,3*k,2*k),(k-1,3*k-1,4*k-1,2*k-1)]
    o=mesh(f'book{i}',vs,fs,m);o.data.validate();bm=o.modifiers.new('b','BEVEL');bm.width=.0007;bm.segments=2;bm.limit_method='ANGLE'
    p=box(f'pages{i}',(w-.007,d-.006,h-2*t),pages,(0,d/2-.002,h/2),0);p.parent=o
    o.location=loc;o.rotation_euler[2]=math.radians(rot);books.append(o)
z=0
for i,(w,d,h,c,c2,dx,ro) in enumerate([(.245,.18,.034,(.012,.105,.072),(.008,.07,.05),0,-3),(.235,.17,.028,(.42,.045,.028),(.30,.03,.02),.004,3),(.225,.165,.024,(.70,.40,.05),(.55,.29,.03),-.006,-7),(.21,.15,.03,(.03,.07,.20),(.02,.045,.13),.004,2)]):
    book(i,w,d,h,c,c2,(-.17+dx,.13,z),ro);z+=h+.0003
# ---- models
def glb(f,s,loc,rot,n):
    before=set(bpy.data.objects);bpy.ops.import_scene.gltf(filepath=f);new=[o for o in bpy.data.objects if o not in before]
    e=link(bpy.data.objects.new(n+'_at',None))
    for o in new:
        if o.parent is None:o.parent=e
    ms=[o for o in new if o.type=='MESH'];ms[0].name=n
    e.scale=(s,)*3;e.location=loc;e.rotation_euler[2]=math.radians(rot);return e
lamp=glb('/tmp/as/abo/B076VF4KRN.glb',.92,(.235,.31,0),-32,'lamp')
glb('/tmp/as/gl/galvano_u.glb',.0254*.92,(.155,.105,.0187),25,'galvano')
# ---- tea
glass=mat('glass',(1,1,1),.0);g=glass.node_tree.nodes['Principled BSDF'];g.inputs['Transmission Weight'].default_value=1;g.inputs['IOR'].default_value=1.45
out=[(0,0),(.021,0),(.0225,.002),(.0245,.02),(.0285,.075),(.0288,.0762),(.0278,.0762),(.0235,.021),(.0215,.007),(0,.006)]
tg=lathe('glass',out,glass);tea=mat('tea',(.60,.30,.125),.3);tea.node_tree.nodes['Principled BSDF'].inputs['Subsurface Weight'].default_value=.3
tl=lathe('tea',[(0,.0058),(.0214,.0068),(.0237,.021),(.0271,.0645),(.0266,.0632),(.0258,.0627),(0,.0627)],tea)
for o in(tg,tl):o.location=(-.155,-.055,0)
# ---- eraser
rub=box('eraser',(.042,.02,.012),mat('rubber',(.80,.79,.76),.7),(.135,-.145,.006),.002,3);rub.rotation_euler[2]=.6
slv=box('sleeve',(.027,.0206,.0126),mat('sleeve',(.02,.13,.30),.5),(0,0,0),.0012);slv.parent=rub;slv.location=(-.0065,0,.0002)
# ---- light
def world(day):
    w=bpy.data.worlds.new('w');S.world=w;w.use_nodes=True;bg=w.node_tree.nodes['Background'];bg.inputs[0].default_value=(.62,.76,1,1) if day else (.16,.24,.45,1);bg.inputs[1].default_value=.55 if day else .035
import sys
DAY='night' not in sys.argv
world(DAY)
# The window: sun through bars and leaves, all out of sight
sd=bpy.data.lights.new('sun','SUN');sun=link(bpy.data.objects.new('sun',sd));d=V((.62,.74,-.50)).normalized();sun.rotation_euler=d.to_track_quat('-Z','Y').to_euler()
sd.angle=math.radians(1.1);sd.energy=7.2 if DAY else .22;sd.color=(1,.80,.55) if DAY else (.45,.6,1)
black=mat('shade',(.1,.12,.08),1)
R=d.to_track_quat('-Z','Y').to_matrix();c0=V((.0,.2,.12))-d*1.5;U=R@V((1,0,0));Up=R@V((0,1,0))
def gob(poly):
    return [tuple(c0+U*x+Up*y) for x,y in poly]
vs=[];fs=[]
def add(p):
    k=len(vs);vs.extend(gob(p));fs.append(tuple(range(k,k+len(p))))
def rect(a,b,c,e):add([(a,b),(c,b),(c,e),(a,e)])
x0,x1,y0,y1=-.62,.50,-.52,.62;X0,Y1=-1.74,1.19  # the window goes on to the left and up, for wide screens
rect(-6,-6,X0,6);rect(x1,-6,6,6);rect(X0,-6,x1,y0);rect(X0,Y1,x1,6)
for k in range(-2,3):
    x=x0+(x1-x0)*k/3;rect(x-.012,y0,x+.012,Y1)
rect(X0,.12,x1,.145);rect(X0,.78,x1,.805)
random.seed(4)
def leaf(x,y,a,l,w):
    ca,sa=math.cos(a),math.sin(a);p=[]
    for t in(0,.15,.35,.6,.85,1):p.append((t*l,w*math.sin(math.pi*t**.8)))
    p+=[(t,-b) for t,b in p[-2:0:-1]];add([(x+u*ca-v*sa,y+u*sa+v*ca) for u,v in p])
for (bx,by,ba,n) in [(-.62,.60,-.55,9),(-.30,.66,-1.1,8),(.52,.5,-2.6,9),(.55,.12,2.9,7),(-1.74,.95,-.35,9),(-1.2,1.19,-1.2,6),(.1,1.19,-1.0,5)]:
    x,y=bx,by
    for k in range(n):
        x+=.045*math.cos(ba);y+=.045*math.sin(ba);ba+=random.uniform(-.12,.1)
        for s in(-1,1):leaf(x,y,ba+s*random.uniform(.5,1.0),random.uniform(.10,.17),random.uniform(.012,.02))
gb=mesh('gobo',vs,fs,black);
for a in('visible_diffuse','visible_glossy','visible_transmission','visible_camera'):setattr(gb,a,False)
# lamp bulb
bpy.context.view_layer.update()
bd=bpy.data.lights.new('bulb','POINT');bulb=link(bpy.data.objects.new('bulb',bd));bulb.location=lamp.matrix_world@V((0,-.182,.262));bd.shadow_soft_size=.022;bd.energy=0 if DAY else 5.5;bd.color=(1,.62,.30)
fd=bpy.data.lights.new('fill','AREA');fill=link(bpy.data.objects.new('fill',fd));fill.location=(-.9,-1.0,1.0);fill.rotation_euler=(V((0,0,0))-fill.location).to_track_quat('-Z','Y').to_euler();fd.size=1.2;fd.energy=5 if DAY else .35;fd.color=(.8,.9,1) if DAY else (.5,.65,1)
def emit(n,c,e):
    m=bpy.data.materials.new(n);m.use_nodes=True;t=m.node_tree;t.nodes.clear();a=t.nodes.new('ShaderNodeEmission');a.inputs[0].default_value=(*c,1);a.inputs[1].default_value=e;o=t.nodes.new('ShaderNodeOutputMaterial');t.links.new(a.outputs[0],o.inputs[0]);return m
if not DAY:
    bb=lathe('globe',[(0,-.028),(.014,-.024),(.022,-.012),(.022,.0),(.014,.014),(.008,.03)],emit('hot',(1,.55,.22),14));bb.location=bulb.location;bb.visible_shadow=False
wn=mesh('window',[(-.95,-1.5,.35),(-.95,-.35,.35),(-.95,-.35,1.55),(-.95,-1.5,1.55)],[(0,1,2,3)],emit('sky',(.8,.9,1) if DAY else (.3,.42,.8),5 if DAY else .12))
wn.visible_diffuse=False;wn.visible_camera=False;wn.visible_shadow=False
cam=link(bpy.data.objects.new('cam',bpy.data.cameras.new('cam')));S.camera=cam;cam.location=(0,-.86,.50);tgt=V((0,.0,.115));cam.rotation_euler=(tgt-cam.location).to_track_quat('-Z','Y').to_euler();cam.data.sensor_fit='VERTICAL';cam.data.angle=math.radians(44);cam.data.clip_start=.01
S.render.engine='CYCLES';S.cycles.use_denoising=True;S.view_settings.view_transform='AgX';S.view_settings.look='AgX - Medium High Contrast' ;S.cycles.max_bounces=8
