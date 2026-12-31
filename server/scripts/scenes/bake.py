exec(open('/tmp/bl/scene.py').read())
import numpy as np, json, time
T='day' if DAY else 'night';O='/tmp/bl/out/';K={}
S.cycles.use_denoising=False
def apply(o):
    bpy.ops.object.select_all(action='DESELECT');o.select_set(True);bpy.context.view_layer.objects.active=o;bpy.ops.object.convert(target='MESH')
def join(names,n):
    os=[bpy.data.objects[x] for x in names]
    for o in os:apply(o)
    bpy.ops.object.select_all(action='DESELECT')
    for o in os:
        mw=o.matrix_world.copy();o.parent=None;o.matrix_world=mw;o.select_set(True)
        while o.data.uv_layers:o.data.uv_layers.remove(o.data.uv_layers[0])
    bpy.context.view_layer.objects.active=os[0];bpy.ops.object.join();os[0].name=n;return os[0]
def only(o):
    bpy.ops.object.select_all(action='DESELECT');o.select_set(True);bpy.context.view_layer.objects.active=o
def smart(o,margin):
    only(o);u=o.data.uv_layers.new(name='bake');o.data.uv_layers.active=u
    bpy.ops.object.mode_set(mode='EDIT');bpy.ops.mesh.select_all(action='SELECT');bpy.ops.uv.smart_project(angle_limit=1.15,island_margin=margin);bpy.ops.object.mode_set(mode='OBJECT')
def bake(o,name,w,h,kind,spp,**k):
    t=time.time();only(o);im=bpy.data.images.new(name,w,h,float_buffer=True,alpha=False);im.colorspace_settings.name='Non-Color'
    for sl in o.material_slots:
        nt=sl.material.node_tree;n=nt.nodes.new('ShaderNodeTexImage');n.image=im;nt.nodes.active=n
        for x in nt.nodes:x.select=x==n
    S.cycles.samples=spp;S.render.bake.view_from='ACTIVE_CAMERA'
    bpy.ops.object.bake(type=kind,margin=8,use_clear=True,**k)
    a=np.empty(w*h*4,np.float32);im.pixels.foreach_get(a);a=a.reshape(h,w,4)[::-1,:,:3];np.save(O+f'{name}_{T}.npy',a.astype(np.float16));print('BAKE',name,round(time.time()-t),float(np.percentile(a,99.5)),flush=True)
desk=join([f'desk{i}' for i in range(8)],'desk')
def planar(o,lay,f,ok):
    u=o.data.uv_layers.new(name=lay);me=o.data
    for p in me.polygons:
        for l in p.loop_indices:
            q=me.vertices[me.loops[l].vertex_index].co;u.data[l].uv=f(q) if ok(p) else (-5,-5)
    o.data.uv_layers.active=o.data.uv_layers[lay]
up=lambda p:p.normal.z>.3
planar(desk,'near',lambda q:(q.x+.5,q.y+.49),up)
bake(desk,'near_light',1024,1024,'DIFFUSE',110,pass_filter={'DIRECT','INDIRECT'})
if DAY:bake(desk,'near_wood',2048,2048,'DIFFUSE',6,pass_filter={'COLOR'})
planar(desk,'far',lambda q:((q.x+.95)/1.9,q.y+.49),up)
bake(desk,'far_light',1024,512,'DIFFUSE',90,pass_filter={'DIRECT','INDIRECT'})
if DAY:bake(desk,'far_wood',2048,1024,'DIFFUSE',6,pass_filter={'COLOR'})
wall=bpy.data.objects['wall'];planar(wall,'w',lambda q:((q.x+1.4)/2.8,(q.z+.05)/1.4),lambda p:1)
bake(wall,'wall',1024,512,'DIFFUSE',128,pass_filter={'DIRECT','INDIRECT','COLOR'})
bake(sheet,'sheet',384,544,'DIFFUSE',160,pass_filter={'DIRECT','INDIRECT'})
things=join(['book0','book1','book2','book3','pages0','pages1','pages2','pages3','eraser','sleeve','tea'],'things')
smart(things,.004);bake(things,'things',2048,2048,'COMBINED',48)
def deci(o,r):
    m=o.modifiers.new('d','DECIMATE');m.ratio=r;apply(o)
ga=bpy.data.objects['galvano'];deci(ga,.26);bake(ga,'galvano',1024,1024,'COMBINED',72)
la=bpy.data.objects['lamp'];deci(la,.5);la.data.uv_layers[0].active_render=True;smart(la,.004);bake(la,'lamp',1024,1024,'COMBINED',96)
# surroundings, for reflections
wn.visible_camera=True;tg.hide_render=True
p=bpy.data.cameras.new('pano');p.type='PANO';p.panorama_type='EQUIRECTANGULAR';p.clip_start=.02;po=link(bpy.data.objects.new('pano',p));po.location=(0,-.22,.14);po.rotation_euler=(math.pi/2,0,0);S.camera=po
S.render.resolution_x=512;S.render.resolution_y=256;S.cycles.samples=128;S.cycles.use_denoising=True;S.render.image_settings.file_format='OPEN_EXR';S.render.filepath=O+f'env_{T}.exr';bpy.ops.render.render(write_still=True)
im=bpy.data.images.load(O+f'env_{T}.exr');im.colorspace_settings.name='Non-Color';a=np.empty(512*256*4,np.float32);im.pixels.foreach_get(a);np.save(O+f'env_{T}.npy',a.reshape(256,512,4)[::-1,:,:3])
if DAY:
    # pencil, tip at the origin, standing up
    def hexa(n,z0,z1,r0,r1,m,seg=6):
        vs=[(r0*math.cos(a*2*math.pi/seg),r0*math.sin(a*2*math.pi/seg),z0) for a in range(seg)]+[(r1*math.cos(a*2*math.pi/seg),r1*math.sin(a*2*math.pi/seg),z1) for a in range(seg)]
        o=mesh(n,vs,[(a,(a+1)%seg,seg+(a+1)%seg,seg+a) for a in range(seg)]+[tuple(range(seg-1,-1,-1)),tuple(range(seg,2*seg))],m,seg>6)
        return o
    pm=[hexa('lead',0,.0045,.00025,.0011,mat('m_lead',(.03,.03,.035),.35,.3),20),hexa('cone',.0045,.0185,.0011,.0036,mat('m_cone',(.62,.40,.20),.7),24)]
    bod=hexa('body',.0165,.150,.0040,.0040,mat('m_body',(.01,.16,.095),.28));bv=bod.modifiers.new('b','BEVEL');bv.width=.0006;bv.segments=3;apply(bod);pm.append(bod)
    pm+=[hexa('band',.150,.152,.00425,.00425,mat('m_band',(.85,.62,.15),.25,1),24),hexa('fer',.152,.163,.0040,.0040,mat('m_fer',(.80,.62,.28),.28,1),24),hexa('rub',.163,.171,.0037,.0035,mat('m_rub',(.75,.30,.28),.8),24)]
    pr=link(bpy.data.objects.new('pencil',None))
    for o in pm:
        o.parent=pr
        for q in o.data.polygons:q.use_smooth=o.name!='body'
    # titles on the spines
    for i,b in enumerate(books_at if 'books_at' in globals() else []):pass
    keep=[things,ga,la,sheet,tg,pr]+pm
    for o in(things,ga,la):
        for l in [l.name for l in o.data.uv_layers if not l.active]:o.data.uv_layers.remove(o.data.uv_layers[l])
        o.data.materials.clear()
    bpy.ops.object.select_all(action='DESELECT')
    for o in keep:o.select_set(True)
    bpy.ops.export_scene.gltf(filepath=O+'desk.glb',use_selection=True,export_yup=True,export_draco_mesh_compression_enable=False,export_image_format='NONE')
print('DONE',flush=True)
