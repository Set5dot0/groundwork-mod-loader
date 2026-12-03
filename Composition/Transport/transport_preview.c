#include <stddef.h>
#include <stdint.h>

#define NATIVE __attribute__((ms_abi, visibility("hidden")))

typedef struct {
    size_t capacity;
    const char *data;
    size_t length;
} NativeString;

typedef struct {
    size_t capacity;
    const unsigned char *records;
    size_t length;
} NativeVector;

typedef struct {
    unsigned int key;
    unsigned int name_length;
    unsigned int model_length;
    char name[32];
    char model[64];
} TransportProduct;

typedef struct {
    float position[3];
    float yaw;
    unsigned char category;
    unsigned char kind;
    unsigned char variant;
} PreviewTarget;

_Static_assert(sizeof(NativeString) == 24, "native string layout");
_Static_assert(offsetof(PreviewTarget, category) == 0x10, "native target layout");
_Static_assert(offsetof(TransportProduct, name) == 12, "assembly label offset");

#define PRODUCT(key, name, model) {key, sizeof(name)-1, sizeof(model)-1, name, model}
static const TransportProduct products[] = {
    PRODUCT(1, "Orange Lambo", "models/map/quarry/orange-road-coupe-pu44.glb"),
    PRODUCT(2, "Paydirt Slots", "models/map/quarry/paydirt-cabinet.glb"),
    PRODUCT(3, "Ready-Set-Gas Semi", "models/ready-set-gas-semi.glb"),
    PRODUCT(4, "Quarry Side Dump", "models/quarry-side-dump.glb"),
#if TRANSPORT_HOPPER
    PRODUCT(5, "Quarry Hopper", "models/quarry-hopper.glb"),
#endif
};

extern int NATIVE coupe_identity_matches(const void *vehicle);
extern int NATIVE paydirt_identity_matches(const void *vehicle);
extern int NATIVE quarry_side_dump_instance(const void *trailer);
#if TRANSPORT_QUARRY_PAIR
extern int NATIVE quarry_trailer_kind(const void *trailer);
#endif
extern NATIVE char *transport_native_allocate(size_t unused, unsigned flags, size_t size);
extern void NATIVE transport_native_path(NativeString *out, const char *path, size_t length);
extern NATIVE PreviewTarget *transport_native_target(PreviewTarget *out, const void *world,
                                                       size_t subject, size_t index);
extern int NATIVE transport_native_has_ghost(const unsigned char *key,
                                               const unsigned char *keys, size_t count);

static const unsigned char *record_at(const unsigned char *world, size_t offset,
                                      size_t stride, size_t index)
{
    const NativeVector *vector = (const void *)(world + offset);
    if (!vector->records || vector->length > vector->capacity ||
        vector->length > SIZE_MAX / stride || index >= vector->length)
        return NULL;
    return vector->records + index * stride;
}

#if TRANSPORT_TANKER
static int tanker_id_matches(const NativeString *id)
{
    static const char prefix[] = "ready-set-gas-";
    const size_t prefix_length = sizeof(prefix) - 1;
    if (!id->data || id->length <= prefix_length || id->length > prefix_length + 20 ||
        id->capacity > SIZE_MAX / 2 || id->length > id->capacity)
        return 0;
    for (size_t i = 0; i < prefix_length; i++)
        if (id->data[i] != prefix[i])
            return 0;
    for (size_t i = prefix_length; i < id->length; i++)
        if (id->data[i] < '0' || id->data[i] > '9')
            return 0;
    return 1;
}

/* Also supplies the delivery notification when both native trailer
   families use the same purchase dispatcher. */
#if TRANSPORT_QUARRY_PAIR
NATIVE
#else
static
#endif
const TransportProduct *transport_fuel_product(const unsigned char *trailer)
{
    return trailer[0x230] == 2 && tanker_id_matches((const void *)(trailer + 0x40))
        ? &products[2] : NULL;
}
#endif

/* Presentation only. Resolve the same instance index used by Machine Transport. */
NATIVE const TransportProduct *transport_product(const unsigned char *world,
                                                   size_t subject, size_t index)
{
    if (!world)
        return NULL;
#if TRANSPORT_COUPE || TRANSPORT_SLOTS
    if (subject == 0) {
        const unsigned char *vehicle = record_at(world, 0x2e48, 0x620, index);
        if (!vehicle || vehicle[0x616] != 11)
            return NULL;
#if TRANSPORT_COUPE
        if (coupe_identity_matches(vehicle))
            return &products[0];
#endif
#if TRANSPORT_SLOTS
        if (paydirt_identity_matches(vehicle))
            return &products[1];
#endif
    }
#endif
#if TRANSPORT_TANKER || TRANSPORT_DUMP || TRANSPORT_HOPPER
    if (subject == 1) {
        const unsigned char *trailer = record_at(world, 0x29f0, 0x238, index);
        if (!trailer)
            return NULL;
#if TRANSPORT_TANKER
        const TransportProduct *fuel = transport_fuel_product(trailer);
        if (fuel) return fuel;
#endif
#if TRANSPORT_QUARRY_PAIR
        unsigned kind=quarry_trailer_kind(trailer);
#if TRANSPORT_HOPPER
        if (kind==1) return &products[4];
#endif
#if TRANSPORT_DUMP
        if (kind==2) return &products[3];
#endif
#else
#if TRANSPORT_HOPPER
        if (quarry_side_dump_instance(trailer))
            return &products[4];
#endif
#if TRANSPORT_DUMP
        if (quarry_side_dump_instance(trailer))
            return &products[3];
#endif
#endif
    }
#endif
    return NULL;
}

static const TransportProduct *product_by_key(unsigned int ordinal)
{
#if TRANSPORT_QUARRY_PAIR
#if TRANSPORT_COUPE
    if (ordinal==1) return &products[0];
#endif
#if TRANSPORT_SLOTS
    if (ordinal==2) return &products[1];
#endif
#if TRANSPORT_TANKER
    if (ordinal==3) return &products[2];
#endif
#if TRANSPORT_DUMP
    if (ordinal==4) return &products[3];
#endif
#if TRANSPORT_HOPPER
    if (ordinal==5) return &products[4];
#endif
    return NULL;
#elif TRANSPORT_HOPPER
    return ordinal == 5 ? &products[4] : NULL;
#else
    return ordinal && ordinal <= sizeof(products) / sizeof(products[0])
        ? &products[ordinal-1] : NULL;
#endif
}

NATIVE const TransportProduct *transport_active_product(const unsigned char *world)
{
    const size_t *selected = (const void *)(world + 0x1078);
    const size_t *preview = (const void *)(world + 0x1088);
    if (selected[0] != preview[0] || selected[1] != preview[1] ||
        selected[0] > 1 || world[0x10b7] != selected[0] + 2)
        return NULL;
    return transport_product(world, selected[0], selected[1]);
}

unsigned int NATIVE transport_active_key(const unsigned char *world)
{
    const TransportProduct *product = transport_active_product(world);
    return product ? product->key : 0;
}

/* Category 2 and 3 have no third native key byte. Keep this tag inside the
   renderer's private copy so native transport rules keep their usual enums. */
NATIVE PreviewTarget *transport_fallback_target(PreviewTarget *out,
    const unsigned char *world, size_t subject, size_t index)
{
    transport_native_target(out, world, subject, index);
    if (out->category == 2 || out->category == 3) {
        const TransportProduct *product = transport_product(world, subject, index);
        out->variant = product ? product->key : 0;
    }
    return out;
}

int NATIVE transport_has_preview(const unsigned char *key,
                                  const unsigned char *keys, size_t count)
{
    if (key[0] != 2 && key[0] != 3)
        return transport_native_has_ghost(key, keys, count);
    for (size_t i = 0; i < count; ++i, keys += 3)
        if (keys[0] == key[0] && keys[1] == key[1] && keys[2] == key[2])
            return 1;
    return 0;
}

void NATIVE transport_model_path(NativeString *out, const char *original,
                                  size_t original_length, unsigned int key)
{
    const TransportProduct *product = product_by_key(key);
    if (product) {
        size_t length = product->model_length;
        char *path = transport_native_allocate(0, 0, length);
        if (path) {
            for (size_t i = 0; i < length; i++)
                path[i] = product->model[i];
            *out = (NativeString){length, path, length};
            return;
        }
    }
    transport_native_path(out, original, original_length);
}

NATIVE const TransportProduct *transport_label_for_key(unsigned int view)
{
    if ((view & 255) != 2 && (view & 255) != 3)
        return NULL;
    return product_by_key(view >> 16);
}
