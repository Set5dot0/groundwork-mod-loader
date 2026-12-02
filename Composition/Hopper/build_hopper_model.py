"""Author Quarry Hopper over the owner's tridem running gear and native lamp anchors.

Usage: python build_hopper_model.py donor.glb Quarry_Hopper.glb
Units are metres. glTF +Z is forward, +Y is up. Requires NumPy.
"""
import argparse
from collections import defaultdict
from copy import deepcopy
import json
import math
from pathlib import Path
import struct
import numpy as np

from hopper_fabrication import add_axle_mounts, add_fabrication, add_hub

AXES = np.eye(3)
GATE = np.array((0., .76, .43))
RINGS = [(.52, .80, -.10, .96), (.92, 1.70, -3.05, 3.22),
         (1.18, 2.28, -4.95, 5.15), (1.23, 3.45, -4.97, 5.17)]
PALETTE = {
    'Deep fjord enamel': ('275458', .37, .34),
    'Folded rib enamel': ('387277', .38, .32),
    'Knuckle rail': ('203F43', .38, .39),
    'Satin aluminum': ('A4B0AF', .66, .41),
    'Brushed liner': ('8C9696', .56, .50),
    'Zinc hardware': ('C5CCCA', .65, .31),
    'Galvanized gunmetal': ('505C5D', .49, .48),
    'Amber enamel': ('F0AD35', .26, .37),
    'Mechanism ochre': ('C98325', .39, .38),
    'Chassis graphite': ('303B3B', .41, .44),
    'Weather seal': ('202B2A', .03, .82),
    'Canvas': ('455756', .02, .95),
    'Ivory lettering': ('F1E9D2', .1, .46),
    'Aggregate': ('846648', .0, .94),
}

def unit(v):
    n=np.linalg.norm(v)
    if n < 1e-9:
        raise ValueError('zero-length geometry vector')
    return v/n

def color(name):
    srgb=np.array([int(PALETTE[name][0][i:i+2],16)/255. for i in (0,2,4)])
    return np.where(srgb <= .04045, srgb/12.92, ((srgb+.055)/1.055)**2.4)

class Geometry:
    def __init__(self):
        self.batches=defaultdict(lambda:[[],[],[]])
    def face(self, pts, mat, out=None):
        pts=np.asarray(pts,dtype=float)
        n=unit(np.cross(pts[1]-pts[0],pts[2]-pts[0]))
        if out is not None and np.dot(n,out)<0:
            pts=pts[::-1]
            n=-n
        pos,nrm,idx=self.batches[mat]
        start=len(pos);pos.extend(pts);nrm.extend([n]*len(pts))
        for i in range(1,len(pts)-1):
            idx.extend((start,start+i,start+i+1))
    def box(self, pos, siz, mat, axes=AXES):
        c=np.asarray(pos); v=np.asarray(axes)*(.5*np.asarray(siz)[:,None])
        for i,j,k in ((0,1,2),(1,2,0),(2,0,1)):
            for s in (-1,1):
                p=c+s*v[i]
                self.face([p-v[j]-v[k],p+v[j]-v[k],p+v[j]+v[k],p-v[j]+v[k]],mat,s*v[i])
    def beam(self, a,b,w,d,mat,guide=(1,0,0)):
        a,b=np.asarray(a),np.asarray(b)
        v=b-a; y=unit(v)
        g=np.asarray(guide) if abs(np.dot(y,guide))<.975 else np.array((0,1,0))
        x=unit(g-np.dot(g,y)*y);z=np.cross(x,y)
        self.box((a+b)/2,(w,np.linalg.norm(v),d),mat,(x,y,z))
    def cylinder(self,a,b,r,mat,n=12):
        a,b=np.asarray(a),np.asarray(b); axis=unit(b-a)
        ref=AXES[np.argmin(abs(axis))]
        u,v=unit(np.cross(axis,ref)),None
        v=np.cross(axis,u)
        ring=[r*(math.cos(i*math.tau/n)*u+math.sin(i*math.tau/n)*v) for i in range(n)]
        self.face(a+np.array(ring),mat,-axis);self.face(b+np.array(ring),mat,axis)
        for i in range(n):
            j=(i+1)%n
            self.face([a+ring[i],a+ring[j],b+ring[j],b+ring[i]],mat,ring[i]+ring[j])
    def bolt(self,p,normal,r=.012):
        v=np.array(normal)
        self.cylinder(p,np.array(p)+.008*v,r,'Zinc hardware',6)

def ring(xhalf,y,lo,hi):
    return np.array([[-xhalf,y,lo],[xhalf,y,lo],[xhalf,y,hi],[-xhalf,y,hi]])

def make_bin(g):
    # Each section has an inward-facing wear liner and separately folded outer steel.
    inner=[ring(*r) for r in RINGS]
    outer=[ring(x+.035,y,lo-.048,hi+.048) for x,y,lo,hi in RINGS]
    outward=((0,0,-1),(1,0,0),(0,0,1),(-1,0,0))
    for k in range(3):
        for i,out in enumerate(outward):
            j=(i+1)%4
            for shell,normal,mat in [(inner,-np.array(out),'Brushed liner'),
                                     (outer,out,'Deep fjord enamel' if k==2 else 'Satin aluminum')]:
                g.face((shell[k][i],shell[k][j],shell[k+1][j],shell[k+1][i]),mat, normal)
    for i in range(4):
        j=(i+1)%4
        g.face([inner[0][j],inner[0][i],outer[0][i],outer[0][j]],'Galvanized gunmetal',(0,-1,0))
        g.face([inner[-1][i],inner[-1][j],outer[-1][j],outer[-1][i]],'Zinc hardware',(0,1,0))

    for side in (-1,1):
        def flank(y,z,offs=0):
            # Exterior of upper panel.
            x=1.215+(y-2.28)*(.05/1.17)
            return np.array((side*(x+offs),y,z))
        for y,depth,height,mat in [(2.29,.105,.102,'Knuckle rail'),(2.38,.034,.034,'Amber enamel'),
                                    (3.43,.106,.10,'Satin aluminum')]:
            g.box(flank(y,.1,.015),(depth,height,10.21),mat)
        # Stamped hat-section posts with folded flanges, rolled corners and rivets.
        for z in np.linspace(-4.91,5.11,18):
            profile=[(-.098,.002),(-.065,.002),(-.048,.049),(.048,.049),(.065,.002),(.098,.002)]
            for (u,p),(v,q) in zip(profile,profile[1:]):
                g.face([flank(2.344,z+u,p),flank(2.344,z+v,q),flank(3.402,z+v,q),flank(3.402,z+u,p)],'Folded rib enamel',(side,0,0))
            for y in (2.44,2.86,3.32):
                for dz in (-.081,.081):
                    g.bolt(flank(y,z+dz,.005),(side,0,0),.011)
        # Diagonal wear-line ribs follow the slope of the lower body.
        for f in (.08,.27,.50,.73,.92):
            pts=[]
            for x,y,lo,hi in RINGS[:3]:
                pts.append((side*(x+.039),y,lo+(hi-lo)*f))
            for a,b in zip(pts,pts[1:]):
                g.beam(a,b,.045,.052,'Galvanized gunmetal',(0,0,1))
        for k,z in enumerate((-4.92,5.10)):
            g.box(flank(2.872,z,.018),(.09,1.15,.115),'Knuckle rail')
        # Rails bridge the middle of the frame, leaving the hopper outlet unobstructed.
        for y,depth,height in [(1.48,.102,.043),(1.59,.044,.184),(1.705,.102,.045)]:
            g.box((side*1.145,y,.10),(depth,height,9.98),'Chassis graphite')
        for za,zb in ((-4.75,-4.35),(-3.39,-3.7),(-2.15,-1.68),(2.0,2.42),(3.12,3.6),(4.26,4.7)):
            g.beam((side*1.145,1.73,za),(side*1.198,2.26,zb),.068,.070,'Knuckle rail')
        # Front landing-leg cross support straps.
        g.beam((side*.705,.804,2.17),(side*1.145,1.50,2.17),.093,.094,'Chassis graphite')
        # Rubber-lined front and back saddles at the upper hopper bulkheads.
        for z in (-4.86,5.03):
            g.beam((side*1.12,1.64,z),(side*1.206,2.26,z),.12,.16,'Knuckle rail')
        side_mark(g,side)
    for z in (-5.01,5.21):
        g.box((0,3.435,z),(2.57,.095,.086),'Satin aluminum')
        g.box((0,2.286,z),(2.49,.098,.088),'Knuckle rail')
        for x in (-.91,-.47,0,.47,.91):
            g.box((x,2.86,z),(.066,1.10,.068),'Folded rib enamel')
    # Arched tarp bows and a stowed canvas roll with band clamps and front crank.
    for z in (-3.68,-1.75,.17,2.09,4.01):
        arch=[(x,3.46+.111*(1-(x/1.23)**2),z) for x in np.linspace(-1.23,1.23,9)]
        for a,b in zip(arch,arch[1:]):
            g.cylinder(a,b,.018,'Zinc hardware',8)
        for s in (-1,1):
            g.box((s*1.20,3.45,z),(.09,.06,.10),'Galvanized gunmetal')
    g.cylinder((1.226,3.511,-4.94),(1.226,3.511,5.15),.069,'Canvas',18)
    for z in (-4.89,-2.81,-.94,1.26,3.20,5.06):
        g.cylinder((1.226,3.511,z-.014),(1.226,3.511,z+.014),.073,'Galvanized gunmetal',18)
    # Rear service ladder, curled handrails and anti-slip rungs.
    for x in (.56,.94):
        pts=[(x,1.57,-5.25),(x,3.54,-5.25),(x,3.62,-5.22),(x,3.65,-5.15),(x,3.65,-5.04),(x,3.60,-5.00),(x,3.48,-5.00)]
        for a,b in zip(pts,pts[1:]): g.cylinder(a,b,.023,'Zinc hardware')
        for y in (1.73,2.38,3.21):
            g.beam((x,y,-5.25),(x,y,-4.99),.047,.046,'Galvanized gunmetal')
    for y in np.arange(1.63,3.50,.265):
        g.beam((.56,y,-5.25),(.94,y,-5.25),.045,.033,'Satin aluminum',(0,0,1))
    # Compact forward service catwalk and guard: each punched slot is open.
    for s in (-1,1):
        g.beam((s*.74,1.57,5.21),(s*.74,1.83,5.63),.066,.068,'Chassis graphite')
    for x in np.linspace(-.80,.80,25):
        g.box((x,1.86,5.48),(.025,.04,.49),'Satin aluminum')
    for z in (5.24,5.73):g.box((0,1.84,z),(1.68,.055,.045),'Chassis graphite')
    for s in (-1,1):
        for z in (5.28,5.71):
            g.cylinder((s*.81,1.84,z),(s*.81,2.53,z),.022,'Zinc hardware')
        g.cylinder((s*.81,2.53,5.28),(s*.81,2.53,5.71),.027,'Zinc hardware')
        g.cylinder((s*.81,2.22,5.28),(s*.81,2.22,5.71),.018,'Zinc hardware')
    g.cylinder((1.226,3.511,5.15),(1.226,3.511,5.29),.041,'Zinc hardware')
    g.beam((1.226,3.511,5.29),(.72,2.44,5.32),.032,.034,'Zinc hardware')
    g.cylinder((.72,2.44,5.32),(.72,2.44,5.46),.031,'Weather seal')

# A small original fabrication plate; wide enough to bridge two posts.
GLYPHS={
'Q': [[(.2,0),(.05,.15),(.05,.80),(.25,1),(.8,1),(.95,.85),(.95,.22),(.74,0),(.2,0)],[(.58,.27),(.99,-.12)]],
'U': [[(.05,1),(.05,.19),(.24,0),(.78,0),(.95,.19),(.95,1)]],
'A': [[(0,0),(.38,1),(.62,1),(1,0)],[(.18,.40),(.82,.40)]],
'R': [[(.08,0),(.08,1),(.77,1),(.93,.85),(.93,.62),(.76,.48),(.08,.48)],[(.53,.48),(.96,0)]],
'Y': [[(0,1),(.50,.48),(1,1)],[(.5,.48),(.5,0)]],
}
def side_mark(g,s):
    center=-.25
    pos=lambda horizontal,y,off: np.array((s*(1.215+(y-2.28)*(.05/1.17)+off),y,center-s*horizontal))
    points=[(-1.0,2.65),(.90,2.65),(1.0,2.77),(1.0,3.04),(-.9,3.04),(-1.,2.94)]
    # Double-sided beveled rim, enamel face and four fasteners.
    for t,mat,size in ((.056,'Galvanized gunmetal',1.),(.058,'Knuckle rail',.968)):
        g.face([pos(z*size,2.85+(h-2.85)*size,t) for z,h in points],mat,(s,0,0))
    for z,h in ((-.92,2.73),(-.84,2.99),(.92,2.94),(.83,2.70)):g.bolt(pos(z,h,.060),(s,0,0),.014)
    for n in range(3):
        offset=-.84+n*.076
        g.face([pos(offset,2.74,.060),pos(offset+.050,2.74,.060),pos(offset+.17,2.945,.060),pos(offset+.12,2.945,.060)],'Amber enamel',(s,0,0))
    x=-.49
    for letter in 'QUARRY':
        for stroke in GLYPHS[letter]:
            for a,b in zip(stroke,stroke[1:]):
                a=np.asarray((x+a[0]*.148,2.762+a[1]*.175));b=np.asarray((x+b[0]*.148,2.762+b[1]*.175))
                dx=unit(b-a);v=np.array((-dx[1],dx[0]))*.011
                g.face([pos(*(a-v),.061),pos(*(a+v),.061),pos(*(b+v),.061),pos(*(b-v),.061)],'Ivory lettering',(s,0,0))
        x+=.192

def make_discharge(g, gate):
    # Gate carriage is open below the mouth. The rail cheeks continue forward
    # far enough to carry the open door. Nothing spans the discharge rectangle.
    for s in (-1,1):
        x=s*.607
        for y,w,h in ((.712,.133,.034),(.765,.042,.074),(.827,.127,.050)):
            g.box((x,y,1.0),(w,h,2.56),'Galvanized gunmetal')
        for z in (-.218,.05,.39,.73,1.07,1.41,1.75,2.10):
            g.cylinder((s*.615,.755,z),(s*.678,.755,z),.044,'Zinc hardware',12)
            g.cylinder((s*.674,.755,z),(s*.686,.755,z),.024,'Chassis graphite',6)
        for z in (-.163,.979):
            g.box((s*.55,.824,z),(.156,.054,.125),'Satin aluminum')
            g.bolt((s*.55,.854,z),(0,1,0),.019)
        # Fixed cylinders sit behind the mouth, inboard of the wheels. Outboard
        # piston rods extend on opening. The external cranks link them to the
        # blade below its guide channels, clear of the throat at every position.
        x=s*.733
        g.cylinder((x,.902,-1.86),(x,.902,-.32),.061,'Chassis graphite',16)
        for z in (-1.84,-1.67,-.52,-.34):
            g.cylinder((x,.902,z-.019),(x,.902,z+.019),.071,'Galvanized gunmetal',14)
        for z in (-1.67,-.52):
            g.beam((x,.956,z),(s*1.145,1.50,z),.058,.061,'Chassis graphite')
        for z in (-1.80,-.39):
            g.cylinder((x,.963,z),(x,1.005,z),.022,'Mechanism ochre',8)
        gate.cylinder((x,.142,-2.19),(x,.142,-.54),.028,'Zinc hardware',14)
        gate.box((x,.118,-.54),(.084,.115,.081),'Mechanism ochre')
        gate.cylinder((x-.049,.142,-.54),(x+.049,.142,-.54),.023,'Zinc hardware',10)
        gate.box((x,.009,-.54),(.055,.184,.062),'Mechanism ochre')
        gate.box((s*.486,-.061,-.54),(.058,.104,.067),'Mechanism ochre')
        for z in (-.48,-.21,.08,.35,.49):
            gate.bolt((s*.506,-.021,z),(0,-1,0),.015)
    for z in (-.174,.994):
        g.box((0,.826,z),(1.16,.061,.077),'Galvanized gunmetal')
        for x in (-.45,-.25,0,.25,.45):
            g.bolt((x,.859,z),(0,1,0))
    g.box((0,.771,2.291),(1.28,.117,.055),'Galvanized gunmetal')
    gate.box((0,-.099,-.54),(1.515,.035,.055),'Mechanism ochre')
    gate.box((0,0,0),(1.12,.041,1.14),'Mechanism ochre')
    gate.box((0,-.014,-.552),(1.127,.041,.041),'Zinc hardware')
    for z in (-.31,.26):
        gate.box((0,-.03,z),(.92,.025,.041),'Galvanized gunmetal')
    # Air lines are clipped to the passenger-side rail and route above both barrels.
    for i in range(2):
        pts=[(.733+i*.024,1.003,-1.80),(.785+i*.024,1.07,-1.83),(.96+i*.022,1.20,-1.85),
             (1.07+i*.016,1.36,-1.87),(1.09+i*.016,1.49,-1.90),(1.10+i*.016,1.49,2.81)]
        for a,b in zip(pts,pts[1:]):g.cylinder(a,b,.014,'Weather seal',8)
    g.box((1.12,1.60,2.81),(.105,.22,.34),'Galvanized gunmetal')
    g.box((1.181,1.60,2.81),(.022,.16,.255),'Chassis graphite')
    for z in (2.759,2.862):
        g.cylinder((1.189,1.605,z),(1.214,1.605,z),.024,'Mechanism ochre',10)

def make_cargo(g):
    nx,nz=9,29
    grid=np.empty((nx,nz,3))
    for i,x in enumerate(np.linspace(-1.225,1.225,nx)):
        for j,z in enumerate(np.linspace(-5.06,5.06,nz)):
            fade=max(0,1-(x/1.225)**2)*max(0,1-(z/5.06)**4)
            grid[i,j]=[x,fade*(.078+.019*math.cos(2*z+.6*x)+.008*math.sin(4.7*z-2*x)),z]
    for i in range(nx-1):
        for j in range(nz-1):
            a,b,c,d=grid[i,j],grid[i+1,j],grid[i+1,j+1],grid[i,j+1]
            g.face([a,b,c],'Aggregate',(0,1,0));g.face([a,c,d],'Aggregate',(0,1,0))

DTYPES={5120:'i1',5121:'u1',5122:'<i2',5123:'<u2',5125:'<u4',5126:'<f4'}
DIMS={'SCALAR':1,'VEC2':2,'VEC3':3,'VEC4':4}

class GLB:
    def __init__(self,path):
        raw=Path(path).read_bytes()
        length=struct.unpack_from('<I',raw,12)[0]
        self.doc=json.loads(raw[20:20+length])
        self.bin=bytearray(raw[28+length:])
        self.materials={}
    def arr(self,index):
        a=self.doc['accessors'][index];v=self.doc['bufferViews'][a['bufferView']]
        dtype=np.dtype(DTYPES[a['componentType']])
        width=DIMS[a['type']]
        return np.ndarray((a['count'],width),dtype,buffer=self.bin,
                          offset=v.get('byteOffset',0)+a.get('byteOffset',0),
                          strides=(v.get('byteStride',dtype.itemsize*width),dtype.itemsize)).copy()
    def accessor(self,vec,component,kind,target,normalized=False,bounds=False):
        d=self.doc
        data=np.ascontiguousarray(vec,dtype=DTYPES[component])
        self.bin.extend(bytes((-len(self.bin))%4))
        start=len(self.bin);self.bin.extend(data.tobytes())
        vi=len(d['bufferViews'])
        d['bufferViews'].append(dict(buffer=0,byteOffset=start,byteLength=data.nbytes,target=target))
        a=dict(bufferView=vi,componentType=component,type=kind,count=len(data))
        if normalized:a['normalized']=True
        if bounds:a.update(min=data.min(axis=0).tolist(),max=data.max(axis=0).tolist())
        d['accessors'].append(a);return len(d['accessors'])-1
    def primitive(self,mat,positions,normals,indices,colors=None,uv=None):
        if isinstance(mat,str):
            if mat not in self.materials:
                _,metal,rough=PALETTE[mat]
                self.materials[mat]=len(self.doc['materials'])
                self.doc['materials'].append(dict(name=mat,pbrMetallicRoughness=dict(
                    baseColorFactor=[1,1,1,1],metallicFactor=metal,roughnessFactor=rough)))
            if colors is None:colors=np.tile(np.r_[color(mat),1.],(len(positions),1))
            mat=self.materials[mat]
        attrs={'POSITION':self.accessor(positions,5126,'VEC3',34962,bounds=True),
               'NORMAL':self.accessor(normals,5126,'VEC3',34962),
               'COLOR_0':self.accessor(np.rint(np.clip(colors,0,1)*65535),5123,'VEC4',34962,True)}
        if uv is not None:attrs['TEXCOORD_0']=self.accessor(uv,5126,'VEC2',34962)
        return dict(attributes=attrs,indices=self.accessor(indices,5123 if len(positions)<=65535 else 5125,'SCALAR',34963),material=mat)
    def prims(self,geometry):
        return [self.primitive(mat,*batch) for mat,batch in geometry.batches.items()]
    def mesh(self,name,prims):
        self.doc['meshes'].append(dict(name=name,primitives=prims))
        return len(self.doc['meshes'])-1
    def save(self,path):
        # Drop all untouched donor bin, cargo and actuator data. Copy only resources
        # referenced by the new node tree and its primitives into the finished GLB.
        d=self.doc
        mesh_ids=sorted({n['mesh'] for n in d['nodes'] if 'mesh' in n})
        d['meshes']=[d['meshes'][i] for i in mesh_ids]
        for n in d['nodes']:
            if 'mesh' in n:n['mesh']=mesh_ids.index(n['mesh'])
        prims=[p for m in d['meshes'] for p in m['primitives']]
        mat_ids=sorted({p['material'] for p in prims});d['materials']=[d['materials'][i] for i in mat_ids]
        accessor_ids=sorted({i for p in prims for i in [*p['attributes'].values(),p['indices']]})
        d['accessors']=[d['accessors'][i] for i in accessor_ids]
        for p in prims:
            p['indices']=accessor_ids.index(p['indices']);p['material']=mat_ids.index(p['material'])
            p['attributes']={k:accessor_ids.index(vi) for k,vi in p['attributes'].items()}
        views=sorted({a['bufferView'] for a in d['accessors']})
        for a in d['accessors']:a['bufferView']=views.index(a['bufferView'])
        d['bufferViews']=[d['bufferViews'][i] for i in views]
        binary=bytearray()
        for v in d['bufferViews']:
            off=v.get('byteOffset',0);sz=v['byteLength'];v['byteOffset']=len(binary)
            binary.extend(self.bin[off:off+sz]);binary.extend(bytes((-len(binary))%4))
        d['buffers']=[dict(byteLength=len(binary))]
        raw=json.dumps(d,separators=(',',':')).encode();raw+=b' '*((-len(raw))%4)
        Path(path).write_bytes(struct.pack('<4sIIII',b'glTF',2,28+len(raw)+len(binary),len(raw),0x4e4f534a)+raw+
                               struct.pack('<II',len(binary),0x004e4942)+binary)

def clip_half(poly,ax,edge,sign):
    inside=lambda q:(q[ax]-edge)*sign>=0
    res=[]
    for a,b in zip(poly,poly[1:]+poly[:1]):
        ia,ib=inside(a),inside(b)
        if ia!=ib:
            t=(edge-a[ax])/(b[ax]-a[ax])
            res.append(a+t*(b-a))
        if ib:res.append(b)
    return res

def clear_shaft(glb,p):
    # Subtract a central volume from donor chassis triangles, retaining lamps,
    # hitches and high-detail outer components. Clipping interpolates all attributes.
    lo=np.array((-.94,.55,-3.12));hi=np.array((.94,1.70,3.35))
    attrs=p['attributes'];pos=glb.arr(attrs['POSITION']);idx=glb.arr(p['indices']).reshape(-1,3)
    tris=pos[idx];touch=np.all(tris.max(axis=1)>lo,axis=1)&np.all(tris.min(axis=1)<hi,axis=1)
    # The loader shaft ends well ahead of the bogie. Preserve the complete
    # factory tubes (including their top faces) through the three wheel pairs.
    # Filtering only the tube triangles keeps the nearby hopper liner clear.
    if glb.doc['materials'][p['material']]['name']=='Steel liner':
        axle_height=(tris[:,:,1].min(1)>=.43)&(tris[:,:,1].max(1)<=.59)
        for z in (-1.493,-2.772,-4.039):
            axle_tube=axle_height & np.all(np.abs(tris[:,:,2]-z)<.080,axis=1)
            touch &= ~axle_tube
    if not touch.any():return p
    normal=glb.arr(attrs['NORMAL'])
    ca=glb.doc['accessors'][attrs['COLOR_0']]
    colors=glb.arr(attrs['COLOR_0']).astype(float)
    if ca.get('normalized'):colors/=np.iinfo(DTYPES[ca['componentType']]).max
    uv=glb.arr(attrs['TEXCOORD_0']) if 'TEXCOORD_0' in attrs else np.empty((len(pos),0))
    rows=np.column_stack((pos,normal,colors,uv))
    additions=[];indexes=list(idx[~touch].ravel())
    for ids in idx[touch]:
        poly=list(rows[ids])
        if np.all((rows[ids,:3]>=lo)&(rows[ids,:3]<=hi)):continue
        for axis in range(3):
            for edge,sgn in ((lo[axis],1),(hi[axis],-1)):
                if not poly:break
                outside=clip_half(poly,axis,edge,-sgn);poly=clip_half(poly,axis,edge,sgn)
                if len(outside)>=3:
                    base=len(rows)+len(additions);additions.extend(outside)
                    for j in range(1,len(outside)-1):
                        if np.linalg.norm(np.cross(outside[j][:3]-outside[0][:3],outside[j+1][:3]-outside[0][:3]))>1e-9:
                            indexes.extend((base,base+j,base+j+1))
    if not indexes:return None
    expanded=np.vstack([rows,additions]) if additions else rows
    used,indices=np.unique(indexes,return_inverse=True);v=expanded[used]
    norms=v[:,3:6];norms/=np.maximum(1e-8,np.linalg.norm(norms,axis=1)[:,None])
    return glb.primitive(p['material'],v[:,:3],norms,indices,v[:,6:10],v[:,10:] if uv.shape[1] else None)

def build(donor,output):
    glb=GLB(donor);d=glb.doc;nodes=d['nodes'];by_name={n['name']:n for n in nodes}
    static=Geometry();gate=Geometry();cargo=Geometry()
    make_bin(static);make_discharge(static,gate);make_cargo(cargo)
    add_fabrication(static,gate,RINGS)
    add_axle_mounts(static)
    platform=by_name['Platform_Trailer'];chassis=d['meshes'][platform['mesh']]
    # Skip legacy side-tip pivot brackets. The last two primitives mount the lamps.
    retained=[p for i,p in enumerate(chassis['primitives']) if i<11 or i>20]
    chassis['primitives']=[n for p in retained if (n:=clear_shaft(glb,p))]+glb.prims(static)
    chassis['name']='Quarry Hopper | welded hopper body and tridem chassis'
    # Preserve the stock rig and the exact native rear surface (including its frame).
    kept=[deepcopy(by_name[k]) for k in ('Red3_surface','Platform_Trailer_Landing_Leg','Platform_Trailer','Kingpin')]
    kept[2]['children']=[0,1]
    kept.extend(deepcopy(n) for n in nodes if n['name'].startswith('Platform_Trailer_Wheels_'))
    for wheel in (n for n in kept if n['name'].startswith('Platform_Trailer_Wheels_')):
        hub=Geometry()
        add_hub(hub,1 if wheel['translation'][0]>0 else -1)
        d['meshes'][wheel['mesh']]['primitives'].extend(glb.prims(hub))
    # Game requires a valid ramp submesh. Its tiny fallback sits inside the front rail.
    dormant=Geometry();dormant.box((0,0,0),(.002,.002,.002),'Chassis graphite')
    kept.append(dict(name='Platform_Trailer_Ramp_L',translation=[1.145,1.59,4.1],
                     mesh=glb.mesh('Hopper rig anchor',glb.prims(dormant))))
    kept.append(dict(name='Platform_Trailer_Ramp_R',translation=[0,3.315,.1],scale=[.0001,.0001,.0001],
                     mesh=glb.mesh('Load surface',glb.prims(cargo))))
    kept.append(dict(name='Hopper_Bottom_SlideGate',translation=GATE.tolist(),
                     mesh=glb.mesh('Slide gate | plate, scraper, bolts, cylinder rods',glb.prims(gate))))
    kept.append(dict(name='Quarry_Hopper',children=list(range(2,len(kept))),extras=dict(
        Units='metres',Forward='+Z',NativeModelPath='models/quarry-hopper.glb',
        GateClosed=GATE.tolist(),GateTravel=[0,0,1.22],BinInteriorRings=RINGS)))
    d['nodes']=kept;d['scenes']=[dict(name='Quarry Hopper',nodes=[len(kept)-1])]
    d['asset']['generator']='Quarry Hopper authoring tools'
    glb.save(output)

if __name__=='__main__':
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('donor',type=Path);parser.add_argument('output',type=Path)
    args=parser.parse_args();build(args.donor,args.output)
