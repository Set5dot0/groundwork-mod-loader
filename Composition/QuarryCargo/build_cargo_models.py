"""Add the four Material Factory cargo surfaces to both game models.

Usage: python build_cargo_models.py hopper-source.glb side-source.glb hopper.glb side.glb
Maps are original, deterministic, embedded PNGs. Requires NumPy, SciPy and Pillow.
"""
import argparse
from copy import deepcopy
from pathlib import Path
import sys

import numpy as np

sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'Hopper'))
from build_hopper_model import GLB
from texture_hopper import tangent_frames, write_glb
from cargo_surfaces import build_maps, TILE_METRES


NODES = {
    'Dirt': 'Platform_Trailer_Ramp_R',
    'Gravel': 'Quarry_Cargo_Surface_04',
    'Rocks': 'Quarry_Cargo_Surface_05',
    'Coarse Rocks': 'Quarry_Cargo_Surface_06',
}


def map_surface(g, primitive):
    attrs=primitive['attributes']
    positions=g.arr(attrs['POSITION'])
    normals=g.arr(attrs['NORMAL'])
    faces=g.arr(primitive['indices']).reshape(-1,3)
    triangles=positions[faces]
    surface_normals=np.cross(triangles[:,1]-triangles[:,0],triangles[:,2]-triangles[:,0])
    axis=np.abs(surface_normals).argmax(axis=1)
    # Side Dump also renders the mound's steep faces while tipped. Use a separate
    # projected island at each change of plane to avoid stretching those walls.
    unique,index=np.unique(np.column_stack((faces.ravel(),axis.repeat(3))),axis=0,return_inverse=True)
    src,side=unique.T
    points=positions[src]
    nx,ny,nz=points.T
    u=np.where(side==0,nz,nx)/TILE_METRES
    v=np.where(side==1,-nz,-ny)/TILE_METRES
    uv=np.stack((u,v),axis=1)
    tangents=tangent_frames(points,normals[src],uv,index)
    primitive['attributes']={
        'POSITION':g.accessor(points,5126,'VEC3',34962,bounds=True),
        'NORMAL':g.accessor(normals[src],5126,'VEC3',34962),
        'TEXCOORD_0':g.accessor(uv,5126,'VEC2',34962),
        'TANGENT':g.accessor(tangents,5126,'VEC4',34962)}
    primitive['indices']=g.accessor(index,5123 if len(unique)<=65535 else 5125,'SCALAR',34963)


def texture(g,sampler,name,data,reuse):
    d=g.doc
    g.bin.extend(bytes(-len(g.bin)%4))
    view=dict(buffer=0,byteOffset=len(g.bin),byteLength=len(data))
    g.bin.extend(data)
    if reuse is None:
        view_idx=len(d['bufferViews']); d['bufferViews'].append(view)
        im_idx=len(d['images']); d['images'].append({})
        tex_idx=len(d['textures']); d['textures'].append(dict(sampler=sampler,source=im_idx))
    else:
        tex_idx=reuse; im_idx=d['textures'][tex_idx]['source']
        view_idx=d['images'][im_idx]['bufferView'];d['bufferViews'][view_idx]=view
        d['textures'][tex_idx]['sampler']=sampler
    d['images'][im_idx]=dict(name=name,mimeType='image/png',bufferView=view_idx)
    return dict(index=tex_idx)


def add_variant(g,sampler,name,images,mat_idx=None):
    d=g.doc
    slot=[None,None,None]
    if mat_idx is not None:
        old=d['materials'][mat_idx]
        pbr=old['pbrMetallicRoughness']
        for k,info in enumerate((pbr.get('baseColorTexture'),pbr.get('metallicRoughnessTexture'),old.get('normalTexture'))):
            if info: slot[k]=info['index']
    maps=[texture(g,sampler,'Factory '+name+' '+kind,data,old)
          for kind,data,old in zip(('color','occlusion roughness metallic','normal'),images,slot)]
    mat={'name':'Factory '+name,'pbrMetallicRoughness':{
        'baseColorTexture':maps[0],'metallicRoughnessTexture':maps[1],
        'metallicFactor':0,'roughnessFactor':1},
        'occlusionTexture':dict(**maps[1],strength=.63),
        'normalTexture':dict(**maps[2],scale=.87)}
    if mat_idx is None:
        mat_idx=len(d['materials']);d['materials'].append(mat)
    else: d['materials'][mat_idx]=mat
    return mat_idx


def apply(source,output,maps):
    g=GLB(source);d=g.doc
    if any(n.get('name')==NODES['Gravel'] for n in d['nodes']):
        raise ValueError('Expected the source trailer before adding Material Factory load surfaces')
    root=next(n for n in d['nodes'] if n.get('name')==NODES['Dirt'])
    root_idx=d['nodes'].index(root)
    parent,=[n for n in d['nodes'] if root_idx in n.get('children',())]
    orig=d['meshes'][root['mesh']]
    primitive,=orig['primitives']
    mat=primitive['material']
    assert sum(p['material']==mat for m in d['meshes'] for p in m['primitives'])==1
    map_surface(g,primitive)
    d.setdefault('images',[]);d.setdefault('textures',[]);d.setdefault('samplers',[])
    sampler=dict(magFilter=9729,minFilter=9987,wrapS=10497,wrapT=10497)
    if sampler not in d['samplers']:d['samplers'].append(sampler)
    sampler_idx=d['samplers'].index(sampler)
    for name,node_name in NODES.items():
        if name=='Dirt':
            orig['name']='Factory Dirt load'
            add_variant(g,sampler_idx,name,maps[name],mat)
        else:
            next_mat=add_variant(g,sampler_idx,name,maps[name])
            mesh=deepcopy(orig);mesh['name']='Factory '+name+' load'
            mesh['primitives'][0]['material']=next_mat
            node=deepcopy(root);node.update(name=node_name,mesh=len(d['meshes']))
            d['meshes'].append(mesh);parent['children'].append(len(d['nodes']));d['nodes'].append(node)
    g.bin.extend(bytes(-len(g.bin)%4))
    original_parent=output.parent
    original_parent.mkdir(exist_ok=True,parents=True)
    write_glb(g,output)


if __name__=='__main__':
    ap=argparse.ArgumentParser(description=__doc__)
    for arg in ('hopper_source','side_source','hopper','side'):
        ap.add_argument(arg,type=Path)
    args=ap.parse_args();maps=build_maps()
    apply(args.hopper_source,args.hopper,maps)
    apply(args.side_source,args.side,maps)
