exec(open('/tmp/bl/kit.py').read())
# A museum hall: dark painted wall with a moulding, polished concrete floor, a round stone stand under a spotlight.
wallm=mat('w',(.045,.085,.075),.85);b=wallm.node_tree.nodes['Principled BSDF'];tc=N(wallm,'ShaderNodeTexCoord');n=N(wallm,'ShaderNodeTexNoise',Scale=3,Detail=9);L(wallm,tc.outputs['Object'],n.inputs['Vector']);r=ramp(wallm,[(.3,(.035,.075,.066)),(.7,(.055,.10,.088))]);L(wallm,n.outputs[0],r.inputs[0]);L(wallm,r.outputs[0],b.inputs['Base Color'])
fl=mat('f',(.2,.2,.2),.3);b=fl.node_tree.nodes['Principled BSDF'];tc=N(fl,'ShaderNodeTexCoord');n=N(fl,'ShaderNodeTexNoise',Scale=1.7,Detail=12,Roughness=.7);L(fl,tc.outputs['Object'],n.inputs['Vector']);r=ramp(fl,[(.3,(.10,.095,.085)),(.7,(.22,.21,.19))]);L(fl,n.outputs[0],r.inputs[0]);L(fl,r.outputs[0],b.inputs['Base Color'])
st=mat('s',(.6,.58,.53),.45);b=st.node_tree.nodes['Principled BSDF'];tc=N(st,'ShaderNodeTexCoord');n=N(st,'ShaderNodeTexNoise',Scale=7,Detail=12,Roughness=.72,Distortion=1.1);L(st,tc.outputs['Object'],n.inputs['Vector']);r=ramp(st,[(.35,(.42,.39,.34)),(.5,(.66,.63,.57)),(.7,(.74,.72,.67))]);L(st,n.outputs[0],r.inputs[0]);L(st,r.outputs[0],b.inputs['Base Color'])
wall=[box('wall',(9,.2,5),wallm,(0,2.3,1.7),0)]
gap=1.5
for k in range(-3,3):
    x=(k+.5)*gap
    for (w,h,cx,cz) in [(gap-.3,.035,x,3.15),(gap-.3,.035,x,.35),(.035,2.83,x-(gap-.3)/2,1.75),(.035,2.83,x+(gap-.3)/2,1.75)]:wall.append(box('m',(w,.03,h),wallm,(cx,2.19,cz),.008,3))
wall.append(box('skirt',(9,.05,.16),wallm,(0,2.18,-.72),.01,3))
floor=mesh('floor',[(-4.5,-2.7,-.8),(4.5,-2.7,-.8),(4.5,2.2,-.8),(-4.5,2.2,-.8)],[(0,1,2,3)],fl)
stand=lathe('stand',[*reversed([(0,0),(.60,0),(.612,-.004),(.62,-.014),(.62,-.06),(.612,-.07),(.58,-.075),(.56,-.09),(.56,-.70),(.57,-.715),(.62,-.725),(.63,-.735),(.63,-.80)])],st,128)
sky((.5,.65,.8),.08)
spot((-1.5,-1.6,2.9),(0,0,.1),56,1100,(1,.86,.66),.04,.5)
spot((1.9,.6,2.8),(0,0,.2),32,190,(.62,.80,1),.05,.5)
for k in(-2,0,2):spot((k*1.5+.0,1.2,3.6),(k*1.5,2.2,1.4),70,330,(1,.80,.55),.03,.9)
camera((0,-3.25,.95),(0,0,.22),34)
if MODE=='see':
    e=glb('/tmp/bl/tr.glb',.52,(0,0,0),25,'t');see('hall')
elif MODE=='stand':
    wa=join(wall,'wall');planar(wa,'u',lambda q:((q.x+4.5)/9,(q.z+.8)/5),lambda p:p.normal.y<.5)
    apply(stand);smart(stand);bake(stand,'hall-stand',1024,1024,'COMBINED',56);out('hall',[wa,stand])
else:
    wa=join(wall,'wall');planar(wa,'u',lambda q:((q.x+4.5)/9,(q.z+.8)/5),lambda p:p.normal.y<.5);bake(wa,'hall-wall',1536,853,'DIFFUSE',48,pass_filter={'DIRECT','INDIRECT','COLOR'})
    planar(floor,'u',lambda q:((q.x+4.5)/9,(q.y+2.7)/4.9));bake(floor,'hall-floor',1024,558,'DIFFUSE',64,pass_filter={'DIRECT','INDIRECT','COLOR'})
    apply(stand);smart(stand);bake(stand,'hall-stand',1024,1024,'COMBINED',72)
    pano('hall-env',(0,0,.45));out('hall',[wa,stand])
print('DONE')
