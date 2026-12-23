# Simulated cooler over TCP: strict about everything the real one was seen to require.
import socket,re,io,json,sys
from PIL import Image
def un(b): return re.sub(rb'\x5b([\x01\x02])',lambda m:b'\x5a' if m[1]==b'\x01' else b'\x5b',b)
def es(b): return b.replace(b'\x5b',b'\x5b\x02').replace(b'\x5a',b'\x5b\x01')
def fr(p):
    b=(len(p)+5).to_bytes(2,'big')+p; return b'\x5a'+es(b+bytes([sum(b)&255]))+b'\x5a'
s=socket.create_server(('127.0.0.1',9555)); seen=set(); ok=0
while 1:
    c,_=s.accept(); buf=b''; cur=None
    while 1:
        d=c.recv(65536)
        if not d: break
        buf+=d
        while 1:
            if cur and cur['left']:
                k=buf[:cur['left']]; cur['b'].append(k); cur['left']-=len(k); buf=buf[len(k):]
                if cur['left']: break
                c.sendall(fr(b'1 200\r\nAckNumber=0\r\n\r\n')); continue
            i=buf.find(b'\x5a'); j=buf.find(b'\x5a',i+1)
            if i<0 or j<0: break
            assert i==0,('junk',buf[:20]); b=un(buf[1:j]); buf=buf[j+1:]
            assert int.from_bytes(b[:2],'big')==len(b)+2 and sum(b[:-1])&255==b[-1]
            p=b[2:-1]
            t=p.decode(); cmd=t.split()[1]; q=int(re.search(r'SeqNumber=(\d+)',t)[1]); body=t.split('\r\n\r\n',1)[1]; code,r=200,''
            if cmd=='conn': r='{"attribute":["Status"],"sn":"TESTZ[Z"}'
            if cmd=='transport':
                m=json.loads(body); r='{"state":"success","blockMaxSize":1024}'
                if m['fileName'] in seen and m['fileName'].endswith('.osd'): code,r=400,'{"state":"failure","message":"end"}'
                seen.add(m['fileName']); cur=dict(m,b=[],left=m['fileSize'])
            if cmd=='transported':
                x=b''.join(cur['b']); assert len(x)==cur['fileSize']; vid=cur['fileName'].endswith('.mp4')
                if vid: open('/tmp/last.mp4','wb').write(x)
                else: im=Image.open(io.BytesIO(x)); im.load(); assert im.size==(240,320) and im.mode=='RGBA'
                ok+=1
                open('/tmp/last.png','wb').write(x) if not vid else None; open('/tmp/ok.txt','w').write(f'{ok} frames, last {len(x)} bytes'); r='{"state":"success"}'
            h=f'1 {code}\r\nAckNumber={q+1}\r\n'+(f'ContentType=json\r\nContentLength={len(r)}\r\n' if r else '')+'\r\n'+r
            c.sendall(fr(h.encode()))
