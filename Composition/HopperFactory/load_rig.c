#include <stddef.h>
#include <stdint.h>

typedef unsigned char Byte;
typedef struct { float x, y, z; } Point;
typedef struct { Point axis; float w; } Rotation;
#define NATIVE __attribute__((ms_abi,visibility("hidden")))

extern NATIVE int quarry_trailer_kind(const Byte *);
extern NATIVE uint64_t quarry_side_dump_key(const Byte *);
extern NATIVE Byte *quarry_existing_bed(const Byte *,uint64_t);
extern NATIVE float quarry_bed_loose_volume(const Byte *);
extern NATIVE void hopper_silo_world_mouth(Point *,const Byte *);
extern NATIVE void *hopper_silo_clone_string(void *,const void *);
extern NATIVE void *hopper_silo_stock_id(void *,const Byte *,size_t);

static size_t word(const Byte *record,size_t offset) {
    size_t value;
    __builtin_memcpy(&value,record+offset,sizeof value);
    return value;
}

NATIVE const Byte *hopper_silo_trailer(const Byte *world,size_t slot) {
    if (!world) return NULL;
    size_t machines=word(world,0x2e58);
    const Byte *fleet=(const Byte *)word(world,0x2e50);
    if (!fleet || machines>word(world,0x2e48) || machines>SIZE_MAX/0x620 ||
        slot>=machines || fleet[slot*0x620+0x604]!=0) return NULL;
    const Byte *trailer=(const Byte *)word(world,0x29f8);
    size_t count=word(world,0x2a00);
    if (!trailer || count>word(world,0x29f0) || count>SIZE_MAX/0x238) return NULL;
    for (size_t i=0;i<count;++i,trailer+=0x238) {
        if (word(trailer,0)==1 && word(trailer,8)==slot && quarry_trailer_kind(trailer))
            return trailer;
    }
    return NULL;
}

NATIVE void *hopper_silo_identity(void *out,const Byte *world,size_t slot,const Byte *machine) {
    const Byte *trailer=hopper_silo_trailer(world,slot);
    if (trailer) return hopper_silo_clone_string(out,trailer+0x40);
    return hopper_silo_stock_id(out,machine,slot);
}

NATIVE float hopper_silo_volume(const Byte *world,const Byte *trailer) {
    uint64_t key=quarry_side_dump_key(trailer);
    if (!key) return 0.0f;
    return quarry_bed_loose_volume(quarry_existing_bed(world+0xd30,key));
}

NATIVE float hopper_silo_capacity(const Byte *trailer) {
    switch (quarry_trailer_kind(trailer)) {
    case 1: return 42.0f;
    case 2: return 50.0f;
    default: return 0.0f;
    }
}

NATIVE float hopper_silo_quote_load(const Byte *world,const Byte *trailer,float *capacity) {
    *capacity=hopper_silo_capacity(trailer);
    return hopper_silo_volume(world,trailer);
}

static Point cross(Point a,Point b) {
    return (Point){a.y*b.z-a.z*b.y, a.z*b.x-a.x*b.z, a.x*b.y-a.y*b.x};
}

NATIVE int hopper_silo_aligned(const Byte *trailer,const Byte *factory) {
    if (!trailer || !factory) return 0;
    int kind=quarry_trailer_kind(trailer);
    if (!kind) return 0;
    Point mouth,origin;
    Rotation orientation;
    __builtin_memcpy(&origin,trailer+0x188,sizeof origin);
    __builtin_memcpy(&orientation,trailer+0x178,sizeof orientation);
    Point q=orientation.axis;
    float w=orientation.w;
    float norm=q.x*q.x+q.y*q.y+q.z*q.z+w*w;
    if (!(norm>0.98f && norm<1.02f)) return 0;
    hopper_silo_world_mouth(&mouth,factory);
    Point offset={mouth.x-origin.x,mouth.y-origin.y,mouth.z-origin.z};
    Point first=cross(q,offset), second=cross(q,first);
    Point local={offset.x+2*(second.x-w*first.x),offset.y+2*(second.y-w*first.y),
                 offset.z+2*(second.z-w*first.z)};
    /* A 12 cm margin keeps the falling material inside the open rolled rim. */
    if (kind==2)
        return local.x> -1.065f && local.x<1.065f && local.z> -4.65f && local.z<4.45f
            && local.y>3.0f && local.y<9.50f;
    return local.x> -1.11f && local.x<1.11f && local.z> -4.85f && local.z<5.05f
        && local.y>3.38f && local.y<9.50f;
}
