#include <stddef.h>
#include <stdint.h>

#define PRIVATE __attribute__((visibility("hidden")))
#define WIN __attribute__((ms_abi))

typedef void *(WIN *CreateMapping)(void *, void *, uint32_t, uint32_t, uint32_t, const uint16_t *);
typedef void *(WIN *MapView)(void *, uint32_t, uint32_t, uint32_t, size_t);
typedef int (WIN *CloseMapping)(void *);
typedef uint32_t (WIN *CurrentPID)(void);
typedef int (WIN *Clock)(uint64_t *);

extern CreateMapping coupe_iat_create_mapping PRIVATE;
extern MapView coupe_iat_map_view PRIVATE;
extern CloseMapping coupe_iat_close_handle PRIVATE;
extern CurrentPID coupe_iat_pid PRIVATE;
extern Clock coupe_iat_qpc PRIVATE;

enum {
    ON_FOOT = 0x100c,
    VEHICLES = 0x2e48,
    VEHICLE_COUNT = 0x2e50,
    SIMULATION_TICK = 0x3160,
    VEHICLE_LENGTH = 0x620,
    VEHICLE_KIND = 0x616,
    PICKUP_KIND = 0x0b,
    // PU-44 writes its true chassis speed and filtered throttle to its own
    // powertrain block, at +0x14 and +0x50 relative to the block at +0x44c.
    PICKUP_SPEED = 0x460,
    PICKUP_THROTTLE = 0x49c,
    AUDIO_CHECK_INTERVAL = 120
};

typedef struct {
    uint32_t sequence, magic, version, pid;
    uint64_t timestamp;
    uint64_t simulation_tick;
    uint32_t occupied, generation;
    float speed_mps, load;
    uint32_t reserved[4];
} CoupeSoundPacket;

_Static_assert(sizeof(CoupeSoundPacket) == 64, "audio packet size");
_Static_assert(offsetof(CoupeSoundPacket, timestamp) == 16, "audio packet clock");
_Static_assert(offsetof(CoupeSoundPacket, occupied) == 32, "audio packet flags");

static volatile CoupeSoundPacket *channel;
static void *mapping_handle;
static uint32_t writer_pid;
static uint32_t generation;
static int occupied_before;
static const uint8_t *previous_simulation;
static uint64_t previous_tick;
static uint64_t retry_tick;
static uint64_t last_audio_check;
static uint8_t writer_in_use;

static uint64_t read_qword(const uint8_t *address)
{
    uint64_t value;
    __builtin_memcpy(&value, address, sizeof value);
    return value;
}

static float read_float(const uint8_t *address)
{
    float value;
    __builtin_memcpy(&value, address, sizeof value);
    return value;
}

extern int WIN PRIVATE coupe_identity_matches(const uint8_t *machine);

extern void WIN PRIVATE coupe_start_audio_companion(uint32_t pid);

static int is_coupe(const uint8_t *machine)
{
    return machine[VEHICLE_KIND] == PICKUP_KIND && coupe_identity_matches(machine);
}

static void connect_channel(uint64_t tick)
{
    static const uint16_t base[] = {
        'L','o','c','a','l','\\','G','r','o','u','n','d','w','o','r','k','O','r','a','n','g','e',
        'C','o','u','p','e','A','u','d','i','o','V','1','-'
    };
    if (channel || (retry_tick && tick < retry_tick && tick + 120 >= retry_tick))
        return;
    retry_tick = tick + 120;
    writer_pid = coupe_iat_pid();
    uint16_t name[sizeof base / sizeof base[0] + 11];
    for (size_t i = 0; i < sizeof base / sizeof base[0]; ++i)
        name[i] = base[i];
    uint16_t digits[10];
    size_t count = 0;
    uint32_t pid = writer_pid;
    do {
        digits[count++] = (uint16_t)('0' + pid % 10);
        pid /= 10;
    } while (pid);
    size_t end = sizeof base / sizeof base[0];
    while (count) name[end++] = digits[--count];
    name[end] = 0;

    mapping_handle = coupe_iat_create_mapping((void *)(uintptr_t)-1, NULL, 4, 0, sizeof(CoupeSoundPacket), name);
    if (!mapping_handle) return;
    channel = coupe_iat_map_view(mapping_handle, 2, 0, 0, sizeof(CoupeSoundPacket));
    if (!channel) {
        coupe_iat_close_handle(mapping_handle);
        mapping_handle = NULL;
    }
}

void WIN PRIVATE coupe_publish_sound(const uint8_t *simulation, uint64_t selected)
{
    if (__atomic_test_and_set(&writer_in_use, __ATOMIC_ACQUIRE)) return;
    const uint8_t *machine = NULL;
    uint64_t tick = read_qword(simulation + SIMULATION_TICK);
    if (!simulation[ON_FOOT] && selected < read_qword(simulation + VEHICLE_COUNT)) {
        const uint8_t *records = (const uint8_t *)(uintptr_t)read_qword(simulation + VEHICLES);
        if (records && is_coupe(records + selected * VEHICLE_LENGTH))
            machine = records + selected * VEHICLE_LENGTH;
    }

    int occupied = machine != NULL;
    if (occupied) connect_channel(tick);
    if (!channel || (!occupied && !occupied_before)) goto done;
    int restarted = simulation != previous_simulation || tick < previous_tick;
    if (occupied_before == occupied && !restarted && tick == previous_tick) goto done;
    uint64_t now;
    if (!coupe_iat_qpc(&now)) goto done;
    int entering = occupied && (!occupied_before || restarted);
    if (entering) ++generation;

    float speed = occupied ? read_float(machine + PICKUP_SPEED) : 0.0f;
    if (!(speed >= -150.0f && speed <= 150.0f)) speed = 0.0f;
    float load = occupied ? read_float(machine + PICKUP_THROTTLE) : 0.0f;
    if (!(load >= 0.0f)) load = 0.0f;
    if (load > 1.0f) load = 1.0f;

    uint32_t sequence = __atomic_load_n(&channel->sequence, __ATOMIC_RELAXED) & ~1u;
    __atomic_store_n(&channel->sequence, sequence + 1, __ATOMIC_SEQ_CST);
    channel->magic = UINT32_C(0x3156434f); /* "OCV1" */
    channel->version = 1;
    channel->pid = writer_pid;
    channel->timestamp = now;
    channel->simulation_tick = tick;
    channel->occupied = (uint32_t)occupied;
    channel->generation = generation;
    channel->speed_mps = speed;
    channel->load = load;
    __atomic_store_n(&channel->sequence, sequence + 2, __ATOMIC_RELEASE);
    if (occupied && (entering || tick - last_audio_check >= AUDIO_CHECK_INTERVAL)) {
        last_audio_check = tick;
        coupe_start_audio_companion(writer_pid);
    }
    previous_tick = tick;
    previous_simulation = simulation;
    occupied_before = occupied;
done:
    __atomic_clear(&writer_in_use, __ATOMIC_RELEASE);
}
