/* Update only the Quarry Side Dump's native Ramp_R cargo display. */
#include <stdint.h>

#define NATIVE __attribute__((ms_abi, visibility("hidden")))

typedef unsigned char Byte;
typedef struct { float x, y, z; } Vec3;
typedef struct { Vec3 vector; float scalar; } Quaternion;
typedef struct {
    Quaternion tip;
    Vec3 position;
    Vec3 scale;
} FillPose;

enum {
    WORLD_BEDS = 0xd30,
    BED_LOOSE_VOLUME = 0x100,
    BED_CAPACITY = 0x164,
};

extern NATIVE uint64_t quarry_side_dump_key(const Byte *trailer);
extern NATIVE Byte *quarry_existing_bed(Byte *fleet, uint64_t key);

static float read_float(const Byte *p) {
    float value;
    __builtin_memcpy(&value, p, sizeof value);
    return value;
}

static Vec3 cross(Vec3 a, Vec3 b) {
    return (Vec3){a.y * b.z - a.z * b.y, a.z * b.x - a.x * b.z, a.x * b.y - a.y * b.x};
}

static Vec3 rotate(Vec3 vector, Quaternion q) {
    Vec3 u = cross(q.vector, vector);
    Vec3 v = cross(q.vector, u);
    return (Vec3){
        vector.x + 2.0f * (q.scalar * u.x + v.x),
        vector.y + 2.0f * (q.scalar * u.y + v.y),
        vector.z + 2.0f * (q.scalar * u.z + v.z),
    };
}

static Vec3 fill_scale(float height) {
    return (Vec3){0.65f + 0.35f * height, height, 0.43f + 0.57f * height};
}

static Vec3 scale_for_volume(float fraction) {
    if (!(fraction > 0.0001f)) {
        /* A positive rest scale avoids a singular transform and hides the pile. */
        return (Vec3){0.0001f, 0.0001f, 0.0001f};
    }
    if (fraction >= 1.0f) {
        return (Vec3){1.0f, 1.0f, 1.0f};
    }

    /* Grow the footprint in the tapered bed as the volume and height increase. */
    float low = 0.0f;
    float high = 1.0f;
    for (unsigned step = 0; step < 10; ++step) {
        const float height = (low + high) * 0.5f;
        const Vec3 scale = fill_scale(height);
        if (scale.x * scale.y * scale.z < fraction) {
            low = height;
        } else {
            high = height;
        }
    }
    return fill_scale((low + high) * 0.5f);
}

NATIVE int quarry_fill_pose(const Byte *trailer, Byte *world, FillPose *pose) {
    const uint64_t key = quarry_side_dump_key(trailer);
    if (!key) {
        return 0;
    }

    const Byte *bed = quarry_existing_bed(world + WORLD_BEDS, key);
    float fraction = 0.0f;
    if (bed) {
        const float volume = read_float(bed + BED_LOOSE_VOLUME);
        const float capacity = read_float(bed + BED_CAPACITY);
        if (__builtin_isfinite(volume) && __builtin_isfinite(capacity) && capacity > 0.0f) {
            fraction = volume / capacity;
        }
    }
    pose->scale = scale_for_volume(fraction);

    /* Ramp_R starts at the stock hinge. Move to the authored mound's floor
     * center in the same ramp-local space after applying the native tip. */
    const Vec3 center = {-0.10f, fraction > 0.0001f ? 0.152f : 0.10f, -1.05f};
    const Vec3 offset = rotate(center, pose->tip);
    pose->position.x += offset.x;
    pose->position.y += offset.y;
    pose->position.z += offset.z;
    return 1;
}
