# The rooms' calculated light, cleaned and saved as pictures. K is the "strength" that the scenes in world/ use.
import sys;sys.argv=['x','day','2','none']+sys.argv[1:]
src=open('/tmp/bl/enc.py').read();exec(src[:src.index("for n in sys.argv[3]")])
P='/home/user/prostuti/server/public/images/home/'
def rects(a,loc,ls):
    """lamps the camera does not see, but polished things must mirror: (place, aim, width, height, radiance, color)"""
    h,w=a.shape[:2];a=a.copy();lon=((np.arange(w)+.5)/w-.5)*2*np.pi;lat=(.5-(np.arange(h)+.5)/h)*np.pi;lo,la=np.meshgrid(lon,lat)
    # the panorama looks along +y, with +x on the right
    d=np.dstack([np.sin(lo)*np.cos(la),np.cos(lo)*np.cos(la),np.sin(la)])
    for c,t,W,H,e,col in ls:
        c,t=np.array(c,float)-loc,np.array(t,float)-loc;n=t-c;n/=np.linalg.norm(n);u=np.cross(n,[0,0,1]);u/=np.linalg.norm(u);v=np.cross(u,n)
        den=d@n;k=np.where(den<-1e-3,(c@n)/np.where(den<-1e-3,den,1),-1);q=d*k[...,None]-c;m=(k>0)*np.clip((W/2-abs(q@u))/(W*.04)+.5,0,1)*np.clip((H/2-abs(q@v))/(H*.04)+.5,0,1)
        a=a*(1-m[...,None])+m[...,None]*np.array(col)*e
    return a
def put(npy,out,k,q,h=3,f=lambda a:a):
    a=f(clean(g(npy),h) if h else g(npy));x=srgb(np.clip(a/k,0,1))*255+np.random.default_rng(1).uniform(-.5,.5,a.shape);p=P+out+'.webp';os.makedirs(os.path.dirname(p),exist_ok=True)
    Image.fromarray(np.clip(x.round(),0,255).astype(np.uint8)).save(p,quality=q,method=6);print(out,os.path.getsize(p)//1024,'KB',np.round(np.percentile(a,[50,99,99.8]),3))
def env(a):
    # the panorama's middle is +y; three's picture has -z (our +y) a quarter to the left of its middle
    return np.roll(a,-a.shape[1]//4,1)
J={'lab':lambda:[put('lab-bench','lab/bench',.5,86,4),put('lab-coil','lab/coil',1.5,84),put('lab-iron','lab/iron',1.,84),put('lab-back','lab/back',1.6,84,0),put('lab-env','lab/env',6.,88,0,lambda a:env(rects(a,np.array([-.035,-.02,.08]),[((-.9,-.7,1.0),(0,0,.1),.5,.8,14,(1,.86,.68)),((.95,.1,.8),(0,.1,.1),.35,.7,12,(.5,.85,1)),((0,.45,1.15),(0,.66,.2),1.8,.12,10,(1,.83,.6))])))],
'hall':lambda:[put('hall-wall','hall/wall',.25,86,4),put('hall-floor','hall/floor',.4,84,4),put('hall-stand','hall/stand',1.5,84),put('hall-env','hall/env',6.,88,0,env)],
'chess':lambda:[put('chess-board','chess/board',.8,86),put('chess-table','chess/table',.3,82,4),put('chess-pieces','chess/pieces',1.2,82),put('chess-env','chess/env',6.,88,0,lambda a:env(rects(a,np.array([.03,.03,.05]),[((.8,.75,.45),(0,.05,.03),.4,.5,5,(.42,.62,1)),((-.1,-1.,.7),(0,0,0),.5,.5,2,(1,.8,.6)),((-.62,.55,.78),(0,0,0),.12,.12,30,(1,.72,.42))])))],
'book':lambda:[put('book-page','book/page',1.6,90,5),put('book-table','book/table',.12,84,4),put('book-parts','book/parts',.8,84),put('book-env','book/env',6.,88,0,lambda a:env(rects(a,np.array([.05,0,.09]),[((-.9,.45,.5),(0,0,0),.5,.4,9,(1,.75,.45)),((-.6,-.5,.7),(0,0,0),.6,.6,3,(.6,.75,1))])))]}
for n in sys.argv[4:]:J[n]()
