exec(open('/tmp/bl/kit.py').read())
# An open book on dark green leather in the last sun of the day, a fountain pen beside it, a brass magnifying glass.
le=mat('leather',(.02,.085,.06),.5);b=le.node_tree.nodes['Principled BSDF'];tc=N(le,'ShaderNodeTexCoord');n=N(le,'ShaderNodeTexVoronoi',Scale=420);L(le,tc.outputs['Object'],n.inputs['Vector']);n2=N(le,'ShaderNodeTexNoise',Scale=9,Detail=8);L(le,tc.outputs['Object'],n2.inputs['Vector']);r=ramp(le,[(.3,(.012,.055,.04)),(.7,(.03,.11,.08))]);L(le,n2.outputs[0],r.inputs[0]);L(le,r.outputs[0],b.inputs['Base Color']);bp=N(le,'ShaderNodeBump',Strength=.35,Distance=.0005);L(le,n.outputs[0],bp.inputs['Height']);L(le,bp.outputs[0],b.inputs['Normal'])
table=mesh('table',[(-1.1,-.9,0),(1.1,-.9,0),(1.1,1.,0),(-1.1,1.,0)],[(0,1,2,3)],le)
pm=mat('page',(.84,.80,.69),.85);w,h=.158,.222;seg=40;vs=[];fs=[]
def lift(a):return .0045+.0155*min(1,a/.022)**.6*math.exp(-max(0,a-.022)/.075)+.004
for j in range(9):
    for i in range(2*seg+1):
        x=(i/seg-1)*w;vs.append((x,(j/8-.5)*h,lift(abs(x))))
for j in range(8):
    for i in range(2*seg):a=j*(2*seg+1)+i;fs.append((a,a+1,a+2*seg+2,a+2*seg+1))
page=mesh('page',vs,fs,pm,True);u=page.data.uv_layers.new(name='u')
for l in page.data.loops:
    q=page.data.vertices[l.vertex_index].co;u.data[l.index].uv=((q.x/w+1)/2,q.y/h+.5)
edge=mat('edge',(.74,.66,.50),.9);b=edge.node_tree.nodes['Principled BSDF'];tc=N(edge,'ShaderNodeTexCoord');mp=N(edge,'ShaderNodeMapping');mp.inputs['Scale'].default_value=(4,4,3000);L(edge,tc.outputs['Object'],mp.inputs[0]);n=N(edge,'ShaderNodeTexNoise',Scale=1,Detail=3);L(edge,mp.outputs[0],n.inputs['Vector']);r=ramp(edge,[(.35,(.42,.34,.22)),(.6,(.80,.72,.56))]);L(edge,n.outputs[0],r.inputs[0]);L(edge,r.outputs[0],b.inputs['Base Color'])
parts=[]
for y in(-h/2,h/2):
    vs=[];fs=[]
    for i in range(2*seg+1):x=(i/seg-1)*w;vs+=[(x,y,.0035),(x,y,lift(abs(x))-.0001)]
    for i in range(2*seg):fs.append((2*i,2*i+2,2*i+3,2*i+1))
    parts.append(mesh('e',vs,fs,edge))
for x in(-w,w):z=lift(w);parts.append(mesh('e',[(x,-h/2,.0035),(x,h/2,.0035),(x,h/2,z),(x,-h/2,z)],[(0,1,2,3)],edge))
co=mat('cover',(.30,.028,.03),.6);parts.append(box('cover',(2*w+.012,h+.012,.0035),co,(0,0,.00175),.001))
rb=mat('ribbon',(.75,.42,.05),.45);vs=[];fs=[]
for i in range(15):
    t=i/14;x=.004+.012*t;y=-.09-.075*t;z=max(.0012,lift(.004)+.0006 if y>-h/2-.002 else .012-.16*(-h/2-y));vs+=[(x-.0025,y,z),(x+.0025,y+.0006,z)]
for i in range(14):fs.append((2*i,2*i+1,2*i+3,2*i+2))
parts.append(mesh('ribbon',vs,fs,rb,True))
pb=mat('pen',(.012,.014,.022),.12);gold=mat('gold',(.85,.60,.22),.2,1)
pen=[lathe('pn',[(0,0),(.0035,.0005),(.0050,.004),(.0060,.03),(.0062,.066)],pb,32),lathe('pn',[(.0068,.066),(.0070,.067),(.0070,.070),(.0066,.071)],gold,32),lathe('pn',[(.0066,.071),(.0066,.125),(.0055,.133),(0,.135)],pb,32),box('clip',(.0022,.0016,.040),gold,(0,-.0074,.094),.0005)]
for o in pen:apply(o)
M=Matrix.Translation((.222,-.075,.0071))@Matrix.Rotation(math.radians(-14),4,'Z')@Matrix.Rotation(math.radians(-90),4,'X')
for o in pen:o.matrix_world=M@o.matrix_world
parts+=pen
# magnifying glass, lying in the plane z=0 with the lens at the origin
br=mat('brass',(.80,.56,.22),.22,1);hw=mat('handle',(.16,.05,.022),.3)
R=.043
vs=[];fs=[];A=72;K=14
for i in range(A):
    a=2*math.pi*i/A
    for k in range(K):
        t=2*math.pi*k/K;rr=R+.0030*math.cos(t);zz=.0050*math.sin(t);vs.append((rr*math.cos(a),rr*math.sin(a),zz))
for i in range(A):
    for k in range(K):fs.append((i*K+k,((i+1)%A)*K+k,((i+1)%A)*K+(k+1)%K,i*K+(k+1)%K))
ring=mesh('ring',vs,fs,br,True)
neck=lathe('neck',[(.0032,R),(.0032,R+.010),(.0052,R+.012),(.0056,R+.018),(.0050,R+.026),(.0062,R+.028),(.0062,R+.031)],br,32)
han=lathe('han',[(.0058,R+.031),(.0062,R+.034),(.0088,R+.060),(.0086,R+.090),(.0070,R+.116),(.0050,R+.122),(0,R+.1235)],hw,32)
for o in(neck,han):o.rotation_euler=(math.radians(90),0,0)
glass=[ring,neck,han]
at=link(bpy.data.objects.new('magnifier',None))
for o in glass:o.parent=at
at.location=(.055,.0,.062);at.rotation_euler=(math.radians(8),math.radians(-6),math.radians(38))
sky((.55,.65,.95),.10)
sd=bpy.data.lights.new('sun','SUN');sun=link(bpy.data.objects.new('sun',sd));d=V((.80,-.42,-.42)).normalized();sun.rotation_euler=d.to_track_quat('-Z','Y').to_euler();sd.angle=math.radians(1.4);sd.energy=5.2;sd.color=(1,.70,.40)
q=d.to_track_quat('-Z','Y').to_matrix();c0=V((.02,.02,0))-d*1.1;blk=mat('blk',(0,0,0),1);vs=[];fs=[]
def rect(a,b,c,e):
    k=len(vs);vs.extend([tuple(c0+q@V((x,y,0))) for x,y in((a,b),(c,b),(c,e),(a,e))]);fs.append((k,k+1,k+2,k+3))
rect(-4,-4,-.34,4);rect(.30,-4,4,4);rect(-.34,-4,.30,-.17);rect(-.34,.17,.30,4)
for x in(-.13,.09):rect(x-.008,-.2,x+.008,.2)
gb=mesh('gobo',vs,fs,blk)
for a in('visible_diffuse','visible_glossy','visible_transmission','visible_camera'):setattr(gb,a,False)
area((-.6,-.5,.7),(0,0,0),.6,2.2,(.6,.75,1))
camera((0,-.50,.46),(0,-.005,.0),30)
if MODE=='see':see('book')
else:
    at.location=(0,0,-9)
    
    if MODE=='table':
        planar(table,'u',lambda q:((q.x+1.1)/2.2,(q.y+.9)/1.9));bake(table,'book-table',2048,1769,'DIFFUSE',40,pass_filter={'DIRECT','INDIRECT','COLOR'});raise SystemExit
    bake(page,'book-page',768,540,'DIFFUSE',160,pass_filter={'DIRECT','INDIRECT'})
    planar(table,'u',lambda q:((q.x+1.1)/2.2,(q.y+.9)/1.9));bake(table,'book-table',2048,1769,'DIFFUSE',40,pass_filter={'DIRECT','INDIRECT','COLOR'})
    j=join(parts,'parts');smart(j);bake(j,'book-parts',1024,1024,'COMBINED',72)
    pano('book-env',(.05,0,.09),64)
    at.location=(0,0,0);at.rotation_euler=(0,0,0);out('book',[page,j,at]+glass)
print('DONE')
