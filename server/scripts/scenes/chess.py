exec(open('/tmp/bl/kit.py').read())
# The end of a game, late at night: white's rook goes from d1 to d8 and it is mate.
def poly(n,c,c2,ro):
    m=mat(n,c,ro);b=m.node_tree.nodes['Principled BSDF'];tc=N(m,'ShaderNodeTexCoord');mp=N(m,'ShaderNodeMapping');mp.inputs['Scale'].default_value=(90,90,7);L(m,tc.outputs['Object'],mp.inputs[0]);n1=N(m,'ShaderNodeTexNoise',Scale=1,Detail=5,Distortion=.5);L(m,mp.outputs[0],n1.inputs['Vector']);r=ramp(m,[(.35,c2),(.65,c)]);L(m,n1.outputs[0],r.inputs[0]);L(m,r.outputs[0],b.inputs['Base Color']);b.inputs['Coat Weight'].default_value=.6;b.inputs['Coat Roughness'].default_value=.12;return m
light=poly('box',(.72,.44,.19),(.56,.31,.115),.3);dark=poly('ebony',(.045,.022,.014),(.018,.010,.008),.26)
sql=poly('sql',(.66,.42,.20),(.52,.31,.13),.3);sqd=poly('sqd',(.17,.065,.028),(.10,.036,.016),.3)
F='abcdefgh';sq=lambda s:((F.index(s[0])-3.5)*.05,(int(s[1])-4.5)*.05)
foot=[(0,0),(.0172,0),(.0178,.0015),(.0178,.004),(.0165,.0062),(.0168,.0075),(.0150,.0105),(.0128,.0125)]
def pawn():return foot[:-1]+[(.0118,.0125),(.0085,.017),(.0062,.026),(.0060,.030),(.0098,.0315),(.0100,.0328),(.0070,.0340),(.0062,.0350)]+[(.0092*math.sin(a),.0428-.0092*math.cos(a)) for a in [.75+k*(math.pi-.75)/12 for k in range(13)]]
def tall(h):return foot+[(.0100,.019),(.0078,.030),(.0070,h*.62),(.0084,h*.66),(.0120,h*.675),(.0122,h*.69),(.0088,h*.705),(.0092,h*.72)]
def piece(k,m,s=None):
    if k=='P':o=lathe('p',pawn(),m,40)
    if k=='R':
        o=lathe('r',foot+[(.0108,.018),(.0094,.030),(.0092,.040),(.0118,.0435),(.0136,.0455),(.0138,.058),(.0100,.058),(.0098,.050),(0,.050)],m,48)
        for a in(0,60,120):
            c=box('cut',(.04,.0046,.012),m,(0,0,.0595),0);c.rotation_euler[2]=math.radians(a);apply(c);q=o.modifiers.new('b','BOOLEAN');q.operation='DIFFERENCE';q.object=c;apply(o);bpy.data.objects.remove(c)
    if k=='B':
        o=lathe('b',tall(.062)+[(.0104,.050),(.0108,.055),(.0092,.062),(.0050,.0695),(.0026,.0715),(.0032,.0735),(.0030,.0760),(0,.0775)],m,40)
        c=box('cut',(.02,.03,.0022),m,(.0085,0,.0640),0);c.rotation_euler[1]=math.radians(-52);apply(c);q=o.modifiers.new('b','BOOLEAN');q.operation='DIFFERENCE';q.object=c;apply(o);bpy.data.objects.remove(c)
    if k=='Q':
        o=lathe('q',tall(.078)+[(.0082,.058),(.0098,.066),(.0132,.0745),(.0122,.0755),(.0098,.0735),(.0085,.0775),(.0040,.0805),(.0030,.0815),(.0036,.0838),(.0026,.0860),(0,.0868)],m,48);js=[o]
        for a in range(9):
            t=a*2*math.pi/9;bpy.ops.mesh.primitive_uv_sphere_add(segments=12,ring_count=8,radius=.0019,location=(.0126*math.cos(t),.0126*math.sin(t),.0758));c=bpy.context.object;c.data.materials.append(m)
            for p in c.data.polygons:p.use_smooth=True
            js.append(c)
        o=join(js,'q')
    if k=='K':
        o=lathe('k',tall(.082)+[(.0084,.060),(.0100,.070),(.0122,.0785),(.0118,.0800),(.0085,.0830),(.0030,.0850),(.0028,.0858),(0,.0858)],m,48)
        o=join([o,box('c1',(.0038,.0030,.0140),m,(0,0,.0915),.0006),box('c2',(.0105,.0030,.0036),m,(0,0,.0930),.0006)],'k')
    if s:o.location=(*sq(s),0)
    return o
statics=[piece(k,m,s) for k,m,s in [('K',light,'g1'),('P',light,'f2'),('P',light,'g2'),('P',light,'h2'),('P',light,'a3'),('B',light,'b2'),('P',light,'e4'),('P',dark,'f7'),('P',dark,'g7'),('P',dark,'h6'),('P',dark,'a6'),('Q',dark,'c2'),('B',dark,'b7'),('P',dark,'b5')]]
# taken pieces beside the board
for k,m,x,y in[('P',light,-.262,.05),('P',light,-.268,.10),('B',light,-.255,-.01),('R',dark,.262,-.04),('P',dark,.268,.02),('Q',light,-.262,.16)]:
    o=piece(k,m);o.location=(x,y,-.018);statics.append(o)
sqs=[box('sq',(.0498,.0498,.004),sqd if(i+j)%2==0 else sql,((i-3.5)*.05,(j-3.5)*.05,-.002),.0002,1) for i in range(8) for j in range(8)]
frame=[box('fr',(.45,.026,.018),dark,(0,s*.2125,-.0088),.0018,3) for s in(-1,1)]+[box('fr',(.026,.45,.018),dark,(s*.2125,0,-.0089),.0018,3) for s in(-1,1)]+[box('inl',(.402,.402,.003),light,(0,0,-.0055),0)]
W=wood();W.node_tree.nodes['Principled BSDF'].inputs['Roughness'].default_value=.3
hs=[n for n in W.node_tree.nodes if n.type=='HUE_SAT'][0]
for l in list(hs.inputs['Value'].links):W.node_tree.links.remove(l)
hs.inputs['Value'].default_value=.34
table=mesh('table',[(-.9,-.6,-.018),(.9,-.6,-.018),(.9,.9,-.018),(-.9,.9,-.018)],[(0,1,2,3)],W)
mover=piece('R',light);king=piece('K',dark)
mover.location=(*sq('d1'),0);king.location=(*sq('g8'),0)
sky((.35,.5,.9),.012)
spot((-.62,.55,.78),(.0,.0,0),46,58,(1,.72,.42),.03,.45)
area((.8,.75,.45),(0,.05,.03),.4,4,(.42,.62,1),.5)
area((-.1,-1.0,.7),(0,0,0),.5,2,(1,.80,.6))
camera((-.30,-.60,.34),(.0,.0,.012),30)
if MODE=='see':see('chess')
else:
    # the two pieces that move leave no shadow in the pictures; the page draws theirs
    mover.location=king.location=(0,0,-9)
    bj=join(sqs+frame,'board');planar(bj,'u',lambda q:((q.x+.23)/.46,(q.y+.23)/.46),lambda p:p.normal.z>.5 and (bj.matrix_world@p.center).z>-.002);bake(bj,'chess-board',1024,1024,'DIFFUSE',72,pass_filter={'DIRECT','INDIRECT','COLOR'})
    planar(table,'u',lambda q:((q.x+.9)/1.8,(q.y+.6)/1.5));bake(table,'chess-table',1536,1280,'DIFFUSE',48,pass_filter={'DIRECT','INDIRECT','COLOR'})
    sj=join(statics,'pieces');m=sj.modifiers.new('d','DECIMATE');m.ratio=.8;apply(sj);smart(sj,.002);bake(sj,'chess-pieces',2048,2048,'COMBINED',48)
    pano('chess-env',(.03,.03,.05),64)
    mover.location=king.location=(0,0,0);mover.name='mover';king.name='king';out('chess',[sj,mover,king])
print('DONE')
