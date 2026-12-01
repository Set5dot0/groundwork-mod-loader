/* Collision for independently purchased Quarry Side Dump trailers. */
#include <stddef.h>
#include <stdint.h>
#include "quarry_tip.h"

#define WIN __attribute__((ms_abi))
#define HIDDEN __attribute__((visibility("hidden")))

typedef struct { float x, y, z; } Point;
typedef struct { Point imaginary; float w; } Rotation;

typedef struct {
    uint32_t kind;
    uint32_t flags;
    uint32_t reserved[2];
    Point center;
    Rotation rotation;
    Point half_size;
    uint32_t tail;
} NativeBox;

typedef struct {
    size_t capacity;
    NativeBox *parts;
    size_t length;
} NativeParts;

HIDDEN const float quarry_tub_total_radians = 0x1.38c354p+0f; /* 70 degrees. */

_Static_assert(sizeof(NativeBox) == 60, "native oriented box size");
_Static_assert(offsetof(NativeBox, center) == 0x10, "native center ABI");
_Static_assert(offsetof(NativeBox, rotation) == 0x1c, "native rotation ABI");
_Static_assert(offsetof(NativeBox, half_size) == 0x2c, "native extents ABI");

extern WIN HIDDEN void *quarry_native_allocate(void *, unsigned, size_t);
extern void WIN HIDDEN quarry_native_oom(size_t alignment, size_t length) __attribute__((noreturn));

static inline Point plus(Point a, Point b)
{
    return (Point){a.x+b.x, a.y+b.y, a.z+b.z};
}

static inline Point scale(Point p, float f)
{
    return (Point){p.x*f, p.y*f, p.z*f};
}

static inline Point cross(Point a, Point b)
{
    return (Point){a.y*b.z-a.z*b.y, a.z*b.x-a.x*b.z, a.x*b.y-a.y*b.x};
}

static inline Point transform(Point point, Rotation rotation, Point translation)
{
    Point twice = scale(cross(rotation.imaginary, point), 2.0f);
    return plus(plus(plus(point, scale(twice, rotation.w)),
                     cross(rotation.imaginary, twice)), translation);
}

static inline int finite(Point p)
{
    return __builtin_isfinite(p.x) && __builtin_isfinite(p.y) && __builtin_isfinite(p.z);
}

static inline Point subtract(Point a, Point b)
{
    return (Point){a.x-b.x, a.y-b.y, a.z-b.z};
}

static inline Rotation compose(Rotation a, Rotation b)
{
    Point imaginary = plus(plus(scale(a.imaginary, b.w), scale(b.imaginary, a.w)),
                           cross(a.imaginary, b.imaginary));
    float dot = a.imaginary.x*b.imaginary.x + a.imaginary.y*b.imaginary.y + a.imaginary.z*b.imaginary.z;
    return (Rotation){imaginary, a.w*b.w-dot};
}

static inline Rotation tub_rotation(const unsigned char *state)
{
    float progress;
    __builtin_memcpy(&progress, state + 0x1e4, sizeof progress);
    const QuarryTipHalfRotation swing = quarry_tip_half_rotation(quarry_tip_radians(progress));
    return (Rotation){{0.0f, 0.0f, swing.sine}, swing.cosine};
}
typedef struct {
    Point center;
    Point half_size;
} BoxPlacement;

typedef struct {
    float x, y;
    float half_length;
    float sine, cosine;
} WallPanel;

#define COUNT_OF(values) (sizeof (values) / sizeof *(values))

static const BoxPlacement frame_parts[] = {
    {{0, 1.27f, -1.735f}, {1.22f, 0.19f, 3.735f}},
    {{0, 1.63f, 3.985f}, {1.22f, 0.03f, 1.985f}},
};

/* Centerlines of the three sloped panels between the liner and exterior. The
   slight edge overlaps keep the joints solid without filling the empty space
   below the slopes. Each panel is mirrored to the other side of the tub. */
static const WallPanel wall_panels[] = {
    {0.6290f, 1.7800f, 0.176f, 0.263317f, 0.964709f},
    {0.9138f, 2.1200f, 0.335f, 0.495063f, 0.868857f},
    {1.1428f, 2.7230f, 0.374f, 0.628991f, 0.777412f},
};

/* The end walls taper toward the floor. Stack overlapping narrow bands
   at the actual headboard and tail bulkhead. */
static const BoxPlacement bulkhead_bands[] = {
    {{0, 1.754f, 0}, {0.650f, 0.087f, 0.058f}},
    {{0, 1.959f, 0}, {0.826f, 0.124f, 0.058f}},
    {{0, 2.225f, 0}, {0.997f, 0.145f, 0.058f}},
    {{0, 2.540f, 0}, {1.125f, 0.185f, 0.058f}},
    {{0, 2.889f, 0}, {1.201f, 0.176f, 0.058f}},
};
static const float bulkhead_z[] = {4.615f, -4.815f};
static const Point hinge = {QUARRY_HINGE_X, QUARRY_HINGE_Y, 0};

static NativeBox tub_box(Point center, Point size, Rotation local,
                         Rotation bed_swing, Rotation body, Point origin)
{
    Point swung_center = transform(subtract(center, hinge), bed_swing, hinge);
    return (NativeBox){
        .kind = 1,
        .center = transform(swung_center, body, origin),
        .rotation = compose(compose(body, bed_swing), local),
        .half_size = size,
    };
}

WIN HIDDEN NativeParts *quarry_layout_boxes(NativeParts *result, const unsigned char *state)
{
    Rotation body;
    Point origin;
    __builtin_memcpy(&body, state + 0x178, sizeof body);
    __builtin_memcpy(&origin, state + 0x188, sizeof origin);
    if (!finite(origin) || !finite(body.imaginary) || !__builtin_isfinite(body.w)) {
        *result = (NativeParts){0, (NativeBox *)(uintptr_t)4, 0};
        return result;
    }

    const size_t count = COUNT_OF(frame_parts) + 1 + 2*COUNT_OF(wall_panels)
                       + COUNT_OF(bulkhead_z)*COUNT_OF(bulkhead_bands);
    NativeBox *parts = quarry_native_allocate(NULL, 0, count*sizeof *parts);
    if (!parts)
        quarry_native_oom(4, count*sizeof *parts);
    size_t next = 0;
    for (size_t i = 0; i < COUNT_OF(frame_parts); ++i) {
        const BoxPlacement frame = frame_parts[i];
        parts[next++] = (NativeBox){
            .kind = 1,
            .center = transform(frame.center, body, origin),
            .rotation = body,
            .half_size = frame.half_size,
        };
    }

    const Rotation bed_swing = tub_rotation(state);
    const Rotation flat = {{0, 0, 0}, 1};
    parts[next++] = tub_box((Point){0, 1.7045f, -0.10f}, (Point){0.519f, 0.039f, 4.76f},
                            flat, bed_swing, body, origin);
    for (int side = -1; side <= 1; side += 2) {
        for (size_t i = 0; i < COUNT_OF(wall_panels); ++i) {
            const WallPanel panel = wall_panels[i];
            parts[next++] = tub_box((Point){side*panel.x, panel.y, -0.10f},
                                    (Point){panel.half_length, 0.043f, 4.76f},
                                    (Rotation){{0, 0, side*panel.sine}, panel.cosine},
                                    bed_swing, body, origin);
        }
    }
    for (size_t end = 0; end < COUNT_OF(bulkhead_z); ++end) {
        for (size_t i = 0; i < COUNT_OF(bulkhead_bands); ++i) {
            BoxPlacement band = bulkhead_bands[i];
            band.center.z = bulkhead_z[end];
            parts[next++] = tub_box(band.center, band.half_size, flat, bed_swing, body, origin);
        }
    }

    *result = (NativeParts){count, parts, next};
    return result;
}
