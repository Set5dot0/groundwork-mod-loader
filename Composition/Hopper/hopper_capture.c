#include <stddef.h>
#include <stdint.h>
#include "hopper_fill_level.h"

#define NATIVE __attribute__((ms_abi, visibility("hidden")))
typedef unsigned char Byte;
typedef struct { float x, y, z; } Point;
typedef struct { Point axis; float scalar; } Rotation;
typedef struct {
    const Byte *machine, *end;
    size_t index;
    Byte *fleet;
    const float *seconds;
} NativeBedIterator;

/* Native receiver floor map: the game owns and deep-copies this Vec<f32>
 * together with each temporary receiver. X is the fastest-changing index. */
typedef struct {
    size_t capacity;
    float *samples;
    size_t count, columns, rows;
    float x_min, x_max, z_min, z_max;
} NativeHeightField;
_Static_assert(sizeof(NativeHeightField)==0x38 && offsetof(NativeHeightField,x_min)==0x28,
               "native floor field layout");

extern NATIVE uint64_t quarry_side_dump_key(const Byte *);
extern NATIVE int quarry_trailer_kind(const Byte *);
extern NATIVE void sidedump_configure_receiver(Byte *,const Byte *);
extern NATIVE Byte *quarry_capture_bed_at(Byte *, size_t);
extern NATIVE void quarry_capture_native_candidate(Byte *, NativeBedIterator *);
extern NATIVE float quarry_bed_loose_volume(const Byte *);
extern NATIVE void *quarry_native_allocate(void *, unsigned, size_t);
extern NATIVE void quarry_native_oom(size_t, size_t) __attribute__((noreturn));

static size_t word(const Byte *p)
{
    size_t value;
    __builtin_memcpy(&value,p,sizeof value);
    return value;
}

static float number(const Byte *p)
{
    float value;
    __builtin_memcpy(&value,p,sizeof value);
    return value;
}

static Point cross(Point a, Point b)
{
    return (Point){a.y*b.z-a.z*b.y,a.z*b.x-a.x*b.z,a.x*b.y-a.y*b.x};
}

static int trailer_pose(const Byte *trailer, Rotation *rotation, Point *origin)
{
    Point position;
    __builtin_memcpy(rotation,trailer+0x178,sizeof *rotation);
    __builtin_memcpy(&position,trailer+0x188,sizeof position);
    Point axis=rotation->axis;
    float w=rotation->scalar;
    float norm=axis.x*axis.x+axis.y*axis.y+axis.z*axis.z+w*w;
    if (!(norm>0.98f && norm<1.02f && __builtin_isfinite(position.x) &&
          __builtin_isfinite(position.y) && __builtin_isfinite(position.z))) return 0;
    /* Preserve the original rear-to-front coordinates used to place material
     * into the saved cell array. The lower steel and load use body-local Y. */
    Point offset={0,0,QUARRY_BED_START_Z};
    Point u=cross(axis,offset), v=cross(axis,u);
    *origin=(Point){position.x+2*(w*u.x+v.x),position.y+2*(w*u.y+v.y),
                    position.z+offset.z+2*(w*u.z+v.z)};
    return 1;
}

/* Intersect a vertical line with each axis of the nested rectangular liner.
 * Computing the longitudinal and lateral profiles once per axis avoids
 * performing three slope inversions for every cell of every receiver. */
static float wall_height(float distance, const float edges[4])
{
    for (size_t i=1; i<4; ++i) {
        if (distance<=edges[i]) {
            float f=(distance-edges[i-1])/(edges[i]-edges[i-1]);
            if (f<0) f=0;
            return hopper_rings[i-1].y + f*(hopper_rings[i].y-hopper_rings[i-1].y);
        }
    }
    return hopper_rings[3].y;
}

static void configure_receiver(Byte *target, Rotation rot, Point origin, const Byte *bed)
{
    enum { columns=65, rows=161, sample_count=columns*rows };
    const HopperRing rim=hopper_rings[3];
    const HopperRing load=ring_for_volume(quarry_bed_loose_volume(bed));
    const float x_max=rim.half_width-0.005f;
    const float back=rim.back+0.005f, front=rim.front-0.005f;
    const float bounds[]={-x_max,x_max,load.y,rim.y,back-QUARRY_BED_START_Z,front-QUARRY_BED_START_Z};
    __builtin_memcpy(target+0x70,&rot,sizeof rot);
    __builtin_memcpy(target+0x80,&rot,sizeof rot);
    __builtin_memcpy(target+0xa8,&origin,sizeof origin);
    __builtin_memcpy(target+0xb4,&origin,sizeof origin);
    __builtin_memcpy(target+0x90,bounds,sizeof bounds);

    float widths[4], rear[4], nose[4];
    for (unsigned i=0; i<4; i++) {
        widths[i]=hopper_rings[i].half_width;
        rear[i]=-hopper_rings[i].back;
        nose[i]=hopper_rings[i].front;
    }
    float x_floor[columns], crown_width[columns];
    for (unsigned ix=0; ix<columns; ix++) {
        float x=-x_max+2*x_max*(float)ix/(columns-1);
        x_floor[ix]=wall_height(__builtin_fabsf(x),widths);
        float u=x/(load.half_width-0.007f);
        crown_width[ix]=u*u<1 ? 1-u*u : 0;
    }
    float *floor=quarry_native_allocate(NULL,0,sample_count*sizeof *floor);
    if (!floor) quarry_native_oom(_Alignof(float),sample_count*sizeof *floor);
    for (unsigned iz=0; iz<rows; iz++) {
        float z=back+(front-back)*(float)iz/(rows-1);
        float z_floor= z<0 ? wall_height(-z,rear) : wall_height(z,nose);
        float v=(2*z-load.back-load.front)/(load.front-load.back-0.014f);
        float v2=v*v;
        /* The visible mesh's edge follows the steel and its center has a
         * shallow crown. Its small noisy surface detail is visual only. */
        float crown=v2<1 ? (1-v2*v2)*0.078f*(load.y-0.80f)/2.65f : 0;
        for (unsigned ix=0; ix<columns; ix++) {
            float steel=x_floor[ix]>z_floor ? x_floor[ix] : z_floor;
            float cargo=load.y + crown*crown_width[ix];
            floor[iz*columns+ix]=steel>cargo ? steel : cargo;
        }
    }
    const NativeHeightField field={sample_count,floor,sample_count,columns,rows,
                                   bounds[0],bounds[1],bounds[4],bounds[5]};
    __builtin_memcpy(target+0x38,&field,sizeof field);
}

NATIVE void quarry_capture_candidate(Byte *target, NativeBedIterator *iterator)
{
    quarry_capture_native_candidate(target,iterator);
    if (word(target+8)!=(UINT64_C(1)<<63)) return;
    const Byte *world=iterator->fleet-0xd30;
    size_t machines=word(world+0x2e58);
    if (iterator->index<machines) return;
    const Byte *trailers=(const Byte *)word(world+0x29f8);
    size_t count=word(world+0x2a00);
    for (size_t i=iterator->index-machines; i<count; i++) {
        const Byte *trailer=trailers+i*0x238;
        iterator->index=machines+i+1;
        uint64_t key=quarry_side_dump_key(trailer);
        Rotation rot;
        Point origin;
        if (!key || !(number(trailer+0x1e4)>0.98f) || !trailer_pose(trailer,&rot,&origin)) continue;
        Byte *bed=quarry_capture_bed_at(iterator->fleet,key);
        int kind=quarry_trailer_kind(trailer);
        const float capacity=kind==1 ? QUARRY_BED_CAPACITY_M3 : 50.0f;
        __builtin_memcpy(bed+0x164,&capacity,sizeof capacity);
        Byte receiver_template[0x620]={0};
        receiver_template[0x616]=9;
        NativeBedIterator adapter={receiver_template,receiver_template+sizeof receiver_template,
                                   key,iterator->fleet,iterator->seconds};
        quarry_capture_native_candidate(target,&adapter);
        if (kind==1) configure_receiver(target,rot,origin,bed);
        else sidedump_configure_receiver(target,trailer);
        return;
    }
}
