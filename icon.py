# Draws app.ico and icon.png: a pump ring, open on the right like a C, around the upright screen.
import cairocffi as c, io, math
from PIL import Image
B,W=(.11,.31,.84),(1,1,1)
def draw(n):
    s=c.ImageSurface(c.FORMAT_ARGB32,n,n);x=c.Context(s);x.scale(n/64,n/64)
    def box(a,b,w,h,r):
        x.new_path()
        for cx,cy,t in((a+w-r,b+r,-.5),(a+w-r,b+h-r,0),(a+r,b+h-r,.5),(a+r,b+r,1)):x.arc(cx,cy,r,t*math.pi,(t+.5)*math.pi)
        x.close_path();x.fill()
    x.set_source_rgb(*B);box(0,0,64,64,14)
    small=n<=24
    x.set_source_rgb(*W);x.set_line_width(8 if small else 6);x.set_line_cap(c.LINE_CAP_BUTT)
    x.arc(32,32,20,math.radians(42),math.radians(318));x.stroke()
    box(26,23,12,18,1 if small else 2.5)
    b=io.BytesIO();s.write_to_png(b);return Image.open(b).convert('RGBA')
S=[16,20,24,32,40,48,64,128,256];I=[draw(n) for n in S]
I[-1].save('app.ico',sizes=[(n,n) for n in S],append_images=I[:-1]);I[-1].save('icon.png')
if __import__('sys').argv[1:]:
    p=Image.new('RGB',(620,280),(247,248,248));X=8
    for i in I[::-1]:p.paste(i,(X,8),i);X+=i.width+8
    p.save('/tmp/icons.png')
