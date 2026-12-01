/* Quarry Side Dump discharge using the native simulation's bed and parcel APIs. */
#include <stddef.h>
#include <stdint.h>
#include "quarry_tip.h"

#define NATIVE __attribute__((ms_abi, visibility("hidden")))

typedef unsigned char Byte;

typedef struct { float x, y, z; } Vec3;
typedef struct { Vec3 xyz; float w; } Quaternion;

enum {
    WORLD_BEDS = 0xd30,
    WORLD_PARCELS = 0x1e18,
    WORLD_TRAILERS = 0x29f0,
    WORLD_TRAILER_COUNT = 0x29f8,
    WORLD_PARCELS_OVERRIDE = 0x6864,
    WORLD_SIMULATION_AUTHORITY = 0x685c,
    TRAILER_SIZE = 0x238,
    TRAILER_ID = 0x48,
    TRAILER_ID_SIZE = 0x50,
    TRAILER_ROTATION = 0x178,
    TRAILER_POSITION = 0x188,
    TRAILER_RAMP = 0x1e4,
};

extern NATIVE int quarry_side_dump_instance(const Byte *trailer);
extern NATIVE void quarry_native_drain_cell(Byte *, Byte *, size_t, float);
extern NATIVE void quarry_native_summarize_bed(Byte *, const Byte *);
extern NATIVE void quarry_native_emit_parcel(size_t *, Byte *, const Byte *);
extern const float quarry_native_material_speed_factors[] __attribute__((visibility("hidden")));
extern const float quarry_native_material_spread_factors[] __attribute__((visibility("hidden")));

/* Preserve the original angle at which dirt starts to flow (54° * 0.58). */
static const float minimum_tip = 0x1.17e0d2p-1f;

static uint64_t read_u64(const Byte *address) {
    uint64_t value;
    __builtin_memcpy(&value, address, sizeof value);
    return value;
}

static float read_float(const Byte *address) {
    float value;
    __builtin_memcpy(&value, address, sizeof value);
    return value;
}

static void put_u64(Byte *address, uint64_t value) {
    __builtin_memcpy(address, &value, sizeof value);
}

static void put_u32(Byte *address, uint32_t value) {
    __builtin_memcpy(address, &value, sizeof value);
}

static void put_float(Byte *address, float value) {
    __builtin_memcpy(address, &value, sizeof value);
}

NATIVE uint64_t quarry_side_dump_key(const Byte *trailer) {
    if (!quarry_side_dump_instance(trailer)) {
        return 0;
    }
    size_t length = read_u64(trailer + TRAILER_ID_SIZE);
    const Byte *id = (const Byte *)(uintptr_t)read_u64(trailer + TRAILER_ID);
    uint64_t hash = UINT64_C(14695981039346656037);
    for (size_t index = 0; index < length; ++index) {
        hash = (hash ^ id[index]) * UINT64_C(1099511628211);
    }
    /* Truck beds use machine indices. Parked and coupled trailers share the same save ID. */
    return hash | (UINT64_C(1) << 63);
}

NATIVE Byte *quarry_existing_bed(Byte *fleet, uint64_t key) {
    /* The stock TruckCargoFleet stores its beds in a BTreeMap<usize, Bed>. */
    Byte *node = (Byte *)(uintptr_t)read_u64(fleet + 0x1f0);
    size_t height = read_u64(fleet + 0x1f8);
    while (node) {
        uint16_t count;
        __builtin_memcpy(&count, node + 0x108a, sizeof count);
        if (count > 11 || height > 12) {
            return NULL;
        }
        size_t index = 0;
        while (index < count && read_u64(node + 8 + index * 8) < key) {
            ++index;
        }
        if (index < count && read_u64(node + 8 + index * 8) == key) {
            return node + 0x60 + index * 0x178;
        }
        if (height == 0) {
            return NULL;
        }
        node = (Byte *)(uintptr_t)read_u64(node + 0x1090 + index * 8);
        --height;
    }
    return NULL;
}

static Vec3 add(Vec3 a, Vec3 b) {
    return (Vec3){a.x + b.x, a.y + b.y, a.z + b.z};
}

static Vec3 scale(Vec3 a, float f) {
    return (Vec3){a.x * f, a.y * f, a.z * f};
}

static Vec3 cross(Vec3 a, Vec3 b) {
    return (Vec3){a.y * b.z - a.z * b.y, a.z * b.x - a.x * b.z, a.x * b.y - a.y * b.x};
}

static Vec3 rotate(Vec3 point, Quaternion rotation) {
    Vec3 twice = scale(cross(rotation.xyz, point), 2.0f);
    return add(add(point, scale(twice, rotation.w)), cross(rotation.xyz, twice));
}

static int valid_position(Vec3 point) {
    return __builtin_isfinite(point.x) && __builtin_isfinite(point.y) && __builtin_isfinite(point.z);
}

static float clamp_unit(float value) {
    if (!(value >= 0.0f)) {
        return 0.0f;
    }
    return value > 1.0f ? 1.0f : value;
}

static Byte *bed_array(Byte *bed, size_t offset, size_t count) {
    if (read_u64(bed + offset + 8) < count) {
        return NULL;
    }
    return (Byte *)(uintptr_t)read_u64(bed + offset);
}

typedef struct {
    Byte *cells[7];
    Byte *material;
    Byte *color;
    float old_cells[7];
    Byte old_material[28];
    Byte old_color[16];
} CellBackup;

static int backup_cell(Byte *bed, size_t index, CellBackup *backup) {
    for (size_t field = 0; field < 7; ++field) {
        Byte *values = bed_array(bed, 8 + field * 0x18, index + 1);
        if (!values) {
            return 0;
        }
        backup->cells[field] = values + index * sizeof(float);
        backup->old_cells[field] = read_float(backup->cells[field]);
    }
    Byte *material = bed_array(bed, 0xb0, (index + 1) * 7);
    Byte *color = bed_array(bed, 0xc8, index + 1);
    if (!material || !color) {
        return 0;
    }
    backup->material = material + index * sizeof backup->old_material;
    backup->color = color + index * sizeof backup->old_color;
    __builtin_memcpy(backup->old_material, backup->material, sizeof backup->old_material);
    __builtin_memcpy(backup->old_color, backup->color, sizeof backup->old_color);
    return 1;
}

static void restore_cell(const CellBackup *backup) {
    for (size_t index = 0; index < 7; ++index) {
        put_float(backup->cells[index], backup->old_cells[index]);
    }
    __builtin_memcpy(backup->material, backup->old_material, sizeof backup->old_material);
    __builtin_memcpy(backup->color, backup->old_color, sizeof backup->old_color);
}

static uint32_t batch_color(const Byte *batch) {
    const float r = clamp_unit(read_float(batch + 0x04));
    const float g = clamp_unit(read_float(batch + 0x08));
    const float b = clamp_unit(read_float(batch + 0x0c));
    if (r == 0.0f && g == 0.0f && b == 0.0f) {
        return 0x767d85;
    }
    return ((uint32_t)(r * 255.0f + 0.5f) << 16) |
           ((uint32_t)(g * 255.0f + 0.5f) << 8) |
           (uint32_t)(b * 255.0f + 0.5f);
}

static int emit_cell(Byte *world, Byte *bed, size_t cell, float size, Vec3 exit, Vec3 velocity) {
    CellBackup backup;
    if (!backup_cell(bed, cell, &backup)) {
        return 0;
    }
    _Alignas(16) Byte batch[0x60] = {0};
    quarry_native_drain_cell(batch, bed, cell, size);
    const float loose = read_float(batch + 0x10);
    const float bank = read_float(batch + 0x14);
    if (!batch[0] || !(loose > 0.0f) || !(bank > 0.0f)) {
        restore_cell(&backup);
        return 0;
    }

    /* Match the stock truck request shape and keep the native batch moisture and grade. */
    _Alignas(16) Byte request[0x90] = {0};
    const unsigned material = batch[0x58] < 7 ? batch[0x58] : 1;
    put_u32(request + 0x10, 1);
    put_float(request + 0x14, bank);
    put_u32(request + 0x18, 1);
    put_u32(request + 0x1c, batch_color(batch));
    put_u32(request + 0x20, 1);
    put_float(request + 0x24, read_float(batch + 0x1c));
    put_u64(request + 0x28, 2);
    __builtin_memcpy(request + 0x30, &exit, sizeof exit);
    put_float(request + 0x3c, loose);
    put_float(request + 0x40, 1.0f);
    __builtin_memcpy(request + 0x44, &velocity, sizeof velocity);
    put_float(request + 0x50, quarry_native_material_speed_factors[material]);
    put_float(request + 0x54, quarry_native_material_spread_factors[material == 2]);
    put_float(request + 0x58, clamp_unit(read_float(batch + 0x4c) / bank));
    put_float(request + 0x5c, clamp_unit(read_float(batch + 0x50) / bank));
    put_float(request + 0x60, read_float(batch + 0x54));
    request[0x65] = material;
    put_u64(request + 0x70, 1);
    put_u64(request + 0x78, 1);
    put_float(request + 0x80, 0.18f);

    size_t emitted[8] = {0};
    quarry_native_emit_parcel(emitted, world + WORLD_PARCELS, request);
    if (emitted[0] != 1) {
        restore_cell(&backup);
        return 0;
    }
    Byte summary[0x64];
    quarry_native_summarize_bed(summary, bed);
    __builtin_memcpy(bed + 0x100, summary, sizeof summary);
    return 1;
}

NATIVE void quarry_side_dump_discharge(Byte *world, float dt) {
    if (!(dt > 0.0f) || !(dt <= 0.25f) || world[WORLD_PARCELS_OVERRIDE] != 0 ||
        world[WORLD_SIMULATION_AUTHORITY] == 1) {
        return;
    }
    Byte *fleet = world + WORLD_BEDS;
    const Byte *trailers = (const Byte *)(uintptr_t)read_u64(world + WORLD_TRAILERS);
    const size_t trailer_count = read_u64(world + WORLD_TRAILER_COUNT);
    for (size_t index = 0; index < trailer_count; ++index) {
        const Byte *trailer = trailers + index * TRAILER_SIZE;
        const float progress = read_float(trailer + TRAILER_RAMP);
        if (!(progress >= 0.0f && progress <= 1.0f)) {
            continue;
        }
        const float tip = quarry_tip_radians(progress);
        if (tip < minimum_tip) {
            continue;
        }
        const uint64_t key = quarry_side_dump_key(trailer);
        Byte *bed = key ? quarry_existing_bed(fleet, key) : NULL;
        if (!bed || !(read_float(bed + 0x100) > 0.0f)) {
            continue;
        }
        Quaternion rotation;
        Vec3 origin;
        __builtin_memcpy(&rotation, trailer + TRAILER_ROTATION, sizeof rotation);
        __builtin_memcpy(&origin, trailer + TRAILER_POSITION, sizeof origin);
        if (!valid_position(origin) || !valid_position(rotation.xyz) || !__builtin_isfinite(rotation.w)) {
            continue;
        }
        const size_t cells = read_u64(bed + 0x10);
        const Byte *volumes = bed_array(bed, 8, cells);
        if (!volumes || cells > 4096) {
            continue;
        }
        size_t cell = cells;
        float largest = 0.0f;
        for (size_t candidate = 0; candidate < cells; ++candidate) {
            const float available = read_float(volumes + candidate * sizeof(float));
            if (available > largest) {
                largest = available;
                cell = candidate;
            }
        }
        if (cell == cells) {
            continue;
        }
        /* Start outside the moving spill rail, clear of the tub wall and running gear. */
        const QuarryTipHalfRotation swing = quarry_tip_half_rotation(tip);
        const Quaternion tub = {{0.0f, 0.0f, swing.sine}, swing.cosine};
        const Vec3 from_hinge = {-1.31f-QUARRY_HINGE_X, 3.112f-QUARRY_HINGE_Y, 0.0f};
        const Vec3 offset = {QUARRY_HINGE_X-0.22f, QUARRY_HINGE_Y+0.08f, 0.0f};
        const Vec3 exit = add(origin, rotate(add(offset, rotate(from_hinge, tub)), rotation));
        const Vec3 velocity = rotate((Vec3){-1.0f, -0.50f, 0.0f}, rotation);
        emit_cell(world, bed, cell, 2.6f * dt, exit, velocity);
    }
}
