import numpy as np,sys,cv2,os
from PIL import Image
O='/tmp/bl/out/';D='/home/user/prostuti/server/public/images/home/desk/';os.makedirs(D,exist_ok=True)
T=sys.argv[1];K={'day':2.,'night':float(sys.argv[2]) if len(sys.argv)>2 else 2.}[T]
g=lambda n:np.load(O+n+'.npy').astype(np.float32)
srgb=lambda x:np.where(x<=.0031308,x*12.92,1.055*np.clip(x,1e-9,None)**(1/2.4)-.055)
def clean(a,h):
    # single bright specks of the light calculation
    for _ in range(2):
        md=np.dstack([cv2.medianBlur(a[...,i].copy(),5) for i in range(3)]);lum=a.sum(2);lm=md.sum(2)
        sp=(lum>lm*1.22+.012);sp=cv2.dilate(sp.astype(np.uint8),np.ones((2,2),np.uint8))[...,None]>0;a=np.where(sp,md,a)
    m=max(a.max()*.0+np.percentile(a,99.8),1e-6);e=(np.sqrt(np.clip(a/m,0,1))*255).astype(np.uint8)
    e=cv2.fastNlMeansDenoisingColored(e,None,h,h,5,13);return (e.astype(np.float32)/255)**2*m
def save(a,n,q,k=K):
    x=srgb(np.clip(a/k,0,1))*255+np.random.default_rng(1).uniform(-.5,.5,a.shape);p=D+f'{n}-{T}.webp'
    Image.fromarray(np.clip(x.round(),0,255).astype(np.uint8)).save(p,quality=q,method=6);print(n,os.path.getsize(p)//1024,'KB',np.round(np.percentile(a,[50,99,99.8]),2))
up=lambda a,w,h:cv2.resize(a,(w,h),interpolation=cv2.INTER_CUBIC)
def tea(a):
    # light that came through the glass is speckled: smooth it, inside the tea's own part of the picture only
    import json
    h,w=a.shape[:2];m=np.zeros((h,w),np.uint8)
    for t in json.load(open(O+'tea.json')):cv2.fillPoly(m,[np.round(np.array(t)*[w,h]).astype(np.int32)],1)
    cap=np.percentile(a[m>0],90,axis=0);f=m[...,None].astype(np.float32);b=np.minimum(a,cap)*f
    s=cv2.GaussianBlur(b,(0,0),14)/np.maximum(cv2.GaussianBlur(f,(0,0),14),1e-3)[...,None]
    g=cv2.dilate(m,np.ones((9,9),np.uint8))[...,None]>0;return np.where(g,s,a)
def do(n):
    if n=='near':save(np.clip(up(clean(g('near_light_'+T),4),2048,2048),0,None)*g('near_wood_day'),n,84)
    if n=='far':
        a=np.clip(up(clean(g('far_light_'+T),5),2048,1024),0,None)*g('far_wood_day');a[:,560:1490]=a[:,560:561]*0+a[:,560:1490].mean((0,1));save(a,n,78)
    if n=='wall':save(clean(g('wall_'+T),5),n,96)
    if n=='sheet':save(clean(g('sheet_'+T),6)*.88,n,96)
    if n in('things','galvano','lamp'):a=clean(g(n+'_'+T),3);save(tea(a) if n=='things' else a,n,84)
    if n=='env':a=g('env_'+T);save(np.roll(a,-a.shape[1]//4,1),n,85,6.)
for n in sys.argv[3].split(','):do(n)
