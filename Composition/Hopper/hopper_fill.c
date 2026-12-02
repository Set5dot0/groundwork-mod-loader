#include <stdint.h>
#include "hopper_fill_level.h"
#define NATIVE __attribute__((ms_abi, visibility("hidden")))
typedef unsigned char Byte;
typedef struct { float x, y, z; } Vec3;
typedef struct { float rotation[4]; Vec3 position, scale; } FillPose;
extern NATIVE uint64_t quarry_side_dump_key(const Byte *);
extern NATIVE Byte *quarry_existing_bed(Byte *, uint64_t);
extern NATIVE float quarry_bed_loose_volume(const Byte *);

NATIVE int quarry_fill_pose(const Byte *trailer, Byte *world, FillPose *pose)
{
    uint64_t key=quarry_side_dump_key(trailer);
    if (!key) return 0;
    const Byte *bed=quarry_existing_bed(world+0xd30,key);
    float volume=quarry_bed_loose_volume(bed);
    *pose=(FillPose){{0,0,0,1}, {0,0.72f,HOPPER_GATE_CENTER_Z}, {0.0001f,0.0001f,0.0001f}};
    if (!(volume > 0.00001f)) return 1;
    if (volume > QUARRY_BED_CAPACITY_M3) volume=QUARRY_BED_CAPACITY_M3;
    HopperRing level=ring_for_volume(volume);
    pose->position=(Vec3){0,level.y,(level.front+level.back)*0.5f};
    pose->scale=(Vec3){(level.half_width-.007f)/1.225f,
                       (level.y-.80f)/(3.45f-.80f), (level.front-level.back-.014f)/10.12f};
    return 1;
}
