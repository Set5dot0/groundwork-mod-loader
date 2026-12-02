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

static inline float dot(Point a, Point b)
{
    return a.x*b.x + a.y*b.y + a.z*b.z;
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

#define FRAME_PAIR(x, y, z, hx, hy, hz) \
    {{-(x), (y), (z)}, {(hx), (hy), (hz)}}, \
    {{ (x), (y), (z)}, {(hx), (hy), (hz)}}

/* Rails, caps, and discrete crossmembers from the stock-fit Quarry model.
   Clip their bounds to the previous chassis envelope at the fifth wheel so
   the existing tractor clearance is preserved. */
static const BoxPlacement frame_parts[] = {
    FRAME_PAIR(0.54f, 1.24f, -1.63f, 0.095f, 0.16f, 3.63f),
    FRAME_PAIR(0.54f, 1.405f, -1.63f, 0.1225f, 0.019f, 3.63f),
    {{0, 1.37f, -5.13f}, {1.185f, 0.06f, 0.11f}},
    {{0.135f, 1.37f, -3.94f}, {1.06f, 0.06f, 0.16f}},
    {{0, 1.37f, -1.49f}, {1.185f, 0.06f, 0.11f}},
    {{0, 1.37f, 0.15f}, {1.185f, 0.06f, 0.11f}},
    {{0, 1.14325f, -5.30f}, {1.22f, 0.06325f, 0.075f}},
    FRAME_PAIR(1.142f, 1.44375f, -1.5775f, 0.061f, 0.01625f, 3.5775f),

    FRAME_PAIR(0.54f, 1.6225f, 4.045f, 0.10f, 0.0225f, 1.83f),
    FRAME_PAIR(0.54f, 1.6475f, 4.045f, 0.1225f, 0.0125f, 1.83f),
    {{0, 1.6125f, 2.15f}, {1.185f, 0.0125f, 0.11f}},
    {{0.135f, 1.6125f, 3.48f}, {1.06f, 0.0125f, 0.16f}},
    {{0, 1.6125f, 4.00f}, {1.185f, 0.0125f, 0.11f}},
    {{0, 1.6125f, 4.95f}, {1.185f, 0.0125f, 0.11f}},
    {{0, 1.6225f, 5.76f}, {0.835f, 0.0225f, 0.12f}},
};

#undef FRAME_PAIR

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
/* The game's Platform chassis contact ends here, short of the 5.278 m pin.
   Use the same opening for every machine contact query in every hitch state. */
static const float platform_front = 2.885f;
#define TRAILER_WALK_BOX UINT32_C(0x47574454)
enum {
    box_count = COUNT_OF(frame_parts) + 1 + 2*COUNT_OF(wall_panels)
              + COUNT_OF(bulkhead_z)*COUNT_OF(bulkhead_bands),
};

static NativeBox tub_box(Point center, Point size, Rotation local,
                         Rotation bed_swing, Rotation body, Point origin)
{
    Point swung_center = transform(subtract(center, hinge), bed_swing, hinge);
    return (NativeBox){
        .kind = 1,
        .reserved = {TRAILER_WALK_BOX},
        .center = transform(swung_center, body, origin),
        .rotation = compose(compose(body, bed_swing), local),
        .half_size = size,
    };
}

static int read_pose(const unsigned char *state, Rotation *body, Point *origin)
{
    __builtin_memcpy(body, state + 0x178, sizeof *body);
    __builtin_memcpy(origin, state + 0x188, sizeof *origin);
    return finite(*origin) && finite(body->imaginary) && __builtin_isfinite(body->w);
}

static int clip_front(BoxPlacement *part, float front)
{
    const float start = part->center.z - part->half_size.z;
    const float end = part->center.z + part->half_size.z;
    if (start >= front)
        return 0;
    if (end > front) {
        part->center.z = 0.5f * (start + front);
        part->half_size.z = 0.5f * (front - start);
    }
    return 1;
}

static size_t write_boxes(NativeBox *parts, Rotation body, Point origin, Rotation bed_swing,
                          float front)
{
    size_t next = 0;
    for (size_t i = 0; i < COUNT_OF(frame_parts); ++i) {
        BoxPlacement frame = frame_parts[i];
        if (!clip_front(&frame, front))
            continue;
        parts[next++] = (NativeBox){
            .kind = 1,
            .reserved = {TRAILER_WALK_BOX},
            .center = transform(frame.center, body, origin),
            .rotation = body,
            .half_size = frame.half_size,
        };
    }

    const Rotation flat = {{0, 0, 0}, 1};
    BoxPlacement floor = {{0, 1.7045f, -0.10f}, {0.519f, 0.039f, 4.76f}};
    clip_front(&floor, front);
    parts[next++] = tub_box(floor.center, floor.half_size, flat, bed_swing, body, origin);
    for (int side = -1; side <= 1; side += 2) {
        for (size_t i = 0; i < COUNT_OF(wall_panels); ++i) {
            const WallPanel panel = wall_panels[i];
            parts[next++] = tub_box((Point){side*panel.x, panel.y, floor.center.z},
                                    (Point){panel.half_length, 0.043f, floor.half_size.z},
                                    (Rotation){{0, 0, side*panel.sine}, panel.cosine},
                                    bed_swing, body, origin);
        }
    }
    for (size_t end = 0; end < COUNT_OF(bulkhead_z); ++end) {
        for (size_t i = 0; i < COUNT_OF(bulkhead_bands); ++i) {
            BoxPlacement band = bulkhead_bands[i];
            band.center.z = bulkhead_z[end];
            if (clip_front(&band, front))
                parts[next++] = tub_box(band.center, band.half_size, flat, bed_swing, body, origin);
        }
    }
    return next;
}

WIN HIDDEN NativeParts *quarry_layout_boxes(NativeParts *result, const unsigned char *state,
                                           unsigned on_foot)
{
    Rotation body;
    Point origin;
    if (!read_pose(state, &body, &origin)) {
        *result = (NativeParts){0, (NativeBox *)(uintptr_t)4, 0};
        return result;
    }

    NativeBox *parts = quarry_native_allocate(NULL, 0, box_count*sizeof *parts);
    if (!parts)
        quarry_native_oom(4, box_count*sizeof *parts);
    const float front = on_foot ? __builtin_inff() : platform_front;
    const size_t length = write_boxes(parts, body, origin, tub_rotation(state), front);
    *result = (NativeParts){box_count, parts, length};
    return result;
}

/* The player stands on upward, walkable faces of the same oriented boxes
   that block movement. A vertical line intersects each upper face in world
   space, so pitching or lowering the trailer moves the floor with the mesh. */
static float upper_face(const NativeBox *box, float x, float z)
{
    const Point zero = {0.0f, 0.0f, 0.0f};
    const Point up = transform((Point){0.0f, 1.0f, 0.0f}, box->rotation, zero);
    if (up.y < 0.55f)
        return -__builtin_inff();

    Point offset = {x - box->center.x, 0.0f, z - box->center.z};
    offset.y = (box->half_size.y - dot(up, offset)) / up.y;
    const Point across = transform((Point){1.0f, 0.0f, 0.0f}, box->rotation, zero);
    const Point along = transform((Point){0.0f, 0.0f, 1.0f}, box->rotation, zero);
    if (__builtin_fabsf(dot(across, offset)) > box->half_size.x ||
        __builtin_fabsf(dot(along, offset)) > box->half_size.z)
        return -__builtin_inff();

    return box->center.y + offset.y;
}

static float support_at(Rotation body, Point origin, Rotation swing, float x, float z, float ceiling)
{
    const float dx = x - origin.x;
    const float dz = z - origin.z;
    if (!__builtin_isfinite(x) || !__builtin_isfinite(z) || dx*dx + dz*dz > 49.0f)
        return __builtin_nanf("");

    NativeBox parts[box_count];
    const float front = __builtin_isfinite(ceiling) ? __builtin_inff() : platform_front;
    const size_t count = write_boxes(parts, body, origin, swing, front);
    float support = -__builtin_inff();
    for (size_t i = 0; i < count; ++i) {
        const float height = upper_face(&parts[i], x, z);
        if (height <= ceiling && height > support)
            support = height;
    }
    return __builtin_isfinite(support) ? support : __builtin_nanf("");
}

WIN HIDDEN float quarry_world_support(const unsigned char *state, float x, float z, float ceiling)
{
    Rotation body;
    Point origin;
    if (!read_pose(state, &body, &origin))
        return __builtin_nanf("");

    return support_at(body, origin, tub_rotation(state), x, z, ceiling);
}

WIN HIDDEN float quarry_local_support(const unsigned char *state, float x, float z)
{
    const Rotation body = {{0.0f, 0.0f, 0.0f}, 1.0f};
    const Point origin = {0.0f, 0.0f, 0.0f};
    return support_at(body, origin, tub_rotation(state), x, z, __builtin_inff());
}
