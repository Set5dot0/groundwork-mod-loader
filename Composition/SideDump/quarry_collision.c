#define QUARRY_ANIMATED_TUB 1
/* Collision for independently purchased Quarry Side Dump trailers. */
#include <stddef.h>
#include <stdint.h>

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

#ifndef QUARRY_ANIMATED_TUB
#define QUARRY_ANIMATED_TUB 0
#endif

#if QUARRY_ANIMATED_TUB
HIDDEN const float quarry_tub_total_radians = 0x1.e28c74p-1f;
#endif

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

#if QUARRY_ANIMATED_TUB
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
    if (!__builtin_isfinite(progress) || progress > 1.0f)
        progress = 1.0f;
    if (progress < 0.0f)
        progress = 0.0f;
    float half_angle = (1.0f-progress) * (quarry_tub_total_radians*0.5f);
    float squared = half_angle*half_angle;
    /* Taylor terms are sufficient over 0..27 degrees and avoid a CRT dependency. */
    float sine = half_angle * (1.0f + squared*(-1.0f/6.0f + squared*(1.0f/120.0f - squared/5040.0f)));
    float cosine = 1.0f + squared*(-1.0f/2.0f + squared*(1.0f/24.0f - squared/720.0f));
    return (Rotation){{0.0f, 0.0f, sine}, cosine};
}
#endif

WIN HIDDEN NativeParts *quarry_layout_boxes(NativeParts *result, const unsigned char *state)
{
    Rotation rotation;
    Point translation;
    __builtin_memcpy(&rotation, state + 0x178, sizeof rotation);
    __builtin_memcpy(&translation, state + 0x188, sizeof translation);
    if (!finite(translation) || !finite(rotation.imaginary) || !__builtin_isfinite(rotation.w)) {
        *result = (NativeParts){0, (NativeBox *)(uintptr_t)4, 0};
        return result;
    }

    /* Low frame, tub floor, right and left walls, front and rear walls.
       The upper walls are conservative upright rest-pose envelopes. */
    static const Point centers[] = {
        {0, 1.27f, 0.25f}, {0, 1.60f, -0.10f}, {1.20f, 2.47f, -0.10f},
        {-1.20f, 2.47f, -0.10f}, {0, 2.47f, 4.70f}, {0, 2.47f, -4.90f},
    };
    static const Point extents[] = {
        {1.22f, 0.19f, 5.72f}, {1.15f, 0.11f, 4.92f}, {0.12f, 0.75f, 4.92f},
        {0.12f, 0.75f, 4.92f}, {1.12f, 0.75f, 0.12f}, {1.12f, 0.75f, 0.12f},
    };
    const size_t count = sizeof centers / sizeof centers[0];
    NativeBox *parts = quarry_native_allocate(NULL, 0, count*sizeof *parts);
    if (!parts)
        quarry_native_oom(4, count*sizeof *parts);
#if QUARRY_ANIMATED_TUB
    const Point hinge = {-1.05f, 1.59f, 0.0f};
    Rotation bed = tub_rotation(state);
    Rotation tipped_world = compose(rotation, bed);
#endif
    for (size_t i = 0; i < count; ++i) {
        Point center = centers[i];
        Rotation orientation = rotation;
#if QUARRY_ANIMATED_TUB
        if (i != 0) {
            center = transform(subtract(center, hinge), bed, hinge);
            orientation = tipped_world;
        }
#endif
        parts[i] = (NativeBox){
            .kind = 1,
            .center = transform(center, rotation, translation),
            .rotation = orientation,
            .half_size = extents[i],
        };
    }
    *result = (NativeParts){count, parts, count};
    return result;
}
