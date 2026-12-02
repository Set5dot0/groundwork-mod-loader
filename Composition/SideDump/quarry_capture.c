#include <stddef.h>
#include <stdint.h>

#include "quarry_capacity.h"

#define WIN __attribute__((ms_abi))
#define HIDDEN __attribute__((visibility("hidden")))

typedef struct { float x, y, z; } Point;
typedef struct { Point axis; float scalar; } Rotation;

typedef struct {
    const unsigned char *machine;
    const unsigned char *end;
    size_t index;
    unsigned char *fleet;
    const float *seconds;
} NativeBedIterator;

static const size_t native_none = (size_t) 1 << 63;
static const size_t trailer_stride = 0x238;
static const float bed_width_half = 1.185f;
static const float floor_height = 1.739f;

extern WIN HIDDEN size_t quarry_side_dump_key(const unsigned char *trailer);
extern WIN HIDDEN unsigned char *quarry_capture_bed_at(unsigned char *fleet, size_t key);
extern WIN HIDDEN void quarry_capture_native_candidate(unsigned char *target, NativeBedIterator *iterator);

static float load_float(const unsigned char *p)
{
    float value;
    __builtin_memcpy(&value, p, sizeof value);
    return value;
}

static void store_float(unsigned char *p, float value)
{
    __builtin_memcpy(p, &value, sizeof value);
}

static size_t load_word(const unsigned char *p)
{
    size_t value;
    __builtin_memcpy(&value, p, sizeof value);
    return value;
}

static Point cross(Point a, Point b)
{
    return (Point){a.y*b.z-a.z*b.y, a.z*b.x-a.x*b.z, a.x*b.y-a.y*b.x};
}

static Point bed_origin(Rotation rotation, Point translation)
{
    const Point local = {0.0f, floor_height, QUARRY_BED_START_Z};
    const Point perpendicular = cross(rotation.axis, local);
    const Point double_cross = cross(rotation.axis, perpendicular);
    return (Point){
        translation.x + local.x + 2.0f*(rotation.scalar*perpendicular.x + double_cross.x),
        translation.y + local.y + 2.0f*(rotation.scalar*perpendicular.y + double_cross.y),
        translation.z + local.z + 2.0f*(rotation.scalar*perpendicular.z + double_cross.z),
    };
}

static int load_pose(const unsigned char *trailer, Rotation *orientation, Point *translation)
{
    __builtin_memcpy(orientation, trailer + 0x178, sizeof *orientation);
    __builtin_memcpy(translation, trailer + 0x188, sizeof *translation);
    float squared = orientation->axis.x*orientation->axis.x + orientation->axis.y*orientation->axis.y
                  + orientation->axis.z*orientation->axis.z + orientation->scalar*orientation->scalar;
    return squared > 0.98f && squared < 1.02f && __builtin_isfinite(translation->x)
        && __builtin_isfinite(translation->y) && __builtin_isfinite(translation->z);
}

static void configure_bed_shape(unsigned char *target, Rotation orientation, Point origin)
{
    // Native candidate carries prev/current pose. Equal poses are appropriate for a
    // stationary or slowly rolling trailer and avoid a fictitious bed velocity.
    __builtin_memcpy(target + 0x70, &orientation, sizeof orientation);
    __builtin_memcpy(target + 0x80, &orientation, sizeof orientation);
    __builtin_memcpy(target + 0xa8, &origin, sizeof origin);
    __builtin_memcpy(target + 0xb4, &origin, sizeof origin);
    store_float(target + 0x90, -bed_width_half);
    store_float(target + 0x94, bed_width_half);
    store_float(target + 0x98, 0.0f);
    store_float(target + 0x9c, 1.329f);
    store_float(target + 0xa0, 0.0f);
    store_float(target + 0xa4, QUARRY_BED_LENGTH);
}

WIN HIDDEN void quarry_capture_candidate(unsigned char *target, NativeBedIterator *iterator)
{
    quarry_capture_native_candidate(target, iterator);
    if (load_word(target + 8) != native_none)
        return;

    const unsigned char *world = iterator->fleet - 0xd30;
    const size_t machine_count = load_word(world + 0x2e50);
    if (iterator->index < machine_count)
        return;

    const unsigned char *trailers = (const unsigned char *) load_word(world + 0x29f0);
    const size_t trailer_count = load_word(world + 0x29f8);
    size_t trailer_index = iterator->index - machine_count;
    while (trailer_index < trailer_count) {
        const unsigned char *trailer = trailers + trailer_index*trailer_stride;
        ++trailer_index;
        iterator->index = machine_count + trailer_index;
        const size_t key = quarry_side_dump_key(trailer);
        if (key == 0 || !(load_float(trailer + 0x1e4) > 0.98f))
            continue;

        Rotation orientation;
        Point translation;
        if (!load_pose(trailer, &orientation, &translation))
            continue;

        unsigned char *bed = quarry_capture_bed_at(iterator->fleet, key);
        /* A loaded 22 m³ bed retains its key, material cells and volume.
           Promote its limit before the stock candidate sees the bed. */
        store_float(bed + 0x164, QUARRY_BED_CAPACITY_M3);
        unsigned char receiver_template[0x620] = {0};
        receiver_template[0x616] = 9;
        NativeBedIterator adapter = {
            receiver_template, receiver_template + sizeof receiver_template,
            key, iterator->fleet, iterator->seconds,
        };
        quarry_capture_native_candidate(target, &adapter);
        configure_bed_shape(target, orientation, bed_origin(orientation, translation));
        return;
    }
}
