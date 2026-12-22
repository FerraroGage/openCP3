# Draws app.ico and icon.png: a cooler's radiator fins wrapped around a glowing round gauge.
import cairocffi as c, math, io
from PIL import Image
def draw(n):
    s=c.ImageSurface(c.FORMAT_ARGB32,n,n);x=c.Context(s);x.scale(n/256,n/256)
    def rr(a,b,w,h,r):
        x.new_path()
        for cx,cy,t in((a+w-r,b+r,-90),(a+w-r,b+h-r,0),(a+r,b+h-r,90),(a+r,b+r,180)):x.arc(cx,cy,r,math.radians(t),math.radians(t+90))
        x.close_path()
    g=c.LinearGradient(0,0,0,256);g.add_color_stop_rgb(0,.33,.17,.52);g.add_color_stop_rgb(1,.12,.06,.24);rr(34,8,188,240,44);x.set_source(g);x.fill()
    if n>=40:
        rr(50,24,156,208,30);x.set_source_rgb(.045,.03,.09);x.fill()
        cy,r,w=118,54,19
    else: cy,r,w=128,62,30
    x.set_line_width(w);x.set_line_cap(c.LINE_CAP_ROUND);a0=math.radians(135);sw=math.radians(270)
    x.new_path();x.arc(128,cy,r,a0,a0+sw);x.set_source_rgba(.78,.61,1,.24);x.stroke()
    g=c.LinearGradient(70,170,190,60);g.add_color_stop_rgb(0,.31,.85,.8);g.add_color_stop_rgb(1,.86,.7,1)
    x.new_path();x.arc(128,cy,r,a0,a0+sw*.7);x.set_source(g);x.stroke()
    if n>=40:
        for i in range(5):
            rr(78+i*21,192,14,20,4);x.set_source_rgba(*((.31,.85,.8,1) if i<3 else (.78,.61,1,.28)));x.fill()
    b=io.BytesIO();s.write_to_png(b);return Image.open(b).convert('RGBA')
S=[16,20,24,32,40,48,64,128,256];I=[draw(n) for n in S]
I[-1].save('app.ico',sizes=[(n,n) for n in S],append_images=I[:-1]);I[-1].save('icon.png')
w=Image.new('RGBA',(560,280),(232,234,238,255));o=10
for n in(256,64,48,32,24,16):
    im=I[S.index(n)];w.paste(im,(o,12),im);o+=n+12
w.save('/tmp/icons.png')
