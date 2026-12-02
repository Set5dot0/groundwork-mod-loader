/* Body-fixed hopper shell, fifth-wheel clearance and moving discharge gate. */
#include <stddef.h>
#include <stdint.h>
#include "hopper_geometry.h"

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

HIDDEN const float quarry_tub_total_radians = 0.0f; /* Native platform-ramp meshes stay level. */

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

typedef struct {
    Point center;
    Point half_size;
} BoxPlacement;

#define COUNT_OF(values) (sizeof (values) / sizeof *(values))

#define FRAME_PAIR(x, y, z, hx, hy, hz) \
    {{-(x), (y), (z)}, {(hx), (hy), (hz)}}, \
    {{ (x), (y), (z)}, {(hx), (hy), (hz)}}

/* Rails, caps, and discrete crossmembers from the stock-fit Quarry model.
   Clip their bounds to the previous chassis envelope at the fifth wheel so
   the existing tractor clearance is preserved. */
static const BoxPlacement frame_parts[] = {
    /* Donor steel outside the shaft clearance (-3.12 < z < 3.35). */
    FRAME_PAIR(.54f, 1.24f, -4.19f, .095f, .16f, 1.07f),
    FRAME_PAIR(.54f, 1.405f, -4.19f, .1225f, .019f, 1.07f),
    {{0,1.37f,-5.13f},{1.185f,.06f,.11f}},
    {{.135f,1.37f,-3.94f},{1.06f,.06f,.16f}},
    {{0,1.14325f,-5.30f},{1.22f,.06325f,.075f}},
    FRAME_PAIR(.54f,1.63f,4.615f,.1225f,.03f,1.265f),
    {{.135f,1.6125f,3.495f},{1.06f,.0125f,.145f}},
    {{0,1.6125f,4.00f},{1.185f,.0125f,.11f}},
    {{0,1.6125f,4.95f},{1.185f,.0125f,.11f}},
    {{0,1.6225f,5.76f},{.835f,.0225f,.12f}},

    /* Full-length side girders, discharge rollers and blade stops. */
    FRAME_PAIR(1.145f,1.594f,.10f,.051f,.134f,4.99f),
    FRAME_PAIR(.607f,.7695f,1.f,.0665f,.0745f,1.28f),
    {{0,.826f,-.174f},{.58f,.0305f,.0385f}},
    {{0,.826f,.994f},{.58f,.0305f,.0385f}},
    {{0,.771f,2.242f},{.64f,.0585f,.044f}},
};
#undef FRAME_PAIR


/* The lower longitudinal walls flare rapidly. Short solid strips follow
 * each slope and taper without placing a solid floor across the throat. */
typedef struct {
    BoxPlacement bounds;
    Rotation tilt;
} ShellPanel;

static const ShellPanel shell[] = {
    {{{-0.560000f, 0.890000f, 0.395500f}, {0.035000f, 0.106489f, 0.810500f}}, {{0.000000f, 0.000000f, 0.207591f}, 0.978216f}},
    {{{0.560000f, 0.890000f, 0.395500f}, {0.035000f, 0.106489f, 0.810500f}}, {{-0.000000f, -0.000000f, -0.207591f}, 0.978216f}},
    {{{0.000000f, 0.890000f, -0.395000f}, {0.600000f, 0.316423f, 0.035000f}}, {{-0.595060f, -0.000000f, -0.000000f}, 0.803681f}},
    {{{0.000000f, 0.890000f, 1.186000f}, {0.600000f, 0.251261f, 0.035000f}}, {{0.561261f, 0.000000f, 0.000000f}, 0.827639f}},
    {{{-0.640000f, 1.070000f, 0.326500f}, {0.035000f, 0.106489f, 1.331500f}}, {{0.000000f, 0.000000f, 0.207591f}, 0.978216f}},
    {{{0.640000f, 1.070000f, 0.326500f}, {0.035000f, 0.106489f, 1.331500f}}, {{-0.000000f, -0.000000f, -0.207591f}, 0.978216f}},
    {{{0.000000f, 1.070000f, -0.985000f}, {0.680000f, 0.316423f, 0.035000f}}, {{-0.595060f, -0.000000f, -0.000000f}, 0.803681f}},
    {{{0.000000f, 1.070000f, 1.638000f}, {0.680000f, 0.251261f, 0.035000f}}, {{0.561261f, 0.000000f, 0.000000f}, 0.827639f}},
    {{{-0.720000f, 1.250000f, 0.257500f}, {0.035000f, 0.106489f, 1.852500f}}, {{0.000000f, 0.000000f, 0.207591f}, 0.978216f}},
    {{{0.720000f, 1.250000f, 0.257500f}, {0.035000f, 0.106489f, 1.852500f}}, {{-0.000000f, -0.000000f, -0.207591f}, 0.978216f}},
    {{{0.000000f, 1.250000f, -1.575000f}, {0.760000f, 0.316423f, 0.035000f}}, {{-0.595060f, -0.000000f, -0.000000f}, 0.803681f}},
    {{{0.000000f, 1.250000f, 2.090000f}, {0.760000f, 0.251261f, 0.035000f}}, {{0.561261f, 0.000000f, 0.000000f}, 0.827639f}},
    {{{-0.800000f, 1.430000f, 0.188500f}, {0.035000f, 0.106489f, 2.373500f}}, {{0.000000f, 0.000000f, 0.207591f}, 0.978216f}},
    {{{0.800000f, 1.430000f, 0.188500f}, {0.035000f, 0.106489f, 2.373500f}}, {{-0.000000f, -0.000000f, -0.207591f}, 0.978216f}},
    {{{0.000000f, 1.430000f, -2.165000f}, {0.840000f, 0.316423f, 0.035000f}}, {{-0.595060f, -0.000000f, -0.000000f}, 0.803681f}},
    {{{0.000000f, 1.430000f, 2.542000f}, {0.840000f, 0.251261f, 0.035000f}}, {{0.561261f, 0.000000f, 0.000000f}, 0.827639f}},
    {{{-0.880000f, 1.610000f, 0.119500f}, {0.035000f, 0.106489f, 2.894500f}}, {{0.000000f, 0.000000f, 0.207591f}, 0.978216f}},
    {{{0.880000f, 1.610000f, 0.119500f}, {0.035000f, 0.106489f, 2.894500f}}, {{-0.000000f, -0.000000f, -0.207591f}, 0.978216f}},
    {{{0.000000f, 1.610000f, -2.755000f}, {0.920000f, 0.316423f, 0.035000f}}, {{-0.595060f, -0.000000f, -0.000000f}, 0.803681f}},
    {{{0.000000f, 1.610000f, 2.994000f}, {0.920000f, 0.251261f, 0.035000f}}, {{0.561261f, 0.000000f, 0.000000f}, 0.827639f}},
    {{{-0.946000f, 1.758000f, 0.086500f}, {0.035000f, 0.071561f, 3.346500f}}, {{0.000000f, 0.000000f, 0.209154f}, 0.977883f}},
    {{{0.946000f, 1.758000f, 0.086500f}, {0.035000f, 0.071561f, 3.346500f}}, {{-0.000000f, -0.000000f, -0.209154f}, 0.977883f}},
    {{{0.000000f, 1.758000f, -3.240000f}, {0.986000f, 0.206655f, 0.035000f}}, {{-0.594995f, -0.000000f, -0.000000f}, 0.803730f}},
    {{{0.000000f, 1.758000f, 3.413000f}, {0.986000f, 0.209527f, 0.035000f}}, {{0.596740f, 0.000000f, 0.000000f}, 0.802435f}},
    {{{-0.998000f, 1.874000f, 0.089500f}, {0.035000f, 0.071561f, 3.729500f}}, {{0.000000f, 0.000000f, 0.209154f}, 0.977883f}},
    {{{0.998000f, 1.874000f, 0.089500f}, {0.035000f, 0.071561f, 3.729500f}}, {{-0.000000f, -0.000000f, -0.209154f}, 0.977883f}},
    {{{0.000000f, 1.874000f, -3.620000f}, {1.038000f, 0.206655f, 0.035000f}}, {{-0.594995f, -0.000000f, -0.000000f}, 0.803730f}},
    {{{0.000000f, 1.874000f, 3.799000f}, {1.038000f, 0.209527f, 0.035000f}}, {{0.596740f, 0.000000f, 0.000000f}, 0.802435f}},
    {{{-1.050000f, 1.990000f, 0.092500f}, {0.035000f, 0.071561f, 4.112500f}}, {{0.000000f, 0.000000f, 0.209154f}, 0.977883f}},
    {{{1.050000f, 1.990000f, 0.092500f}, {0.035000f, 0.071561f, 4.112500f}}, {{-0.000000f, -0.000000f, -0.209154f}, 0.977883f}},
    {{{0.000000f, 1.990000f, -4.000000f}, {1.090000f, 0.206655f, 0.035000f}}, {{-0.594995f, -0.000000f, -0.000000f}, 0.803730f}},
    {{{0.000000f, 1.990000f, 4.185000f}, {1.090000f, 0.209527f, 0.035000f}}, {{0.596740f, 0.000000f, 0.000000f}, 0.802435f}},
    {{{-1.102000f, 2.106000f, 0.095500f}, {0.035000f, 0.071561f, 4.495500f}}, {{0.000000f, 0.000000f, 0.209154f}, 0.977883f}},
    {{{1.102000f, 2.106000f, 0.095500f}, {0.035000f, 0.071561f, 4.495500f}}, {{-0.000000f, -0.000000f, -0.209154f}, 0.977883f}},
    {{{0.000000f, 2.106000f, -4.380000f}, {1.142000f, 0.206655f, 0.035000f}}, {{-0.594995f, -0.000000f, -0.000000f}, 0.803730f}},
    {{{0.000000f, 2.106000f, 4.571000f}, {1.142000f, 0.209527f, 0.035000f}}, {{0.596740f, 0.000000f, 0.000000f}, 0.802435f}},
    {{{-1.154000f, 2.222000f, 0.098500f}, {0.035000f, 0.071561f, 4.878500f}}, {{0.000000f, 0.000000f, 0.209154f}, 0.977883f}},
    {{{1.154000f, 2.222000f, 0.098500f}, {0.035000f, 0.071561f, 4.878500f}}, {{-0.000000f, -0.000000f, -0.209154f}, 0.977883f}},
    {{{0.000000f, 2.222000f, -4.760000f}, {1.194000f, 0.206655f, 0.035000f}}, {{-0.594995f, -0.000000f, -0.000000f}, 0.803730f}},
    {{{0.000000f, 2.222000f, 4.957000f}, {1.194000f, 0.209527f, 0.035000f}}, {{0.596740f, 0.000000f, 0.000000f}, 0.802435f}},
    {{{-1.205000f, 2.865000f, 0.100000f}, {0.035000f, 0.593534f, 5.080000f}}, {{0.000000f, 0.000000f, 0.021353f}, 0.999772f}},
    {{{1.205000f, 2.865000f, 0.100000f}, {0.035000f, 0.593534f, 5.080000f}}, {{-0.000000f, -0.000000f, -0.021353f}, 0.999772f}},
    {{{0.000000f, 2.865000f, -4.960000f}, {1.245000f, 0.593085f, 0.035000f}}, {{-0.008546f, -0.000000f, -0.000000f}, 0.999963f}},
    {{{0.000000f, 2.865000f, 5.160000f}, {1.245000f, 0.593085f, 0.035000f}}, {{0.008546f, 0.000000f, 0.000000f}, 0.999963f}},
};
static const float platform_front=2.885f;
#define TRAILER_WALK_BOX UINT32_C(0x47574454)
enum { box_count=COUNT_OF(frame_parts)+COUNT_OF(shell)+1 };

static float gate_travel(const unsigned char *state)
{
    float progress;
    __builtin_memcpy(&progress, state+0x1e4, sizeof progress);
    return hopper_travel(progress);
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

static size_t write_boxes(NativeBox *parts, Rotation body, Point origin, float travel, float front)
{
    size_t next=0;
    const Rotation identity={{0,0,0},1};
    for (size_t i=0; i<box_count; ++i) {
        BoxPlacement box;
        Rotation tilt=identity;
        if (i < COUNT_OF(frame_parts)) box=frame_parts[i];
        else if (i < COUNT_OF(frame_parts)+COUNT_OF(shell)) {
            const ShellPanel panel=shell[i-COUNT_OF(frame_parts)];
            box=panel.bounds;
            tilt=panel.tilt;
            /* The nose overhang has no machine contacts inside the hitch
             * approach. Its front bulkhead remains fully solid on foot. */
            if (tilt.imaginary.x != 0 && __builtin_isfinite(front) &&
                box.center.z+__builtin_fabsf(2.0f*tilt.imaginary.x*tilt.w)*box.half_size.y > front)
                continue;
        } else box=(BoxPlacement){{0,HOPPER_GATE_CENTER_Y,HOPPER_GATE_CENTER_Z+travel},
                                  {.56f,.0205f,HOPPER_GATE_HALF_LENGTH}};
        if (!clip_front(&box,front)) continue;
        parts[next++]=(NativeBox){.kind=1,.reserved={TRAILER_WALK_BOX},
            .center=transform(box.center,body,origin),.rotation=compose(body,tilt),.half_size=box.half_size};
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
    const size_t length = write_boxes(parts, body, origin, gate_travel(state), front);
    *result = (NativeParts){box_count, parts, length};
    return result;
}

/* The player stands on upward, walkable faces of the same oriented boxes
   that block movement. A vertical line intersects each upper face in world
   space, so pitching or lowering the trailer moves the floor with the mesh. */
static float upper_face(const NativeBox *box, float x, float z)
{
    const Point zero={0,0,0};
    const Point basis[]={{1,0,0},{0,1,0},{0,0,1}};
    const float extent[]={box->half_size.x,box->half_size.y,box->half_size.z};
    const Point offset={x-box->center.x,0,z-box->center.z};
    float lower=-__builtin_inff(), upper=__builtin_inff(), normal_y=0;
    for (unsigned i=0; i<3; ++i) {
        const Point axis=transform(basis[i],box->rotation,zero);
        const float projected=dot(offset,axis);
        if (__builtin_fabsf(axis.y)<0.00001f) {
            if (__builtin_fabsf(projected)>extent[i]) return -__builtin_inff();
            continue;
        }
        const float midpoint=-projected/axis.y;
        const float reach=extent[i]/__builtin_fabsf(axis.y);
        if (midpoint-reach>lower) lower=midpoint-reach;
        if (midpoint+reach<upper) {
            upper=midpoint+reach;
            normal_y=__builtin_fabsf(axis.y);
        }
    }
    return lower<=upper && normal_y>=0.55f ? box->center.y+upper : -__builtin_inff();
}

static float support_at(Rotation body, Point origin, float travel, float x, float z, float ceiling)
{
    const float dx = x - origin.x;
    const float dz = z - origin.z;
    if (!__builtin_isfinite(x) || !__builtin_isfinite(z) || dx*dx + dz*dz > 49.0f)
        return __builtin_nanf("");

    NativeBox parts[box_count];
    const float front = __builtin_isfinite(ceiling) ? __builtin_inff() : platform_front;
    const size_t count = write_boxes(parts, body, origin, travel, front);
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

    return support_at(body, origin, gate_travel(state), x, z, ceiling);
}

WIN HIDDEN float quarry_local_support(const unsigned char *state, float x, float z)
{
    const Rotation body = {{0.0f, 0.0f, 0.0f}, 1.0f};
    const Point origin = {0.0f, 0.0f, 0.0f};
    return support_at(body, origin, gate_travel(state), x, z, __builtin_inff());
}
