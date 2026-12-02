/* Update only the Quarry Side Dump's native Ramp_R cargo display. */
#include <stdint.h>

#include "quarry_capacity.h"
#include "quarry_tip.h"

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
    TRAILER_RAMP = 0x1e4,
};

extern NATIVE uint64_t quarry_side_dump_key(const Byte *trailer);
extern NATIVE Byte *quarry_existing_bed(Byte *fleet, uint64_t key);
extern NATIVE float quarry_bed_loose_volume(const Byte *bed);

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

/* Width and integrated cross section of the steel liner from the GLB,
 * measured from the liner floor. Values are half widths in metres. */
static float liner_width(float y) {
    if (y < 0.142f) return 0.492f + y * ((0.734f - 0.492f) / 0.142f);
    if (y < 0.660f) return 0.734f + (y - 0.142f) * ((1.041f - 0.734f) / 0.518f);
    return 1.041f + (y - 0.660f) * ((1.185f - 1.041f) / 0.669f);
}

static float liner_area(float y) {
    if (y < 0.142f) return y * (0.492f + liner_width(y));
    const float lower = 0.142f * (0.492f + 0.734f);
    if (y < 0.660f) return lower + (y - 0.142f) * (0.734f + liner_width(y));
    return lower + 0.518f * (0.734f + 1.041f) + (y - 0.660f) * (1.041f + liner_width(y));
}

static Vec3 scale_for_volume(float fraction) {
    if (fraction >= 1.0f) return (Vec3){1.0f, 1.0f, 1.0f};

    /* The authored surface spans both end walls at every nonempty level.
     * Invert the trapezoidal liner cross section to get its volume-correct
     * height, then fit its lateral edges to the steel at that height. */
    const float edge = 1.21f, floor_lift = 0.003f, seam = 0.005f;
    const float target = liner_area(floor_lift) + fraction * (liner_area(edge + floor_lift) - liner_area(floor_lift));
    float low = 0.0f, high = edge;
    for (unsigned step = 0; step < 14; ++step) {
        const float height = (low + high) * 0.5f;
        if (liner_area(height + floor_lift) < target) low = height;
        else high = height;
    }
    const float y = (low + high) * 0.5f;
    return (Vec3){1.0f, y / edge, (liner_width(y + floor_lift) + seam) / (liner_width(edge + floor_lift) + seam)};
}

NATIVE int quarry_fill_pose(const Byte *trailer, Byte *world, FillPose *pose) {
    const uint64_t key = quarry_side_dump_key(trailer);
    if (!key) {
        return 0;
    }

    const Byte *bed = quarry_existing_bed(world + WORLD_BEDS, key);
    const float fraction = quarry_bed_loose_volume(bed) / QUARRY_BED_CAPACITY_M3;

    /* Ramp_R starts at the stock hinge. Move to the authored mound's floor
     * center in the same ramp-local space after applying the native tip. */
    Vec3 center = {-0.10f, 0.152f, -1.05f};
    if (fraction <= 0.0001f) {
        /* Keep the model transform nonsingular and hide the last subpixel
         * of the mesh beneath the liner until the trailer is loaded again. */
        pose->scale = (Vec3){0.0001f, 0.0001f, 0.0001f};
        center.y = -0.05f;
    } else {
        pose->scale = scale_for_volume(fraction);
        float ramp_progress;
        __builtin_memcpy(&ramp_progress, trailer + TRAILER_RAMP, sizeof ramp_progress);
        const float tip = quarry_tip_radians(ramp_progress);
        if (tip > QUARRY_DISCHARGE_ANGLE && fraction < 1.0f) {
            /* While unloading, pull the far edge of the mesh toward the
             * low side. The steel floor shows through behind the load. */
            const float blend = (tip - QUARRY_DISCHARGE_ANGLE)
                              / (quarry_tub_total_radians - QUARRY_DISCHARGE_ANGLE);
            const float remainder = 1.0f - fraction;
            const float removed_width = pose->scale.z * blend * remainder * remainder;
            pose->scale.z -= removed_width;
            center.z += 0.45f * removed_width;
        }
    }
    const Vec3 offset = rotate(center, pose->tip);
    pose->position.x += offset.x;
    pose->position.y += offset.y;
    pose->position.z += offset.z;
    return 1;
}
