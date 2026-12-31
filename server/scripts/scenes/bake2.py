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

if 0:bake(desk,'near_wood',2048,2048,'DIFFUSE',6,pass_filter={'COLOR'})
planar(desk,'far',lambda q:((q.x+.95)/1.9,q.y+.49),up)
bake(desk,'far_light',1024,512,'DIFFUSE',90,pass_filter={'DIRECT','INDIRECT'})
if 0:bake(desk,'far_wood',2048,1024,'DIFFUSE',6,pass_filter={'COLOR'})
wall=bpy.data.objects['wall'];planar(wall,'w',lambda q:((q.x+1.4)/2.8,(q.z+.05)/1.4),lambda p:1)
bake(wall,'wall',1024,512,'DIFFUSE',128,pass_filter={'DIRECT','INDIRECT','COLOR'})
bake(sheet,'sheet',384,544,'DIFFUSE',160,pass_filter={'DIRECT','INDIRECT'})
print('DONE')
