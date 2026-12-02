#include <stddef.h>
#include <stdint.h>

#define NATIVE __attribute__((ms_abi, visibility("hidden")))

typedef unsigned char Byte;
typedef struct { float x, y, z; } Vec3;
typedef struct { float rotation[4]; Vec3 position, scale; } FillPose;

enum {
    WORLD_BEDS = 0xd30,
    BED_MATERIAL_CELLS = 0xb0,
    BED_MATERIAL_COUNT = 0xb8,
    BED_CELLS = 18 * 48,
    MATERIAL_COUNT = 7,
    MATERIAL_DIRT = 1,
    MATERIAL_GRAVEL = 4,
    MATERIAL_ROCKS = 5,
    MATERIAL_COARSE_ROCKS = 6,
};

extern NATIVE uint64_t quarry_side_dump_key(const Byte *trailer);
extern NATIVE Byte *quarry_existing_bed(Byte *fleet, uint64_t key);
extern NATIVE int quarry_fill_pose(const Byte *trailer, Byte *world, FillPose *pose);

static unsigned cargo_material(const Byte *bed)
{
    if (!bed) return MATERIAL_DIRT;
    const float *cells;
    size_t count;
    __builtin_memcpy(&cells, bed + BED_MATERIAL_CELLS, sizeof cells);
    __builtin_memcpy(&count, bed + BED_MATERIAL_COUNT, sizeof count);
    if (!cells || count != BED_CELLS * MATERIAL_COUNT) return MATERIAL_DIRT;

    float totals[MATERIAL_COUNT] = {0};
    for (size_t offset = 0; offset < count; offset += MATERIAL_COUNT) {
        for (unsigned material = 0; material < MATERIAL_COUNT; ++material) {
            const float volume = cells[offset + material];
            if (volume > 0.0f && __builtin_isfinite(volume))
                totals[material] += volume;
        }
    }
    // Non-factory soils share the dirt surface. The bed retains every grade
    // separately for unloading. Mixed loads display the largest volume.
    totals[MATERIAL_DIRT] += totals[0] + totals[2] + totals[3];
    unsigned selected = MATERIAL_DIRT;
    for (unsigned material = MATERIAL_GRAVEL; material <= MATERIAL_COARSE_ROCKS; ++material) {
        if (totals[material] > totals[selected])
            selected = material;
    }
    return selected;
}

NATIVE int quarry_cargo_fill_pose(const Byte *trailer, Byte *world, FillPose *pose,
                                 unsigned mesh_material)
{
    const uint64_t key = quarry_side_dump_key(trailer);
    if (!key) return 0;
    const Byte *bed = quarry_existing_bed(world + WORLD_BEDS, key);
    if (mesh_material == cargo_material(bed))
        return quarry_fill_pose(trailer, world, pose);

    // Leave the transform invertible for the scene graph, below the chassis.
    pose->position.y = -2.0f;
    pose->scale = (Vec3){0.0001f, 0.0001f, 0.0001f};
    return 1;
}
