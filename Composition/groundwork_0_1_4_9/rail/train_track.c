#include <stddef.h>
#include <stdint.h>
#include "train_marker.h"

#define WIN __attribute__((ms_abi, visibility("hidden")))
#define HIDDEN __attribute__((visibility("hidden")))

typedef struct {
    float x, y, z;
} Point;

typedef struct {
    uint32_t kind;
    uint32_t reserved[3];
    Point center;
    float rotation[4];
    Point half_size;
    uint32_t tail;
} NativeBox;

typedef struct {
    size_t capacity;
    NativeBox *parts;
    size_t length;
} NativeParts;

typedef struct {
    Point center;
    float rotation[4];
    Point half_size;
    float reach_x, reach_z;
} TrackBox;

typedef struct {
    const TrackBox *boxes;
    size_t count;
    float max_x;
} TrackGeometry;

/* The native collector takes the authored-map object within the simulation. */
typedef struct {
    uint8_t prefix[0x270];
    uintptr_t id_capacity;
    const char *id;
    size_t id_length;
} AuthoredMap;

_Static_assert(sizeof(NativeBox) == 0x3c, "native collision entry size");
_Static_assert(offsetof(NativeBox, center) == 0x10, "native collision center");
_Static_assert(offsetof(NativeBox, rotation) == 0x1c, "native collision rotation");
_Static_assert(offsetof(NativeBox, half_size) == 0x2c, "native collision extent");
_Static_assert(offsetof(AuthoredMap, id) == 0x278, "authored map identifier");

#include "train_track_geometry.h"
#include "train_loading_stop_geometry.h"
#include "train_road_deck_geometry.h"

extern WIN uintptr_t train_native_collect_track_parts(NativeParts *, const AuthoredMap *,
                                                     uint64_t, float, const void *, uint8_t);
extern WIN void train_native_reserve_track_parts(NativeParts *, size_t length,
                                                size_t extra, size_t alignment,
                                                size_t element_size);

static int map_has_id(const AuthoredMap *map, const char id[41])
{
    if (map->id_capacity == (UINT64_C(1) << 63) || map->id_length != 40 || !map->id)
        return 0;
    for (size_t offset = 0; offset < 40; ++offset)
        if (map->id[offset] != id[offset]) return 0;
    return 1;
}

static int map_has_earthwork(const AuthoredMap *map)
{
    return map_has_id(map, "map-f0a56411-9e31-5c28-9ec2-1e5212a93afd");
}

static int map_has_loading_stops(const AuthoredMap *map)
{
    return map_has_id(map, "map-7cde0c7b-fd83-5c39-b647-661e97abc8a8") ||
           map_has_id(map, "map-d440dd54-b644-5782-81d3-14e2db0b5258") ||
           map_has_earthwork(map);
}

static TrackGeometry geometry_for(const AuthoredMap *map)
{
    for (size_t index = 0; index < sizeof(track_maps) / sizeof(track_maps[0]); ++index)
        if (map_has_id(map, track_maps[index].id)) return track_geometry(track_maps[index].route);
    return (TrackGeometry){0};
}

/* The train uses exact scales as model and animation identifiers. The game's
   authored-map cache must not retain the original stock train at these points. */
WIN int train_skip_native_marker(const void *record, const AuthoredMap *map)
{
    const uint8_t *entity = record;
    const char *name = *(const char *const *)(entity + 0x30);
    static const char asset[] = "megacity-vehicles-train-01";
    if (*(const size_t *)(entity + 0x38) != sizeof(asset)-1 || !name)
        return 0;
    for (size_t i = 0; i < sizeof(asset)-1; ++i)
        if (name[i] != asset[i]) return 0;
    uint32_t scale = *(const uint32_t *)(entity + 0x14c);
    if (scale & (TRAIN_SCALE_STEP - 1)) return 0;
    TrackGeometry track = geometry_for(map);
    if (track.boxes == flat_freight_parts)
        return scale >= TRAIN_SCALE_FIRST && scale <= TRAIN_SCALE_LAST;
    if (track.boxes == loop_parts)
        return scale >= LOOP_SCALE_FIRST && scale <= LOOP_SCALE_LAST;
    if (track.boxes == mountain_parts)
        return scale >= MOUNTAIN_SCALE_FIRST && scale <= MOUNTAIN_SCALE_LAST;
    if (track.boxes == perimeter_parts)
        return (scale >= PERIMETER_SCALE_FIRST && scale <= PERIMETER_SCALE_LAST) ||
               (scale >= FREIGHT_BODY_FIRST && scale <= FREIGHT_PART_LAST) ||
               (scale >= FREIGHT_STEAM_FIRST && scale <= FREIGHT_STEAM_LAST) ||
               ((scale == LOADING_WEST_SCALE || scale == LOADING_EAST_SCALE) && map_has_loading_stops(map));
    return 0;
}

static size_t first_near_x(const TrackGeometry *track, float minimum)
{
    size_t first = 0, end = track->count;
    while (first < end) {
        size_t middle = first + (end - first) / 2;
        if (track->boxes[middle].center.x < minimum)
            first = middle + 1;
        else
            end = middle;
    }
    return first;
}

static int within_query(const TrackBox *box, float x, float z, float radius)
{
    return __builtin_fabsf(box->center.x - x) <= radius + box->reach_x &&
           __builtin_fabsf(box->center.z - z) <= radius + box->reach_z;
}

static int is_walking_deck(const TrackBox *box)
{
    /* The generator emits a 5.54 m wide, 0.17 m thick walking deck
       for every span, separate from its rails and structural members. */
    return box->half_size.x == 2.77f && box->half_size.y == .085f;
}

static int top_height(const TrackBox *box, float x, float z, float footprint, float *height)
{
    if (!within_query(box, x, z, footprint))
        return 0;

    float qx = box->rotation[0], qy = box->rotation[1];
    float qz = box->rotation[2], qw = box->rotation[3];
    float dx = x - box->center.x, dz = z - box->center.z;
    float up_x = 2*(qx*qy - qw*qz);
    float up_y = 1 - 2*(qx*qx + qz*qz);
    float up_z = 2*(qy*qz + qw*qx);
    if (up_y < .9f)
        return 0;

    /* Intersect the vertical landing ray with the deck's top face. */
    float dy = (box->half_size.y - up_x*dx - up_z*dz) / up_y;
    float right = (1 - 2*(qy*qy + qz*qz))*dx + 2*(qx*qy + qw*qz)*dy
                  + 2*(qx*qz - qw*qy)*dz;
    float forward = 2*(qx*qz + qw*qy)*dx + 2*(qy*qz - qw*qx)*dy
                    + (1 - 2*(qx*qx + qy*qy))*dz;
    if (__builtin_fabsf(right) > box->half_size.x + footprint ||
        __builtin_fabsf(forward) > box->half_size.z + footprint)
        return 0;
    *height = box->center.y + dy;
    return 1;
}

static int surveyed_surface(TrackGeometry track, float x, float z, float ceiling, float *top)
{
    size_t first = first_near_x(&track, x - track.max_x);
    size_t end = first_near_x(&track, x + track.max_x);
    int found = 0;
    for (size_t index = first; index < end; ++index) {
        float candidate;
        if (top_height(&track.boxes[index], x, z, 0, &candidate) &&
            candidate >= *top && candidate <= ceiling) {
            *top = candidate;
            found = 1;
        }
    }
    return found;
}

HIDDEN int train_bridge_exit_floor(const void *simulation, float x, float z,
                                  float rail_y, float *floor_y)
{
    const size_t authored_map_offset = 0x2430;
    const AuthoredMap *map = (const void *)((const uint8_t *)simulation + authored_map_offset);
    const TrackGeometry track = geometry_for(map);
    size_t first = first_near_x(&track, x - track.max_x);
    size_t end = first_near_x(&track, x + track.max_x);
    int found = 0;
    float top = rail_y - 1.0f;
    for (size_t index = first; index < end; ++index) {
        float candidate;
        if (is_walking_deck(&track.boxes[index]) &&
            top_height(&track.boxes[index], x, z, 0, &candidate) &&
            candidate > top && candidate <= rail_y + .25f) {
            top = candidate;
            found = 1;
        }
    }
    if (found)
        *floor_y = top + .01f;
    return found;
}

/* Native walking and the surveyed renderer use world-space X/Z. The compact
   points in a section are local millimetres, including the crossfall. */
typedef struct {
    unsigned route;
    Point origin;
    float min_x, max_x, min_z, max_z;
    unsigned vertices, faces, count, max_face_x;
} BedChunk;
#include "train_ballast_geometry.h"

static int face_min_x(const int16_t (*vertices)[3], const uint16_t face[3])
{
    int a = vertices[face[0]][0], b = vertices[face[1]][0], c = vertices[face[2]][0];
    return a < b ? (a < c ? a : c) : (b < c ? b : c);
}

static int bed_edge(const int16_t *a, const int16_t *b, float x, float z, float *height)
{
    float dx = b[0]-a[0], dz = b[2]-a[2];
    float length_sq = dx*dx+dz*dz;
    if (length_sq < .01f) return 0;
    float t = ((x-a[0])*dx+(z-a[2])*dz)/length_sq;
    if (t < 0) t = 0;
    if (t > 1) t = 1;
    dx = x-(a[0]+dx*t);
    dz = z-(a[2]+dz*t);
    if (dx*dx+dz*dz > 25*25) return 0;
    *height = a[1]+(b[1]-a[1])*t;
    return 1;
}

static int ballast_top(int route, float x, float z, float ceiling, float *top)
{
    int found = 0;
    for (size_t n = 0; n < sizeof(bed_chunks)/sizeof(bed_chunks[0]); ++n) {
        const BedChunk *chunk = &bed_chunks[n];
        if ((int)chunk->route != route || x < chunk->min_x-.025f || x > chunk->max_x+.025f ||
            z < chunk->min_z-.025f || z > chunk->max_z+.025f)
            continue;
        float px = (x - chunk->origin.x)*1000, pz = (z - chunk->origin.z)*1000;
        const int16_t (*vertices)[3] = bed_vertices + chunk->vertices;
        const uint16_t (*faces)[3] = bed_faces + chunk->faces;
        size_t first = 0, end = chunk->count;
        while (first < end) {
            size_t mid = first + (end-first)/2;
            if (face_min_x(vertices, faces[mid]) < px-chunk->max_face_x-26) first = mid+1;
            else end = mid;
        }
        for (size_t i=first; i < chunk->count; ++i) {
            const uint16_t *face = faces[i];
            if (face_min_x(vertices, face) > px+26) break;
            const int16_t *a=vertices[face[0]], *b=vertices[face[1]], *c=vertices[face[2]];
            float ux = b[0]-a[0], uz = b[2]-a[2], vx = c[0]-a[0], vz = c[2]-a[2];
            float dx = px-a[0], dz = pz-a[2];
            float determinant = ux*vz-uz*vx;
            if (__builtin_fabsf(determinant) < .01f) continue;
            float u = (dx*vz-dz*vx)/determinant, v = (ux*dz-uz*dx)/determinant;
            float mm = a[1]+u*(b[1]-a[1])+v*(c[1]-a[1]);
            if ((u < 0 || v < 0 || u+v > 1) &&
                !bed_edge(a,b,px,pz,&mm) && !bed_edge(b,c,px,pz,&mm) && !bed_edge(c,a,px,pz,&mm))
                continue;
            float h = chunk->origin.y + mm*.001f;
            if (h >= *top && h <= ceiling) {
                *top = h;
                found = 1;
            }
        }
    }
    return found;
}

/* Only freight-map families have these five authored cars. The older flat
   shuttle marker represents a different train, and stock maps have none. */
HIDDEN int train_freight_route(const void *simulation)
{
    const AuthoredMap *map = (const void *)((const uint8_t *)simulation + 0x2430);
    TrackGeometry track = geometry_for(map);
    if (track.boxes == flat_freight_parts) return 0;
    if (track.boxes == loop_parts) return 1;
    if (track.boxes == mountain_parts) return 2;
    if (track.boxes == perimeter_parts) return 3;
    return -1;
}

static int bed_route(const TrackGeometry *track, const AuthoredMap *map)
{
    if (track->boxes == loop_parts) return 0;
    if (track->boxes == mountain_parts) return 1;
    if (track->boxes == perimeter_parts) return map_has_earthwork(map) ? 4 : 2;
    /* Only the Quarry Track flat map renders our detailed six-metre panel.
       The flat stock railway maps retain their native track model. */
    if (track->boxes == flat_freight_parts &&
        map->id_length == 40 && map->id[4] == 'f') return 3;
    return -1;
}

/* The native pedestrian update samples terrain, even after a vehicle queried
   these OBBs. Check only the deck, rail and sleeper bands made by
   build_track_colliders.py; truss chords and bridge piers are not floors. */
HIDDEN int train_walking_floor(const void *simulation, float x, float z,
                              float previous_y, float current_y, int was_grounded,
                              float *floor_y)
{
    const AuthoredMap *map = (const void *)((const uint8_t *)simulation + 0x2430);
    const TrackGeometry track = geometry_for(map);
    if (!track.count)
        return 0;

    /* The flat test maps expose both terrain-relative and world-height
       coordinates to the stock walking hook. Their rail survey is at 64 m. */
    float datum = previous_y < 32.0f &&
        (track.boxes == flat_drive_parts || track.boxes == flat_freight_parts) ? 64.0f : 0.0f;
    const float rail_footprint = .14f;
    float top = current_y + datum - (was_grounded ? .08f : .012f);
    float highest_step = previous_y + datum + (was_grounded ? .34f : .025f);
    const float margin = track.max_x + rail_footprint;
    size_t first = first_near_x(&track, x - margin);
    size_t end = first_near_x(&track, x + margin);
    const int route = bed_route(&track, map);
    int found = ballast_top(route, x, z, highest_step, &top);
    found |= surveyed_surface(road_deck_geometry((unsigned)route), x, z, highest_step, &top);
    if (map_has_loading_stops(map))
        found |= surveyed_surface(loading_deck_geometry(), x, z, highest_step, &top);
    for (size_t index = first; index < end; ++index) {
        const TrackBox *box = &track.boxes[index];
        int rail = box->half_size.x == .0525f && box->half_size.y == .081f;
        int sleeper = box->half_size.x == 1.03f && box->half_size.y == .08f;
        float candidate;
        if ((rail || sleeper || is_walking_deck(box)) &&
            top_height(box, x, z, rail ? rail_footprint : 0.0f, &candidate) &&
            candidate >= top && candidate <= highest_step) {
            top = candidate;
            found = 1;
        }
    }
    if (found)
        *floor_y = top - datum + .003f;
    return found;
}

HIDDEN int train_step_exit_floor(const void *simulation, float x, float z,
                               float rail_y, float *floor_y)
{
    if (train_bridge_exit_floor(simulation, x, z, rail_y, floor_y))
        return 1;
    return train_walking_floor(simulation, x, z, rail_y + .08f, rail_y - 2.10f, 1, floor_y);
}

static void append_geometry(NativeParts *parts, const TrackGeometry *track, uint64_t xz_bits, float radius)
{
    if (!track->count)
        return;

    union { uint64_t bits; float coordinates[2]; } at = {.bits = xz_bits};
    float x = at.coordinates[0], z = at.coordinates[1];
    if (!__builtin_isfinite(x) || !__builtin_isfinite(z))
        return;
    if (!__builtin_isfinite(radius))
        radius = 10000.0f;
    if (radius < 0)
        radius = 0;

    /* Include boxes whose corners can reach the query, including joints. */
    const float margin = radius + track->max_x;
    size_t first = first_near_x(track, x - margin);
    size_t end = first_near_x(track, x + margin);
    size_t count = 0;
    for (size_t index = first; index < end; ++index)
        count += within_query(&track->boxes[index], x, z, radius);
    if (!count)
        return;
    if (count > parts->capacity - parts->length)
        train_native_reserve_track_parts(parts, parts->length, count, 4, sizeof(NativeBox));

    for (size_t index = first; index < end; ++index) {
        const TrackBox *box = &track->boxes[index];
        if (!within_query(box, x, z, radius))
            continue;
        parts->parts[parts->length++] = (NativeBox){
            .kind = 1,
            .center = box->center,
            .rotation = {box->rotation[0], box->rotation[1], box->rotation[2], box->rotation[3]},
            .half_size = box->half_size,
        };
    }
}

void HIDDEN train_append_track_parts(NativeParts *parts, const AuthoredMap *map,
                                     uint64_t xz_bits, float radius)
{
    TrackGeometry track = geometry_for(map);
    append_geometry(parts, &track, xz_bits, radius);
    TrackGeometry road = road_deck_geometry((unsigned)bed_route(&track, map));
    append_geometry(parts, &road, xz_bits, radius);
    if (map_has_loading_stops(map)) {
        TrackGeometry loading = loading_deck_geometry(), fixtures = loading_fixtures_geometry();
        append_geometry(parts, &loading, xz_bits, radius);
        append_geometry(parts, &fixtures, xz_bits, radius);
    }
}

void HIDDEN train_append_vehicle_banks(NativeParts *parts, const void *sim, uint64_t xz_bits)
{
    const AuthoredMap *map = (const void *)((const uint8_t *)sim + 0x2430);
    TrackGeometry track = geometry_for(map);
    /* Construct table pointers through RIP-relative code. The game's base
       relocation table does not contain entries for the custom rail payload. */
    TrackGeometry bank = vehicle_bed_geometry((unsigned)bed_route(&track, map));
    append_geometry(parts, &bank, xz_bits, 18.0f);
}

WIN uintptr_t train_collect_track_parts(NativeParts *parts, const AuthoredMap *map,
                                        uint64_t xz_bits, float radius,
                                        const void *moving, uint8_t include_filtered)
{
    uintptr_t result = train_native_collect_track_parts(parts, map, xz_bits, radius,
                                                       moving, include_filtered);
    train_append_track_parts(parts, map, xz_bits, radius);
    return result;
}
