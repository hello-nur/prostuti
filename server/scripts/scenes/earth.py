# Map tiles to one picture in plain longitude and latitude. NASA Blue Marble and Black Marble.
import numpy as np,cv2,math,os
z=7;n=2**z;L0,L1,B0,B1=48.,132.,-22.,56.
def go(d,W,H,out,q,f=lambda a:a):
    x0,x1=int((L0+180)/360*n),int((L1+180)/360*n);yy=lambda b:(1-math.asinh(math.tan(math.radians(b)))/math.pi)/2*n
    y0,y1=int(yy(B1)),int(yy(B0));big=np.zeros(((y1-y0+1)*256,(x1-x0+1)*256,3),np.uint8);miss=0
    for x in range(x0,x1+1):
        for y in range(y0,y1+1):
            t=cv2.imread(f'/tmp/as/{d}/package/tiles/{z}/{x}/{y}.jpeg')
            if t is None:miss+=1;continue
            big[(y-y0)*256:(y-y0+1)*256,(x-x0)*256:(x-x0+1)*256]=t
    lon=np.linspace(L0,L1,W,dtype=np.float32);lat=np.linspace(B1,B0,H)
    mx=np.tile(((lon+180)/360*n-x0)*256,(H,1)).astype(np.float32);my=np.tile(np.array([(yy(b)-y0)*256 for b in lat],np.float32)[:,None],(1,W))
    k=big.shape[1]/W;big=cv2.GaussianBlur(big,(0,0),max(.1,k*.35));r=f(cv2.remap(big,mx,my,cv2.INTER_LINEAR));cv2.imwrite(out,r,[cv2.IMWRITE_WEBP_QUALITY,q]);print(out,miss,os.path.getsize(out)//1024,'KB')
O='/home/user/prostuti/server/public/images/home/earth/';os.makedirs(O,exist_ok=True)
go('bm',2048,1902,O+'asia-day.webp',80);go('nm',2048,1902,O+'asia-night.webp',82)
for f,w,q in[('earth-day.jpg',1600,70),('earth-night.jpg',1600,70)]:
    a=cv2.imread('/tmp/as/eg/package/example/img/'+f);cv2.imwrite(O+f.replace('.jpg','.webp'),cv2.resize(a,(w,w//2),interpolation=cv2.INTER_AREA),[cv2.IMWRITE_WEBP_QUALITY,q])
a=cv2.imread('/tmp/as/eg/package/example/clouds/clouds.png',cv2.IMREAD_UNCHANGED);print(a.shape);c=a[...,3] if a.shape[2]==4 else a[...,0];cv2.imwrite(O+'clouds.webp',cv2.resize(c,(2048,1024),interpolation=cv2.INTER_AREA),[cv2.IMWRITE_WEBP_QUALITY,72])
os.system('ls -la '+O)
