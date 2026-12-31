# Shared by lab.py, hall.py, chess.py and book.py: materials, shapes, and the calculation of light into pictures.
import re
src=open('/tmp/bl/scene.py').read()
exec(src[:src.index("W=wood()")])            # helpers and the wood
exec(src[src.index("def glb("):src.index("lamp=glb(")])
import numpy as np, json, time, sys
O='/tmp/bl/out/'
MODE=sys.argv[1] if len(sys.argv)>1 else 'see'
S.render.engine='CYCLES';S.view_settings.view_transform='AgX';S.view_settings.look='AgX - Medium High Contrast';S.cycles.max_bounces=7;S.cycles.use_denoising=True;S.cycles.sample_clamp_indirect=6
def emit(n,c,e):
    m=bpy.data.materials.new(n);m.use_nodes=True;t=m.node_tree;t.nodes.clear();a=t.nodes.new('ShaderNodeEmission');a.inputs[0].default_value=(*c,1);a.inputs[1].default_value=e;o=t.nodes.new('ShaderNodeOutputMaterial');t.links.new(a.outputs[0],o.inputs[0]);return m
def sky(c,e):
    w=bpy.data.worlds.new('w');S.world=w;w.use_nodes=True;b=w.node_tree.nodes['Background'];b.inputs[0].default_value=(*c,1);b.inputs[1].default_value=e
def area(loc,tgt,size,e,c=(1,1,1),sy=None):
    d=bpy.data.lights.new('a','AREA');o=link(bpy.data.objects.new('a',d));o.location=loc;o.rotation_euler=(V(tgt)-V(loc)).to_track_quat('-Z','Y').to_euler();d.size=size;d.energy=e;d.color=c
    if sy:d.shape='RECTANGLE';d.size_y=sy
    return o
def spot(loc,tgt,ang,e,c=(1,1,1),r=.02,blend=.5):
    d=bpy.data.lights.new('s','SPOT');o=link(bpy.data.objects.new('s',d));o.location=loc;o.rotation_euler=(V(tgt)-V(loc)).to_track_quat('-Z','Y').to_euler();d.spot_size=math.radians(ang);d.energy=e;d.color=c;d.shadow_soft_size=r;d.spot_blend=blend;return o
def camera(loc,tgt,fov):
    c=link(bpy.data.objects.new('cam',bpy.data.cameras.new('cam')));S.camera=c;c.location=loc;c.rotation_euler=(V(tgt)-V(loc)).to_track_quat('-Z','Y').to_euler();c.data.sensor_fit='VERTICAL';c.data.angle=math.radians(fov);c.data.clip_start=.01;return c
def see(n,w=390,h=560,spp=24,**k):
    S.cycles.samples=spp;S.render.resolution_x=w;S.render.resolution_y=h;S.render.filepath=f'/tmp/bl/see_{n}.png';bpy.ops.render.render(write_still=True)
def only(o):
    bpy.ops.object.select_all(action='DESELECT');o.select_set(True);bpy.context.view_layer.objects.active=o
def apply(o):only(o);bpy.ops.object.convert(target='MESH')
def join(os,n):
    for o in os:apply(o)
    bpy.ops.object.select_all(action='DESELECT')
    for o in os:
        mw=o.matrix_world.copy();o.parent=None;o.matrix_world=mw;o.select_set(True)
        while o.data.uv_layers:o.data.uv_layers.remove(o.data.uv_layers[0])
    bpy.context.view_layer.objects.active=os[0]
    if len(os)>1:bpy.ops.object.join()
    os[0].name=n;return os[0]
def smart(o,margin=.004):
    only(o);u=o.data.uv_layers.new(name='bake');o.data.uv_layers.active=u
    bpy.ops.object.mode_set(mode='EDIT');bpy.ops.mesh.select_all(action='SELECT');bpy.ops.uv.smart_project(angle_limit=1.15,island_margin=margin);bpy.ops.object.mode_set(mode='OBJECT')
def planar(o,lay,f,ok=lambda p:1):
    u=o.data.uv_layers.new(name=lay);me=o.data
    for p in me.polygons:
        for l in p.loop_indices:
            q=o.matrix_world@me.vertices[me.loops[l].vertex_index].co;u.data[l].uv=f(q) if ok(p) else (-5,-5)
    me.uv_layers.active=me.uv_layers[lay]
def bake(o,name,w,h,kind,spp,**k):
    t=time.time();only(o);im=bpy.data.images.new(name,w,h,float_buffer=True,alpha=False);im.colorspace_settings.name='Non-Color'
    for sl in o.material_slots:
        nt=sl.material.node_tree;n=nt.nodes.new('ShaderNodeTexImage');n.image=im;nt.nodes.active=n
        for x in nt.nodes:x.select=x==n
    S.cycles.use_denoising=False;S.cycles.samples=spp;S.render.bake.view_from='ACTIVE_CAMERA'
    bpy.ops.object.bake(type=kind,margin=8,use_clear=True,**k)
    a=np.empty(w*h*4,np.float32);im.pixels.foreach_get(a);a=a.reshape(h,w,4)[::-1,:,:3];np.save(O+name+'.npy',a.astype(np.float16));print('BAKE',name,round(time.time()-t),float(np.percentile(a,99.5)),flush=True)
def shot(name,w,h,spp):
    """what the camera sees, in linear light"""
    t=time.time();S.cycles.use_denoising=True;S.cycles.samples=spp;S.render.resolution_x=w;S.render.resolution_y=h;S.render.image_settings.file_format='OPEN_EXR';S.render.filepath=O+name+'.exr';bpy.ops.render.render(write_still=True)
    im=bpy.data.images.load(O+name+'.exr');im.colorspace_settings.name='Non-Color';a=np.empty(w*h*4,np.float32);im.pixels.foreach_get(a);a=a.reshape(h,w,4)[::-1,:,:3];np.save(O+name+'.npy',a.astype(np.float16));print('SHOT',name,round(time.time()-t),float(np.percentile(a,99.5)),flush=True)
def pano(name,loc,spp=64,w=1024):
    c=S.camera;p=bpy.data.cameras.new('pano');p.type='PANO';p.panorama_type='EQUIRECTANGULAR';p.clip_start=.02;o=link(bpy.data.objects.new('pano',p));o.location=loc;o.rotation_euler=(math.pi/2,0,0);S.camera=o;shot(name,w,w//2,spp);S.camera=c
def out(name,os):
    for o in os:
        if o.type!='MESH':continue
        for l in [l.name for l in o.data.uv_layers if not l.active]:o.data.uv_layers.remove(o.data.uv_layers[l])
    bpy.ops.object.select_all(action='DESELECT')
    for o in os:o.hide_viewport=False;o.select_set(True)
    bpy.ops.export_scene.gltf(filepath=O+name+'.glb',use_selection=True,export_yup=True,export_image_format='NONE')
