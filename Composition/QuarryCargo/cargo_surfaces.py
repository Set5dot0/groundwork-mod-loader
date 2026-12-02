"""Author the tileable base color, tangent normals and packed PBR maps for each factory load.

The 768-pixel tile covers 1.36 metres of material. Stone heights and screen-space
distances share the same unit when deriving normals. No photos or downloads are needed.
"""
from dataclasses import dataclass
import io
import math

import numpy as np
from PIL import Image
from scipy.ndimage import gaussian_filter


SIZE = 768
TILE_METRES = 1.36


@dataclass(frozen=True)
class StoneField:
    count: int
    radius: float
    relief: float
    palette: tuple
    rounded: bool = False


@dataclass(frozen=True)
class Finish:
    seed: int
    base: tuple
    roughness: float
    stones: tuple


EARTH = ((107, 76, 52), (97, 68, 47), (124, 88, 57), (145, 106, 76))
FINES = ((105, 102, 91), (139, 133, 113), (159, 153, 134), (100, 101, 96), (131, 125, 109))
RIVER = ((130, 128, 115), (113, 119, 119), (165, 151, 127), (94, 108, 111), (144, 136, 126), (159, 132, 111))
LEDGE = ((127, 133, 132), (145, 146, 137), (112, 125, 127), (153, 146, 131), (133, 132, 120), (120, 123, 128))
FINISHES = {
    'Dirt': Finish(31017, (107, 75, 48), .965, (
        StoneField(1400, 3.5, .25, EARTH, True), StoneField(270, 7.8, .30, EARTH, True),
        StoneField(140, 4.2, .26, FINES))),
    'Gravel': Finish(11683, (115, 109, 92), .89, (
        StoneField(6800, 4.4, .35, FINES), StoneField(2270, 9.0, .44, FINES),
        StoneField(235, 15.0, .49, RIVER))),
    'Rocks': Finish(98021, (106, 101, 88), .84, (
        StoneField(1900, 6.5, .32, FINES), StoneField(430, 16.0, .47, RIVER, True),
        StoneField(165, 34.0, .58, RIVER, True))),
    'Coarse Rocks': Finish(43165, (97, 102, 100), .84, (
        StoneField(1200, 7.5, .34, FINES), StoneField(245, 18.0, .57, LEDGE),
        StoneField(70, 53.0, .68, LEDGE))),
}


def noise(rng, sigma):
    field = rng.standard_normal((SIZE, SIZE)).astype(np.float32)
    if sigma:
        field = gaussian_filter(field, sigma=sigma, mode='wrap')
    return field / max(float(np.std(field)), .001)


def scatter_stone(rng, stone, size, buffers):
    """Add one irregular stone and its mineral markings; wrap fragments across the tile edges."""
    rgb, height, occ, rough, grit, mottle = buffers
    length = size * rng.uniform(.73, 1.29)
    width = length * rng.uniform(.51 if not stone.rounded else .60, .95)
    reach = math.ceil(length * 1.38) + 2
    center = rng.uniform(0, SIZE, 2)
    xx = np.arange(math.floor(center[0])-reach, math.floor(center[0])+reach+1)
    yy = np.arange(math.floor(center[1])-reach, math.floor(center[1])+reach+1)
    x, y = np.meshgrid(xx-center[0], yy-center[1])
    coord = np.ix_(yy % SIZE, xx % SIZE)
    angle = rng.uniform(0, 2*math.pi)
    cs, sn = np.cos(angle), np.sin(angle)
    u, v = (cs*x + sn*y)/length, (-sn*x + cs*y)/width
    nfaces = rng.integers(5, 9)
    angles = 2*np.pi/nfaces*(np.arange(nfaces) + rng.uniform(-.25, .25, nfaces))
    radius = np.zeros_like(u)
    for direction, scale in zip(angles, rng.uniform(.80, 1.12, nfaces)):
        radius = np.maximum(radius, (u*np.cos(direction)+v*np.sin(direction))/scale)
    if stone.rounded:
        radius = .58*np.sqrt(u*u + v*v) + .42*radius
    inside = radius < 1
    if not inside.any():
        return
    # Plane intersections keep broken rock faces flat. Weathered cobbles retain a
    # curved crown. The two contours produce different silhouettes in normal light.
    if stone.rounded:
        body = np.sqrt(np.maximum(0, 1-radius*radius))
        body = np.minimum(body, 1 + rng.uniform(-.22,.22)*u + rng.uniform(-.22,.22)*v)
    else:
        body = np.minimum((1-radius)*2.9, 1 + rng.uniform(-.49,.49)*u + rng.uniform(-.49,.49)*v)
        split = rng.uniform(0, 2*np.pi)
        body = np.minimum(body, 1.19 - .68*(u*np.cos(split)+v*np.sin(split)))
    granular = grit[coord]
    marbling = mottle[coord]
    top = size*stone.relief*np.maximum(0, body) + .15*size + .14*granular
    # Larger pieces physically cover fines. The height test preserves a natural
    # contact edge where an earlier stone stands proud of a later one.
    visible = inside & (top>height[coord])
    if not visible.any():
        return
    rim = np.clip((1-radius)*max(3., size*.84), 0, 1)
    cover = np.clip((1-radius)*max(4., width*1.55) + .22, 0, 1)*visible
    col = np.array(stone.palette[rng.integers(len(stone.palette))], dtype=np.float32)
    base = rng.uniform(-8, 8) + 2.9*granular + 2.8*marbling + 2*(body-.5)
    if size>18:
        # Thin mineral bands on selected stones; coarse fractured faces have
        # occasional iron-colored inclusions instead of painted surface stripes.
        frequency = rng.uniform(4, 8)
        strike = rng.uniform(-.65, .65)
        wave = np.sin(frequency*(v+strike*u) + .47*marbling + rng.uniform(0, 6.28))
        if rng.random() < .35:
            base += np.clip((wave-.84)*5.4, 0, 1)*rng.uniform(8,19)
    color = np.clip(col[None,None,:] + base[...,None],0,255)
    old_rgb = rgb[coord]
    rgb[coord] = old_rgb*(1-cover[...,None]) + color*cover[...,None]
    height[coord] = np.where(visible, top, height[coord])
    occ[coord] = np.where(visible, .75 + .24*rim, occ[coord])
    rough[coord] = np.where(visible, .87 + .07*rng.random() + .018*marbling, rough[coord])


def encode_png(data):
    result=io.BytesIO()
    Image.fromarray(np.round(np.clip(data, 0, 255)).astype('uint8'), 'RGB').save(
        result, format='PNG', compress_level=7)
    return result.getvalue()


def surface_maps(name):
    finish=FINISHES[name]
    rng=np.random.default_rng(finish.seed)
    broad, earth, grit = noise(rng,20), noise(rng,3.2), noise(rng,.53)
    # Fines fill the small spaces between pieces. Dirt keeps more of this
    # surface exposed, with irregular pockets and small compressed clods.
    if name=='Dirt':
        dry=np.clip(.31 + broad*.24 + earth*.11, 0, 1)
        grain=6.0*broad+5.0*earth+5.0*grit
        rgb=np.array(finish.base)[None,None,:] + grain[...,None] + dry[...,None]*[12,10,7]
        height=1.1*earth + .42*grit
        rough=np.clip(.967 + .016*earth,0,1)
    else:
        grain=4.8*broad+5.4*earth+5.6*grit
        rgb=np.array(finish.base)[None,None,:] + grain[...,None]
        height=.33*earth + .25*grit
        rough=np.clip(finish.roughness+.018*earth,0,1)
    occ=np.clip(.865 + .035*earth,0,1)
    buffers=(rgb,height,occ,rough,grit,earth)
    for coverage in finish.stones:
        for _ in range(coverage.count):
            size=coverage.radius*rng.uniform(.58,1.35)
            scatter_stone(rng,coverage,size,buffers)
    height=gaussian_filter(height,.82,mode='wrap')
    du=.5*(np.roll(height,-1,1)-np.roll(height,1,1))
    dv=.5*(np.roll(height,-1,0)-np.roll(height,1,0))
    normal=np.stack((-du,-dv,np.ones_like(height)),axis=-1)
    normal/=np.linalg.norm(normal,axis=-1,keepdims=True)
    # The packed map follows glTF: R ambient occlusion, G roughness, B metallic.
    properties=np.stack((occ,np.clip(rough,0,1),np.zeros_like(occ)),axis=-1)
    return tuple(encode_png(x) for x in (rgb,properties*255,(normal*.5+.5)*255))


def build_maps():
    return {name:surface_maps(name) for name in FINISHES}
