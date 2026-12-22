# Draws app.ico and icon.png: the cooler's upright screen showing three level bars.
import cairocffi as c, io
from PIL import Image
Y,K,W=(1,.77,0),(.08,.08,.08),(1,1,1)
def draw(n):
    s=c.ImageSurface(c.FORMAT_ARGB32,n,n);x=c.Context(s);x.scale(n/16,n/16)
    def box(a,b,w,h,q):x.rectangle(a,b,w,h);x.set_source_rgb(*q);x.fill()
    box(2,0,12,16,Y);box(3,1,10,14,K)
    box(4,8,2,6,Y);box(7,3,2,11,Y);box(10,6,2,8,W)
    b=io.BytesIO();s.write_to_png(b);return Image.open(b).convert('RGBA')
S=[16,20,24,32,40,48,64,128,256];I=[draw(n) for n in S]
I[-1].save('app.ico',sizes=[(n,n) for n in S],append_images=I[:-1]);I[-1].save('icon.png')
