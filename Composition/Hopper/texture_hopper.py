"""Bake the Quarry Hopper's original finish maps and wrap them onto the game model.
Usage: python3 texture_hopper.py geometry.glb textured.glb
Dependencies: NumPy, Pillow, SciPy. No external image files or downloads.
"""
import argparse
import io
import json
import math
import struct
from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw
from scipy.ndimage import gaussian_filter
from scipy.spatial import cKDTree
from build_hopper_model import GLB


def noise(rng, size, scale):
    """Seamless multiscale surface variation. Each texel samples the same repeating field."""
    source = rng.standard_normal(size).astype(np.float32)
    field = gaussian_filter(source, scale, mode='wrap')
    return field / max(.00001, float(np.std(field)))


def color_mix(rgb, target, mask):
    w = np.clip(mask, 0, 1)[..., None]
    return rgb * (1 - w) + np.array(target, dtype=np.float32) * w


def make_sheet(size, color, change):
    return np.array(color, dtype=np.float32)[None, None, :] + np.zeros((*size, 1)) + change[..., None]


def stroke_layer(size, rng, count, line):
    h,w = size
    image=Image.new('L', (w,h))
    draw=ImageDraw.Draw(image)
    for i in range(count):
        pts,width,alpha=line(i)
        draw.line([(round(x*w),round(y*h)) for x,y in pts],fill=round(alpha),width=max(1,round(width)))
    return np.asarray(image, dtype=np.float32)/255


def enamel():
    rng=np.random.default_rng(29051)
    h,w=512,2048; size=(h,w)
    yy,xx=np.mgrid[:h,:w]/np.array([h-1,w-1])[:,None,None]
    cloud=noise(rng,size,(35,85)); grain=noise(rng,size,.8)
    stroke=noise(rng,size,(55,3)); fine=noise(rng,size,(12,1.3))
    # Centres correspond to the 18 hat-section posts on the longitudinal sheets.
    centers=(np.linspace(-4.91,5.11,18)+4.97)/10.14
    d=np.min(np.abs(xx[0,:,None]-centers),axis=1)[None,:]
    seam=np.exp(-np.square(d/.0063))
    drip=np.minimum(1,np.maximum(0,stroke*.17+.17))*(seam*.77+.22)*(.55+.45*yy)
    dust=np.clip((yy-.66)*1.84+.12*cloud+.07*stroke,0,.72)
    variation=cloud*2.5+grain*1.15+fine*1.05+7*(1-yy)-9*seam
    rgb=make_sheet(size, [40,94,96], variation)
    rgb=color_mix(rgb,(133,132,111),dust*.49)
    rgb=color_mix(rgb,(53,57,49),drip*.68)
    # Small chips gather along the fold at the bottom and near panel fasteners.
    chips=((noise(rng,size,(1.15,3)) > 1.45) &
           ((yy > .97+.012*cloud) | ((d<.011)&(fine>1.12))))
    rgb=color_mix(rgb,(157,157,135),chips*.61)
    def scratch(i):
        x=rng.uniform(0,1); y=rng.uniform(.48,.99) if i%3 else rng.uniform(.04,.96)
        length=rng.uniform(.002,.023); rise=rng.uniform(-.022,.018)
        return ((x,y),(x+length*.53,y+rise*.25),(x+length,y+rise)),rng.uniform(.6,1.4),rng.uniform(42,134)
    scars=stroke_layer(size,rng,245,scratch)
    rgb=color_mix(rgb,(166,169,149),scars*.83)
    rough=np.clip(.35+cloud*.025+grain*.02+drip*.20+dust*.25+chips*.08,.25,.72)
    metal=np.clip(.05+chips*.59+scars*.32,0,.7)
    return rgb,rough,metal


def liner():
    rng=np.random.default_rng(11021); size=(768,1536)
    h,w=size; yy,xx=np.mgrid[:h,:w]/np.array([h-1,w-1])[:,None,None]
    cloud=noise(rng,size,(30,54));ground=noise(rng,size,(16,1.3)); grain=noise(rng,size,.6)
    # The loaded aggregate burnishes the steel along overlapping paths to the outlet.
    axis=(xx-.50)*(1.+.65*yy)
    polished=np.clip(.71*(1-np.abs(axis))+.21*np.cos(axis*29+1.4*yy)+.09*cloud,0,1)
    stain=np.clip((1-polished)*.47+.29*(1-yy)**5+.073*cloud,0,.6)
    rgb=make_sheet(size,(146,153,151),3*cloud+3.8*ground+grain*1.8+14*polished)
    rgb=color_mix(rgb,(99,91,72),stain*.78)
    def scratch(i):
        x=rng.uniform(-.06,1.06);y=rng.uniform(-.12,1.04)
        fall=rng.uniform(.018,.28) if i%5 else rng.uniform(.11,.5)
        slope=(.50-x)*rng.uniform(.38,.74)+rng.uniform(-.055,.055)
        return ((x,y),(x+slope*fall*.43,y+fall*.46),(x+slope*fall,y+fall)),rng.choice([.7,1,1,1.6,2.2]),rng.uniform(45,185)
    scars=stroke_layer(size,rng,1550,scratch)
    rgb=color_mix(rgb,(211,213,206),scars*.82)
    dark=np.roll(scars,1,axis=1)
    rgb=color_mix(rgb,(78,84,82),np.maximum(0,dark-scars)*.55)
    rough=np.clip(.46+.12*stain-.14*polished-.19*scars+.03*ground,.19,.7)
    return rgb,rough,np.clip(.79-.20*stain+.07*scars,0,1)


def zinc():
    rng=np.random.default_rng(838);size=(512,512)
    h,w=size; yy,xx=np.mgrid[:h,:w]
    # Hot-dip zinc crystals form angular facets; each has a different brush direction.
    seeds=rng.uniform([0,0],[h,w],(530,2))
    dist,idx=cKDTree(seeds,boxsize=(h,w)).query(np.column_stack((yy.ravel(),xx.ravel())),k=2)
    nearest=idx[:,0].reshape(size); facet=rng.normal(0,1,len(seeds))[nearest]
    angle=rng.random(len(seeds))[nearest]*math.pi
    brushed=np.sin((xx*np.cos(angle)+yy*np.sin(angle))*.42)
    border=(dist[:,1]-dist[:,0]).reshape(size)
    surface=5.4*facet+2.25*brushed+2.0*noise(rng,size,(.7,4)) + 6*np.exp(-border/1.3)
    rgb=make_sheet(size,(158,168,166),surface+noise(rng,size,25)*2.5)
    return rgb,np.clip(.42-.045*facet+.018*brushed,.25,.63),np.full(size,.8)


def gate():
    rng=np.random.default_rng(20268);size=(512,512)
    h,w=size; yy,xx=np.mgrid[:h,:w]/np.array([h-1,w-1])[:,None,None]
    field=noise(rng,size,(22,17));grain=noise(rng,size,(1.4,1.2));long=noise(rng,size,(38,1.2))
    dist=np.minimum(xx,1-xx)
    # Must follow the two shoes which support the sliding plate, and the leading blade.
    shoe=np.clip(1-np.abs(dist-.064)/.041,0,1)**.75
    edge=np.minimum(np.minimum(yy,1-yy),dist)
    worn=np.clip(shoe*(.72+.24*long)+np.clip(.025-edge,0,.025)*29+field*.055,0,1)
    rgb=make_sheet(size,(202,133,43),field*4+grain*1.7)
    rgb=color_mix(rgb,(157,152,132),worn*.80)
    def scratch(i):
        x=rng.uniform(.018,.98); y=rng.uniform(-.16,1.06)
        drift=rng.uniform(-.014,.014); length=rng.uniform(.03,.39)
        return ((x,y),(x+drift*.5,y+length*.6),(x+drift,y+length)),1,rng.uniform(30,140)
    scars=stroke_layer(size,rng,270,scratch)
    rgb=color_mix(rgb,(185,176,145),scars*.64)
    return rgb,np.clip(.48+.035*field-.17*worn-.09*scars,.20,.65),np.clip(.11+.53*worn+.22*scars,0,.85)


def tire():
    rng=np.random.default_rng(772);size=(512,512)
    yy,xx=np.mgrid[:512,:512]/511
    dx,dy=(xx-.5)*2,(yy-.5)*2
    radius=np.hypot(dx,dy); theta=np.arctan2(dy,dx)
    field=noise(rng,size,21); grain=noise(rng,size,.75)
    # Sidewall bead ring, molded outline bands, angled riblets in the shoulder.
    tracks=sum(np.exp(-((radius-r)/.0048)**2) for r in (.52,.535,.57,.88,.90,.924))
    shoulder=((radius>.927)&(radius<.981))*np.maximum(0,np.cos(theta*118+(radius-.93)*28))**8
    band=((radius>.68)&(radius<.817))
    stria=np.sin(theta*335+radius*80)*band*.64
    wear=np.clip((radius-.81)*3.25 + .12*field,0,.66)
    rgb=make_sheet(size,(34,38,37),field*1.25+grain*1.3+tracks*7.4-shoulder*8.1+stria)
    rgb=color_mix(rgb,(82,77,66),wear*.57)
    height = tracks*.38 - shoulder*.32 + stria*.045 + grain*.024
    return rgb,np.clip(.72+grain*.017+wear*.12-.12*tracks+.08*shoulder,.5,.96),np.full(size,.015),height


def tread():
    rng=np.random.default_rng(1938);size=(256,1024)
    yy,xx=np.mgrid[:256,:1024]/np.array([256,1024])[:,None,None]
    # Four shoulder channels along the circumference, with staggered lug sipes
    # slanting toward the centreline. Both axes repeat at the tire seam.
    ribs=np.zeros(size); flank=np.abs(yy-.5)*2
    for centre in (.10,.29,.50,.71,.90):
        zig=.010*np.cos(xx*math.tau*22+centre*9)
        ribs=np.maximum(ribs,np.exp(-((yy-centre-zig)/.014)**4))
    phase=(xx*44+1.3*flank+.22*(yy>.5))%1
    cuts=np.exp(-((phase-.5)/.078)**4)*np.clip(flank+.24,0,1)
    grooves=np.maximum(ribs,cuts)
    dust=noise(rng,size,15)*1.8
    rgb=make_sheet(size,(56,58,54),2*noise(rng,size,.8)+dust-19*grooves)
    height=gaussian_filter(-grooves*.88+noise(rng,size,.8)*.035,.7,mode='wrap')
    return rgb,np.clip(.79+.14*grooves,.70,.96),np.full(size,.01),height


def weave():
    rng=np.random.default_rng(211);size=(256,256)
    yy,xx=np.mgrid[:256,:256]
    horizontal=np.cos(yy*math.tau/4); vertical=np.cos(xx*math.tau/4)
    shuttle=np.where((xx//4+yy//4)%2,horizontal,vertical)
    field=noise(rng,size,16)
    rgb=make_sheet(size,(68,85,81),shuttle*5.2+field*3.0+noise(rng,size,.8)*1.9)
    return rgb,np.clip(.9-.06*shuttle,0,1),np.zeros(size)


def aggregate():
    rng=np.random.default_rng(33777);size=(512,512)
    yy,xx=np.mgrid[:512,:512]
    seeds=rng.uniform(0,512,(4800,2))
    dist,idx=cKDTree(seeds,boxsize=512).query(np.column_stack((yy.ravel(),xx.ravel())),k=2)
    near=idx[:,0].reshape(size);border=(dist[:,1]-dist[:,0]).reshape(size)
    edge=np.exp(-border/.75);chip=rng.normal(0,8,len(seeds))[near]
    dust=noise(rng,size,13)*3
    rgb=make_sheet(size,(130,103,77),chip-20*edge+dust+noise(rng,size,.7)*4)
    height = gaussian_filter(chip*.030 - edge*.69, .69, mode="wrap")
    return rgb,np.clip(.93-.10*edge,.72,.97),np.zeros(size),height


# Each finish has its own physical projection. Reused metals receive a tint from
# their individual PBR factors. The dark lamp lenses retain their original GLB state.
FINISH = {
    'Deep fjord enamel':('enamel','panel',(1,1,1)),
    'Brushed liner':('liner','liner',(1,1,1)),
    'Satin aluminum':('zinc','metal',(1,1,1)),
    'Galvanized gunmetal':('zinc','metal',(.28,.31,.30)),
    'Zinc hardware':('zinc','metal',(1.20,1.20,1.19)),
    'Mechanism ochre':('gate','gate',(1,1,1)),
    'Tire rubber':('tire','tire',(1,1,1)),
    'Quarry tread compound':('tread','tread',(1,1,1)),
    'Canvas':('weave','cloth',(1,1,1)),
    'Aggregate':('aggregate','cargo',(1,1,1)),
}
GENERATORS={'enamel':enamel,'liner':liner,'zinc':zinc,'gate':gate,'tire':tire,'tread':tread,'weave':weave,'aggregate':aggregate}


def projection(kind, p, n):
    x,y,z=p.T
    if kind=='panel':
        side=np.abs(n[:,0]) > np.abs(n[:,2])
        along=np.where(n[:,0]>0,5.17-z,z+4.97)
        across=np.where(n[:,2]>0,x,-x)
        return np.column_stack((np.where(side,along/10.14,.29+(across+1.23)/10.14),(3.45-y)/1.17))
    if kind=='liner':
        side=np.abs(n[:,0])>np.abs(n[:,2])
        return np.column_stack((np.where(side,(z+4.97)/10.14,(x+1.23)/2.46),(3.45-y)/2.65))
    if kind=='gate':
        return np.column_stack(((x+.56)/1.12,(.57-z)/1.14))
    if kind=='tire':
        return np.column_stack((.5+z/1.045,.5-y/1.045))
    if kind=='cargo':
        return np.column_stack((z/.64,x/.64))
    if kind=='cloth':
        return np.column_stack((z/.14,(y+x)/.14))
    # Dominant-axis box UVs orient galvanizing on each individual fabrication face.
    axis=np.abs(n).argmax(axis=1)
    scale=.85
    return np.column_stack((np.where(axis==0,z,x)/scale,np.where(axis==1,z,y)/scale))


def add_image(g, name, pixels, *, preserve_albedo=False):
    image=Image.fromarray(pixels.astype(np.uint8))
    if preserve_albedo:
        # Reconstruct the approved v0.1.1 finish pixels before encoding them
        # as PNG, which the 0.1.4.8 embedded glTF texture loader can decode.
        previous=io.BytesIO()
        image.save(previous,'JPEG',quality=91,subsampling=0,optimize=True)
        previous.seek(0)
        image=Image.open(previous).convert('RGB')
    out=io.BytesIO()
    image.save(out,'PNG',optimize=True)
    blob=out.getvalue()
    g.bin.extend(bytes(-len(g.bin)%4));offset=len(g.bin);g.bin.extend(blob)
    v=len(g.doc['bufferViews']);g.doc['bufferViews'].append(dict(buffer=0,byteOffset=offset,byteLength=len(blob)))
    i=len(g.doc['images']);g.doc['images'].append(dict(name=name,mimeType='image/png',bufferView=v))
    g.doc['textures'].append(dict(name=name,sampler=0,source=i))
    return len(g.doc['textures'])-1


def linear(srgb):
    return np.where(srgb <= .04045,srgb/12.92,((srgb+.055)/1.055)**2.4)


def srgb(lin):
    return np.where(lin<=.0031308,12.92*lin,1.055*lin**(1/2.4)-.055)


def add_finish(g,name,build):
    rgb,rough,metal,*relief=build()
    intended=linear(np.clip(rgb,0,255)/255)
    # Preserve a representative physical hue in vertices as a useful fallback if
    # a low-detail shader samples vertex color alone. Texture modulation accounts
    # for the tint exactly once in glTF's linear multiplication.
    tint=np.minimum(1,np.maximum(.055,np.percentile(intended.reshape(-1,3),99.92,axis=0)*1.08))
    albedo=np.uint8(np.rint(np.clip(srgb(np.minimum(1,intended/tint)),0,1)*255))
    channels=np.stack((np.ones(rough.shape),rough,metal),axis=-1)
    orm=np.rint(np.clip(channels,0,1)*255).astype(np.uint8)
    base_map=add_image(g,name+' base color',albedo,preserve_albedo=True)
    mr_map=add_image(g,name+' roughness-metallic',orm)
    normal_map=None
    if relief:
        height=relief[0]
        dx=(np.roll(height,-1,1)-np.roll(height,1,1))*.5
        dy=(np.roll(height,-1,0)-np.roll(height,1,0))*.5
        vectors=np.stack((-dx,-dy,np.ones_like(dx)),axis=-1)
        vectors/=np.linalg.norm(vectors,axis=-1,keepdims=True)
        normals=np.rint((vectors*.5+.5)*255)
        normal_map=add_image(g,name+' relief',normals)
    return base_map,mr_map,tint,normal_map


def split_running_surfaces(g):
    """Each wheel keeps its original rig node and surfaces; tread gets its own unwrap."""
    materials=g.doc['materials']
    tire_index=next(i for i,m in enumerate(materials) if m['name']=='Tire rubber')
    tread_index=len(materials)
    materials.append({'name':'Quarry tread compound','pbrMetallicRoughness':{}})
    wheel_meshes={n['mesh'] for n in g.doc['nodes'] if n.get('name','').startswith('Platform_Trailer_Wheels_')}
    # The chassis also uses the donor's tire material on suspension bushings.
    # Retain their molded rubber finish independently of the rolling wheel UVs.
    bushing_index=len(materials)
    materials.append(dict(materials[tire_index],name='Running gear rubber',
                          pbrMetallicRoughness=dict(materials[tire_index]['pbrMetallicRoughness'])))
    for i,mesh in enumerate(g.doc['meshes']):
        if i not in wheel_meshes:
            for prim in mesh['primitives']:
                if prim['material']==tire_index:prim['material']=bushing_index
    for i in wheel_meshes:
        mesh = g.doc['meshes'][i]
        result=[]
        for prim in mesh['primitives']:
            if materials[prim['material']]['name'] not in ('Tire rubber','Mudflap rubber'):
                result.append(prim);continue
            p=g.arr(prim['attributes']['POSITION'])
            inds=g.arr(prim['indices']).reshape(-1,3)
            a,b,c=p[inds].transpose(1,0,2)
            face=np.cross(b-a,c-a)
            tread=abs(face[:,0]) < .49*np.linalg.norm(face,axis=1)
            for mask,mat in ((~tread,tire_index),(tread,tread_index)):
                if mask.any():
                    part=dict(prim,material=mat,attributes=prim['attributes'].copy())
                    part['indices']=g.accessor(inds[mask].ravel(),5123 if len(p)<=65535 else 5125,'SCALAR',34963)
                    result.append(part)
        mesh['primitives']=result


def seam_uvs(g,prim,proj,p):
    """Share vertex attributes inside each UV island; duplicate only distinct UV corners."""
    inds=g.arr(prim['indices']).reshape(-1,3)
    tri=p[inds]
    a,b,c=tri.transpose(1,0,2)
    face=np.cross(b-a,c-a)
    axis=abs(face).argmax(axis=1)
    x,y,z=tri.transpose(2,0,1)
    if proj=='tread':
        u=np.arctan2(z,y)/(2*math.pi)%1.
        seam=np.ptp(u,axis=1)>.5
        u+=seam[:,None]*(u<.5)
        # Repeat across the two 220 mm tires sharing a hub axis.
        v=x/.22+.25
    elif proj=='gate':
        # The main plate is drawn in true blade coordinates. Edge lips and
        # clevis brackets receive unfolded projections along their own faces.
        u=np.where(axis[:,None]==0,z,x)/1.12+.5
        v=np.where(axis[:,None]==1,-z,-y)/1.14+.5
    elif proj=='cloth':
        # Uniform physical scale across rolled canvas and both of its end caps.
        u=np.where(axis[:,None]==2,x,z)/.14
        v=np.where(axis[:,None]==1,x,y)/.14
    else:
        raise ValueError(proj)
    # Some small molded lugs have tangential faces parallel to a cylindrical
    # UV plane. Give those end facets a physical box projection of their own.
    uv=np.stack((u,v),axis=-1)
    q1,q2=uv[:,1]-uv[:,0],uv[:,2]-uv[:,0]
    collapsed=abs(q1[:,0]*q2[:,1]-q1[:,1]*q2[:,0])<1.e-10
    if np.any(collapsed):
        ax=axis[collapsed,None]
        uv[collapsed,:,0]=np.where(ax==0,z[collapsed],x[collapsed])/.22+.5
        uv[collapsed,:,1]=np.where(ax==1,z[collapsed],y[collapsed])/.22+.5
    uv=uv.astype('<f4')
    corners=np.empty(inds.size,dtype=[('i','<u4'),('u','<f4'),('v','<f4')])
    corners['i']=inds.ravel();corners['u']=uv[:,:,0].ravel();corners['v']=uv[:,:,1].ravel()
    unique,new_indices=np.unique(corners,return_inverse=True)
    remap=unique['i']
    attributes=prim['attributes']
    for name in ('POSITION','NORMAL'):
        accessor=attributes[name]
        attributes[name]=g.accessor(g.arr(accessor)[remap],5126,'VEC3',34962,bounds=(name=='POSITION'))
    prim['indices']=g.accessor(new_indices,5123 if len(unique)<=65535 else 5125,'SCALAR',34963)
    return np.column_stack((unique['u'],unique['v']))


def tangent_frames(pos,normals,uv,indices):
    # Accumulate area-weighted triangle derivatives in vertex-local tangent space.
    tri=indices.reshape(-1,3)
    a,b,c=pos[tri].transpose((1,0,2))
    ta,tb,tc=uv[tri].transpose((1,0,2))
    e1,e2=b-a,c-a; q1,q2=tb-ta,tc-ta
    det=q1[:,0]*q2[:,1]-q1[:,1]*q2[:,0]
    area=np.linalg.norm(np.cross(e1,e2),axis=1)
    weight=np.divide(area,det,out=np.zeros_like(det),where=np.abs(det)>1.e-9)[:,None]
    t=(e1*q2[:,1,None]-e2*q1[:,1,None])*weight
    b=(e2*q1[:,0,None]-e1*q2[:,0,None])*weight
    tang=np.zeros_like(pos); bitang=np.zeros_like(pos)
    for vertex in tri.T:
        np.add.at(tang,vertex,t);np.add.at(bitang,vertex,b)
    tangent=tang-normals*(normals*tang).sum(axis=1,keepdims=True)
    degenerate=np.linalg.norm(tangent,axis=1)<1.e-7
    n=normals[degenerate]
    axis=np.eye(3)[np.argmin(abs(n),axis=1)]
    tangent[degenerate]=np.cross(axis,n)
    tangent/=np.maximum(1.e-12,np.linalg.norm(tangent,axis=1,keepdims=True))
    sign=np.where((np.cross(normals,tangent)*bitang).sum(axis=1)<0,-1.,1.)
    return np.column_stack((tangent,sign))


def write_glb(g,destination):
    d=g.doc
    prims=[prim for mesh in d['meshes'] for prim in mesh['primitives']]
    used=sorted({idx for prim in prims for idx in (prim['indices'],*prim['attributes'].values())})
    remap={old:new for new,old in enumerate(used)}
    d['accessors']=[d['accessors'][i] for i in used]
    for prim in prims:
        prim['indices']=remap[prim['indices']]
        prim['attributes']={key:remap[index] for key,index in prim['attributes'].items()}
    resources=[*d['accessors'],*d['images']]
    views=sorted({item['bufferView'] for item in resources})
    remap={old:new for new,old in enumerate(views)}
    for item in resources:item['bufferView']=remap[item['bufferView']]
    packed=bytearray()
    for old in views:
        view=d['bufferViews'][old];start=view.get('byteOffset',0)
        view['byteOffset']=len(packed)
        packed.extend(g.bin[start:start+view['byteLength']]);packed.extend(bytes(-len(packed)%4))
    d['bufferViews']=[d['bufferViews'][i] for i in views]
    g.bin=packed
    d['buffers'][0]['byteLength']=len(g.bin)
    raw=json.dumps(d,separators=(',',':')).encode()
    raw+=b' '*(-len(raw)%4)
    file=struct.pack('<4sIIII',b'glTF',2,28+len(raw)+len(g.bin),len(raw),0x4e4f534a)+raw+struct.pack('<II',len(g.bin),0x004e4942)+g.bin
    destination.write_bytes(file)


def finish(source,destination):
    g=GLB(source)
    assert not g.doc.get('images'), 'Expected the original vertex-painted game geometry'
    g.doc.update(images=[],textures=[],samplers=[dict(minFilter=9987,magFilter=9729,wrapS=10497,wrapT=10497)])
    maps={k:add_finish(g,k,f) for k,f in GENERATORS.items()}
    # White tint is folded into vertex values rather than assigning redundant
    # per-mesh textures. All three zinc finishes share one pooled texture pair.
    color_cache={}
    split_running_surfaces(g)
    for mesh in g.doc['meshes']:
        for prim in mesh['primitives']:
            mat=g.doc['materials'][prim['material']]; name=mat['name']
            if name not in FINISH:continue
            family,proj,material_tint=FINISH[name];albedo,mr,source_tint,normal_map=maps[family]
            attr=prim['attributes'];p=g.arr(attr['POSITION']);n=g.arr(attr['NORMAL'])
            if proj in ('gate','cloth','tread'):
                uv=seam_uvs(g,prim,proj,p)
                p=g.arr(attr['POSITION']);n=g.arr(attr['NORMAL'])
            else:
                uv=projection(proj,p,n)
            attr['TEXCOORD_0']=g.accessor(uv,5126,'VEC2',34962)
            if normal_map is not None:
                mat['normalTexture']={'index':normal_map,'scale':.76}
                frames=tangent_frames(p,n,uv,g.arr(prim['indices']))
                attr['TANGENT']=g.accessor(frames,5126,'VEC4',34962)
            tint=np.clip(source_tint*material_tint,0,1)
            rgb=tuple(np.rint(tint*65535).astype(int))+(65535,)
            cache=(len(p),rgb)
            if cache not in color_cache:
                color_cache[cache]=g.accessor(np.tile(rgb,(len(p),1)),5123,'VEC4',34962,True)
            attr['COLOR_0']=color_cache[cache]
            mat['pbrMetallicRoughness'].update(baseColorTexture={'index':albedo}, metallicRoughnessTexture={'index':mr},baseColorFactor=[1,1,1,1],metallicFactor=1,roughnessFactor=1)
    g.doc['asset']['generator']='Quarry Hopper fabrication and finish tools'
    write_glb(g,destination)


if __name__=='__main__':
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('geometry',type=Path);parser.add_argument('output',type=Path)
    args=parser.parse_args();finish(args.geometry,args.output)
