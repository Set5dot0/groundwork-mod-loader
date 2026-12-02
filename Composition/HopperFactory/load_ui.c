#include <stddef.h>
#include <stdint.h>

#define NATIVE __attribute__((ms_abi, visibility("hidden")))
typedef unsigned char Byte;
typedef struct { const Byte *next, *end; } FactoryIterator;

extern NATIVE const Byte *hopper_silo_trailer(const Byte *world, size_t machine_slot);
extern NATIVE int hopper_silo_aligned(const Byte *trailer, const Byte *factory);
extern NATIVE unsigned char hopper_silo_stock_alignment(const Byte *machine, const Byte *factory);
extern NATIVE const Byte *hopper_silo_stock_find_factory(FactoryIterator *factories, const Byte *machine);

static const Byte *driven_trailer(const Byte *world)
{
    size_t slot;
    __builtin_memcpy(&slot, world + 0x3170, sizeof(slot));
    return hopper_silo_trailer(world, slot);
}

NATIVE unsigned char hopper_silo_prompt_aligned(const Byte *machine, const Byte *factory, const Byte *world)
{
    const Byte *trailer = driven_trailer(world);
    if (trailer) return hopper_silo_aligned(trailer, factory) != 0;
    return hopper_silo_stock_alignment(machine, factory);
}

NATIVE const Byte *hopper_silo_prompt_factory(FactoryIterator *factories, const Byte *machine, const Byte *world)
{
    const Byte *trailer = driven_trailer(world);
    if (!trailer) return hopper_silo_stock_find_factory(factories, machine);

    // The native keyboard/controller iterator skips other kinds of buildings
    // and advances past its result. The HUD already filters the same asset ID.
    while (factories->next != factories->end) {
        const Byte *obj = factories->next;
        factories->next += 0x178;
        size_t length;
        const char *name;
        __builtin_memcpy(&length, obj + 0x38, sizeof(length));
        if (length != sizeof("cement-factory") - 1) continue;
        __builtin_memcpy(&name, obj + 0x30, sizeof(name));
        if (__builtin_memcmp(name, "cement-factory", sizeof("cement-factory") - 1) == 0 &&
            hopper_silo_aligned(trailer, obj)) return obj;
    }
    return NULL;
}
