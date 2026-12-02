/* Route a paid silo order to the same persisted trailer bed used by physical loading. */
#include <stddef.h>
#include <stdint.h>
#define NATIVE __attribute__((ms_abi, visibility("hidden")))

typedef unsigned char Byte;
typedef struct { size_t capacity; const Byte *data; size_t len; } NativeString;

extern NATIVE const Byte *hopper_silo_trailer(const Byte *world, size_t slot);
extern NATIVE int hopper_silo_aligned(const Byte *trailer, const Byte *factory);
extern NATIVE void quarry_native_mark_cargo_changed(Byte *, uint64_t, uint64_t);
extern uint64_t quarry_native_cargo_revision __attribute__((visibility("hidden")));

static int matches(const Byte *a, const Byte *b, size_t n)
{
    for (size_t i=0; i<n; ++i)
        if (a[i]!=b[i]) return 0;
    return 1;
}

NATIVE const Byte *hopper_silo_order_tractor(const Byte *world, const Byte *order, size_t *slot)
{
    static const Byte prefix[]="runtime-quarry-";
    NativeString destination;
    __builtin_memcpy(&destination, order+0x18, sizeof destination);
    if (destination.len <= sizeof prefix-1 || destination.len > 45 ||
        destination.len > destination.capacity || !destination.data ||
        !matches(destination.data, prefix, sizeof prefix-1)) return NULL;
    size_t count,capacity;
    const Byte *machines;
    __builtin_memcpy(&capacity,world+0x2e40,sizeof capacity);
    __builtin_memcpy(&machines,world+0x2e48,sizeof machines);
    __builtin_memcpy(&count,world+0x2e50,sizeof count);
    if (!machines || count>capacity || count>SIZE_MAX/0x620) return NULL;
    for (size_t i=0; i<count; ++i) {
        if (machines[i*0x620+0x604]) continue;
        const Byte *trailer=hopper_silo_trailer(world,i);
        if (!trailer) continue;
        NativeString id;
        __builtin_memcpy(&id,trailer+0x40,sizeof id);
        if (id.len==destination.len && id.data && id.len<=id.capacity &&
            matches(id.data,destination.data,id.len)) {
            *slot=i;
            return trailer;
        }
    }
    return NULL;
}

/* The operator can start opening the gate during a paid order. The native
 * processor keeps the order but pauses its meter until the gate is closed. */
NATIVE int hopper_silo_can_dispense(const Byte *trailer, const Byte *factory)
{
    float gate;
    __builtin_memcpy(&gate, trailer+0x1e4, sizeof gate);
    return gate>=0.985f && gate<=1.0f && hopper_silo_aligned(trailer,factory);
}

NATIVE void hopper_silo_publish_load(Byte *fleet, uint64_t key)
{
    uint64_t rev=__atomic_fetch_add(&quarry_native_cargo_revision, UINT64_C(1), __ATOMIC_RELAXED);
    __builtin_memcpy(fleet+0x40,&rev,sizeof rev);
    quarry_native_mark_cargo_changed(fleet+0x48,key,rev);
}
