exec(open('/tmp/bl/kit.py').read())
# A laboratory in the evening: dark stone bench, a shelf of reagent bottles behind, an old induction coil beside.
st=mat('bench',(.02,.024,.028),.22);b=st.node_tree.nodes['Principled BSDF'];tc=N(st,'ShaderNodeTexCoord');n=N(st,'ShaderNodeTexNoise',Scale=40,Detail=10,Roughness=.8);L(st,tc.outputs['Object'],n.inputs['Vector']);r=ramp(st,[(.35,(.02,.025,.03)),(.62,(.05,.058,.066)),(.8,(.16,.17,.18))]);L(st,n.outputs[0],r.inputs[0]);L(st,r.outputs[0],b.inputs['Base Color'])
bench=mesh('bench',[(-1,-.5,0),(1,-.5,0),(1,.42,0),(-1,.42,0)],[(0,1,2,3)],st)
tile=mat('tile',(.32,.42,.42),.18);b=tile.node_tree.nodes['Principled BSDF'];br=N(tile,'ShaderNodeTexBrick',Scale=9,offset=.5);tc=N(tile,'ShaderNodeTexCoord');mp=N(tile,'ShaderNodeMapping');mp.inputs['Rotation'].default_value=(math.pi/2,0,0);L(tile,tc.outputs['Object'],mp.inputs[0]);L(tile,mp.outputs[0],br.inputs['Vector'])
br.inputs['Color1'].default_value=(.10,.22,.21,1);br.inputs['Color2'].default_value=(.13,.27,.25,1);br.inputs['Mortar'].default_value=(.035,.06,.06,1);br.inputs['Mortar Size'].default_value=.012;L(tile,br.outputs[0],b.inputs['Base Color'])
bp=N(tile,'ShaderNodeBump',Strength=.6,Distance=.003,invert=True);L(tile,br.outputs[1],bp.inputs['Height']);L(tile,bp.outputs[0],b.inputs['Normal'])
back=mesh('back',[(-1.8,.72,-.3),(1.8,.72,-.3),(1.8,.72,1.5),(-1.8,.72,1.5)],[(0,1,2,3)],tile)
W=wood();shelfs=[box('sh',(2.6,.16,.022),W,(0,.62,z),.002) for z in(.215,.50)]
def g(n,c,rough=0.):
    m=mat(n,c,rough);p=m.node_tree.nodes['Principled BSDF'];p.inputs['Transmission Weight'].default_value=1;p.inputs['IOR'].default_value=1.45;return m
clear=g('clear',(.95,1,.98));amber=g('amber',(.42,.13,.02));liq=[g(f'l{i}',c) for i,c in enumerate([(.03,.30,.85),(.02,.55,.33),(.85,.35,.02),(.60,.03,.25),(.95,.80,.10)])]
cap=mat('cap',(.02,.02,.022),.4);lab=mat('label',(.80,.76,.64),.8)
random.seed(11);bottles=[]
for z in(.226,.511):
    x=-1.25
    while x<1.25:
        r=random.uniform(.028,.044);h=random.uniform(.10,.165);kind=random.random();x+=r
        o=lathe('bot',[(0,0),(r*.94,0),(r,.005),(r,h*.62),(r*.86,h*.72),(r*.42,h*.80),(r*.40,h*.93),(r*.48,h*.94),(r*.48,h)],amber if kind<.42 else clear,40);o.location=(x,.62,z);bottles.append(o)
        if kind>=.42:
            q=h*random.uniform(.3,.6);k=lathe('liq',[(0,.003),(r*.95,.003),(r*.95,q),(0,q)],random.choice(liq),40);k.location=(x,.62,z);bottles.append(k)
        c=lathe('cap',[(0,h*.99),(r*.52,h*.99),(r*.52,h*1.12),(r*.46,h*1.14),(0,h*1.14)],cap,32);c.location=(x,.62,z);bottles.append(c)
        vs=[];
        for s in range(9):
            a=-math.pi/2+(s/8-.5)*1.5;vs+=[(x+(r+.0006)*math.cos(a),.62+(r+.0006)*math.sin(a),z+h*.16),(x+(r+.0006)*math.cos(a),.62+(r+.0006)*math.sin(a),z+h*.5)]
        bottles.append(mesh('lab',vs,[(2*s,2*s+2,2*s+3,2*s+1) for s in range(8)],lab,True))
        x+=r+random.uniform(.004,.022)
coil=glb('/tmp/as/gl/coil_u.glb',.0254*.92,(.175,.15,0),62,'coil')
# iron stand with a ring, for the dropping glass
iron=mat('iron',(.05,.05,.055),.38,.9)
sb=[box('base',(.15,.10,.012),iron,(-.115,.10,.006),.003,3)]
rod=lathe('rod',[(0,.012),(.0052,.012),(.0052,.47),(.004,.474),(0,.474)],iron,20);rod.location=(-.115,.10,0);sb.append(rod)
arm=lathe('arm',[(0,0),(.0038,0),(.0038,.105),(0,.105)],iron,16);arm.rotation_euler=(math.radians(90),0,math.radians(49));arm.location=(-.115,.10,.375);sb.append(arm)
clamp_=box('clamp',(.03,.028,.024),iron,(-.115,.10,.375),.003,3);sb.append(clamp_)
sky((.4,.6,.8),.05)
area((-.9,-.7,1.0),(0,.0,.1),.5,24,(1,.86,.68),.8)
area((.95,.1,.8),(0,.1,.1),.35,13,(.45,.85,1),.7)
area((0,.45,1.15),(0,.66,.2),1.8,22,(1,.83,.60),.12)
camera((0,-.78,.235),(0,.05,.150),34)
# the flask, only for previews: the page draws it live
def flask():
    o=lathe('flask',[(0,0),(.062,0),(.068,.004),(.0685,.010),(.0235,.118),(.0225,.125),(.0225,.158),(.026,.161),(.026,.164),(.021,.164),(.021,.125),(.022,.117),(.0665,.010),(.060,.0025),(0,.0025)],clear,72)
    k=lathe('fl',[(0,.003),(.0662,.0105),(.0445,.062),(0,.062)],liq[0],72)
    for x in(o,k):x.location=(-.035,.0,0)
if MODE=='see':flask();see('lab')
else:
    planar(bench,'u',lambda q:((q.x+1)/2,(q.y+.5)/.92));bake(bench,'lab-bench',1536,707,'DIFFUSE',64,pass_filter={'DIRECT','INDIRECT','COLOR'})
    ms=[o for o in bpy.data.objects if o.type=='MESH' and o.name=='coil'][0];m=ms.modifiers.new('d','DECIMATE');m.ratio=.24;apply(ms);bake(ms,'lab-coil',1024,1024,'COMBINED',72)
    sj=join(sb,'iron');smart(sj);bake(sj,'lab-iron',512,512,'COMBINED',96)
    pano('lab-env',(-.035,-.02,.08),96)
    # the shelf, out of focus, on a picture that stands behind the bench
    hid=[ms,sj]
    for o in hid:o.hide_render=True
    c=camera((0,-.78,.235),(0,.05,.235),50);c.data.dof.use_dof=True;c.data.dof.focus_distance=.8;c.data.dof.aperture_fstop=1.0;c.data.lens;S.cycles.max_bounces=10
    c.data.angle=2*math.atan(.62/1.4);shot('lab-back',1536,640,96)
    out('lab',[ms,sj])
print('DONE')
