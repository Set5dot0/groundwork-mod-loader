#include <stddef.h>
#include <stdint.h>
#include "train_geometry.h"
#include "train_loop.h"
#include "train_sound.h"

typedef struct {
    uint8_t prefix[0xff0];
    float x;
    float feet_y;
    float z;
    float heading;
    float camera_yaw;
    float camera_pitch;
    float vertical_velocity;
    uint8_t on_foot;
    uint8_t first_person;
    uint8_t grounded;
    uint8_t before_camera_mode[0x31b3 - 0x100f];
    uint8_t camera_mode;
    uint8_t before_walk_velocity[0x6568 - 0x31b4];
    float walk_velocity_x, walk_velocity_z;
} WalkingPlayer;

_Static_assert(offsetof(WalkingPlayer, x) == 0xff0, "walking position changed");
_Static_assert(offsetof(WalkingPlayer, vertical_velocity) == 0x1008, "walking velocity changed");
_Static_assert(offsetof(WalkingPlayer, grounded) == 0x100e, "walking flags changed");
_Static_assert(offsetof(WalkingPlayer, walk_velocity_x) == 0x6568, "horizontal walking velocity changed");
_Static_assert(offsetof(WalkingPlayer, camera_mode) == 0x31b3, "camera mode changed");

/* Pose arguments use the normalized locomotive's horizontal center. */

/* One state per active single-player simulation, on its walking tick thread. */
typedef struct {
    void *owner;
    uintptr_t map_id;
    uint64_t world;
    float floor_offset;
    float along;
    float side;
    float last_heading;
    uint32_t reference_phase;
    float last_pose[5];
    float cab_feet[3];
    uint8_t async_owner;
    uint8_t held;
    uint8_t first_person_before;
    uint8_t camera_mode_before;
    uint8_t first_person_active;
    uint8_t camera_mode_active;
    uint8_t awaiting_release;
} RideState;

static RideState ride;
static uint32_t view_sequence,view_reference_phase,view_current_phase,view_base_bits;
static uint32_t view_async_owner, view_cab_bits[3];
static uintptr_t view_owner, view_map_id;
static uint64_t view_world;
static uintptr_t presentation_owner;
static uint64_t presentation_boarding;
static uint32_t async_reservation_sequence;
static uintptr_t async_reserved, async_live;
static uint64_t async_reserved_world, async_live_world;
/* The render-side throttle reads this flag without the walking state lock. */
uint32_t train_has_rider __attribute__((visibility("hidden")));
uint64_t train_boarding_requests __attribute__((visibility("hidden")));
uint64_t train_boarding_count __attribute__((visibility("hidden")));
extern unsigned train_ride_button(void) __attribute__((visibility("hidden")));
extern uint64_t train_world_generation __attribute__((visibility("hidden")));
extern uint32_t train_published_phase __attribute__((visibility("hidden")));
extern const float train_view_headings[129] __attribute__((visibility("hidden")));
extern int train_step_exit_floor(const void *, float, float, float, float *)
    __attribute__((visibility("hidden")));
extern void train_ride_transfer_input_owner(const void *, const void *)
    __attribute__((visibility("hidden")));
static float locomotive_heading(uint32_t phase);

static uint64_t current_world(void)
{
    return __atomic_load_n(&train_world_generation, __ATOMIC_ACQUIRE);
}

static int view_in_current_world(void)
{
    return __atomic_load_n(&view_world, __ATOMIC_RELAXED) == current_world();
}

static void finish_ride(enum TrainSeatEvent reason)
{
    if (__atomic_exchange_n(&train_has_rider, 0, __ATOMIC_ACQ_REL))
        train_log_seat_event(reason);
}

__attribute__((visibility("hidden")))
uintptr_t train_ride_map_id(const void *simulation)
{
    /* The native optional string stores capacity, pointer and length. It can
       be reallocated while the same map is still installed. */
    struct { uintptr_t capacity; const uint8_t *data; size_t length; } id;
    __builtin_memcpy(&id, (const uint8_t *)simulation + 0x26a0, sizeof id);
    if (id.length != 40 || id.capacity < id.length ||
        id.capacity == (UINT64_C(1) << 63) || !id.data)
        return 0;
    uint64_t hash = UINT64_C(14695981039346656037);
    for (size_t i = 0; i < id.length; ++i)
        hash = (hash ^ id.data[i]) * UINT64_C(1099511628211);
    return hash;
}

__attribute__((visibility("hidden")))
int train_ride_is_async_simulation(const void *simulation)
{
    return simulation && __atomic_load_n(&async_live, __ATOMIC_ACQUIRE) == (uintptr_t)simulation &&
           __atomic_load_n(&async_live_world, __ATOMIC_RELAXED) == current_world();
}

/* The native graphical async resource permits one queued job at a time. Its
   task constructor copies Simulation into a new allocation before scheduling. */
__attribute__((visibility("hidden")))
void train_ride_async_prepare(const void *simulation)
{
    __atomic_fetch_add(&async_reservation_sequence, 1, __ATOMIC_ACQ_REL);
    __atomic_store_n(&async_reserved_world, current_world(), __ATOMIC_RELAXED);
    __atomic_store_n(&async_reserved, (uintptr_t)simulation, __ATOMIC_RELAXED);
    __atomic_fetch_add(&async_reservation_sequence, 1, __ATOMIC_RELEASE);
}

__attribute__((visibility("hidden")))
void train_ride_async_begin(void *simulation)
{
    uint64_t world = current_world();
    uint32_t sequence = __atomic_load_n(&async_reservation_sequence, __ATOMIC_ACQUIRE);
    uintptr_t expected = (uintptr_t)simulation;
    if ((sequence & 1) || !expected ||
        __atomic_load_n(&async_reserved_world, __ATOMIC_RELAXED) != world ||
        sequence != __atomic_load_n(&async_reservation_sequence, __ATOMIC_ACQUIRE) ||
        !__atomic_compare_exchange_n(&async_reserved, &expected, 0, 0,
                                      __ATOMIC_ACQ_REL, __ATOMIC_ACQUIRE)) return;

    int mounted = __atomic_load_n(&train_has_rider, __ATOMIC_ACQUIRE) && ride.world == world;
    if (mounted) {
        if (!ride.async_owner) return;
        uintptr_t map_id = train_ride_map_id(simulation);
        if (map_id && ride.map_id && map_id != ride.map_id) return;
        const WalkingPlayer *player = simulation;
        float dx = player->x - ride.cab_feet[0];
        float dy = player->feet_y - ride.cab_feet[1];
        float dz = player->z - ride.cab_feet[2];
        /* Reject a stale snapshot or another actor even on the same map. */
        if (!(dx * dx + dy * dy + dz * dz < 1.0f)) return;
        if (ride.owner != simulation) {
            ride.owner = simulation;
            /* Both addresses refer to the same seat. Keep the unchanged cab
               reference readable while the worker changes its owner. */
            __atomic_store_n(&view_owner, (uintptr_t)simulation, __ATOMIC_RELEASE);
        }
    }
    uintptr_t previous = __atomic_load_n(&async_live_world, __ATOMIC_RELAXED) == world
        ? __atomic_load_n(&async_live, __ATOMIC_RELAXED) : 0;
    __atomic_store_n(&async_live_world, world, __ATOMIC_RELAXED);
    __atomic_store_n(&async_live, (uintptr_t)simulation, __ATOMIC_RELEASE);
    if (previous && previous != (uintptr_t)simulation)
        train_ride_transfer_input_owner((const void *)previous, simulation);
}

/* Another actor's callbacks cannot take an occupied seat. The native
   session-start hook, rather than elapsed time, commits a replacement world. */
__attribute__((visibility("hidden")))
int train_ride_accepts_simulation(const void *simulation)
{
    return simulation &&
        (!__atomic_load_n(&train_has_rider, __ATOMIC_ACQUIRE) || !view_in_current_world() ||
         __atomic_load_n(&view_owner, __ATOMIC_RELAXED) == (uintptr_t)simulation);
}

__attribute__((visibility("hidden")))
int train_ride_is_owner(const void *simulation)
{
    return simulation && __atomic_load_n(&train_has_rider, __ATOMIC_ACQUIRE) &&
           view_in_current_world() &&
           __atomic_load_n(&view_owner, __ATOMIC_ACQUIRE) == (uintptr_t)simulation;
}

__attribute__((visibility("hidden")))
int train_ride_is_presentation_owner(const void *simulation)
{
    if (train_ride_is_owner(simulation)) return 1;
    return simulation && __atomic_load_n(&train_has_rider, __ATOMIC_ACQUIRE) &&
        view_in_current_world() && __atomic_load_n(&view_async_owner, __ATOMIC_RELAXED) &&
        __atomic_load_n(&presentation_owner, __ATOMIC_ACQUIRE) == (uintptr_t)simulation &&
        __atomic_load_n(&presentation_boarding, __ATOMIC_RELAXED) ==
            __atomic_load_n(&train_boarding_count, __ATOMIC_ACQUIRE);
}

/* Only the native input producer calls this with the game's borrowed local
   ECS Simulation. Presentation may follow that mirror; physics stays owned
   by the authenticated async job and never consults this alias. */
__attribute__((visibility("hidden")))
void train_ride_bind_presentation(const void *simulation)
{
    if (!simulation || train_ride_is_presentation_owner(simulation) ||
        !__atomic_load_n(&train_has_rider, __ATOMIC_ACQUIRE) || !view_in_current_world() ||
        !__atomic_load_n(&view_async_owner, __ATOMIC_RELAXED)) return;
    uint64_t boarded = __atomic_load_n(&train_boarding_count, __ATOMIC_ACQUIRE);
    if (__atomic_load_n(&presentation_owner, __ATOMIC_ACQUIRE) &&
        __atomic_load_n(&presentation_boarding, __ATOMIC_RELAXED) == boarded) return;
    uintptr_t expected_map = __atomic_load_n(&view_map_id, __ATOMIC_RELAXED);
    uintptr_t map = train_ride_map_id(simulation);
    if (map && expected_map && map != expected_map) return;
    const WalkingPlayer *player = simulation;
    float anchor[3];
    for (unsigned i = 0; i < 3; ++i) {
        union { uint32_t bits; float position; } value = {
            .bits = __atomic_load_n(&view_cab_bits[i], __ATOMIC_RELAXED)
        };
        anchor[i] = value.position;
    }
    float dx = player->x - anchor[0];
    float dy = player->feet_y - anchor[1];
    float dz = player->z - anchor[2];
    if (!(dx * dx + dy * dy + dz * dz < 6.25f) || !view_in_current_world() ||
        boarded != __atomic_load_n(&train_boarding_count, __ATOMIC_ACQUIRE)) return;
    __atomic_store_n(&presentation_boarding, boarded, __ATOMIC_RELAXED);
    __atomic_store_n(&presentation_owner, (uintptr_t)simulation, __ATOMIC_RELEASE);
}

__attribute__((visibility("hidden")))
void train_ride_stock_vehicle(const void *simulation)
{
    if (__atomic_load_n(&view_owner, __ATOMIC_ACQUIRE) == (uintptr_t)simulation)
        finish_ride(view_in_current_world() ? TRAIN_SEAT_STOCK_VEHICLE : TRAIN_SEAT_WORLD_CHANGED);
}

/* Render callbacks can visit a stale locomotive after a map change. The
   seated route belongs to the same authored map used when the driver boarded. */
__attribute__((visibility("hidden")))
void train_ride_route_target(unsigned *route, unsigned *freight)
{
    if (!__atomic_load_n(&train_has_rider, __ATOMIC_ACQUIRE) || !view_in_current_world())
        return;
    *route = train_phase_route(__atomic_load_n(&view_reference_phase, __ATOMIC_RELAXED));
    /* FNV-1a identities of the Loading Stops, Low Track and Earthwork maps. */
    uintptr_t map_id = __atomic_load_n(&view_map_id, __ATOMIC_RELAXED);
    *freight = map_id == UINT64_C(0x19c6d2e7b19b079c) ||
               map_id == UINT64_C(0xc6ae69e293559e3d) ||
               map_id == UINT64_C(0x498e1aabf2bbc97b);
}

__attribute__((visibility("hidden")))
uint32_t train_ride_motion_phase(uint32_t published, uint32_t expected)
{
    return ((published ^ expected) & TRAIN_ROUTE_MASK)
        ? __atomic_load_n(&view_current_phase, __ATOMIC_ACQUIRE)
        : published;
}

/* Copy the cab reference coherently across the physics and render systems. */
static int read_cab_reference(uint32_t *phase, float *base_y)
{
    if (!__atomic_load_n(&train_has_rider, __ATOMIC_ACQUIRE))
        return 0;
    for (unsigned attempt = 0; attempt < 8; ++attempt) {
        uint32_t sequence = __atomic_load_n(&view_sequence, __ATOMIC_ACQUIRE);
        if (sequence & 1) continue;
        uintptr_t owner = __atomic_load_n(&view_owner, __ATOMIC_RELAXED);
        uint32_t reference = __atomic_load_n(&view_reference_phase, __ATOMIC_RELAXED);
        union { float f; uint32_t u; } base = {
            .u = __atomic_load_n(&view_base_bits, __ATOMIC_RELAXED)
        };
        if (sequence != __atomic_load_n(&view_sequence, __ATOMIC_ACQUIRE)) continue;
        if (!owner || !view_in_current_world() ||
            !__atomic_load_n(&train_has_rider, __ATOMIC_ACQUIRE)) return 0;
        *phase = reference;
        *base_y = base.f;
        return 1;
    }
    return 0;
}

int train_ride_camera_state(void *simulation, uint32_t *phase, float *base_y)
{
    return train_ride_is_presentation_owner(simulation) && read_cab_reference(phase, base_y);
}

__attribute__((visibility("hidden")))
int train_ride_worker_state(uint32_t *phase, float *base_y)
{
    /* The presentation query provides stable entity ID 1000, not a live
       simulation pointer. Read the currently published seat without touching it. */
    return read_cab_reference(phase, base_y);
}

static void publish_camera_reference(void *simulation,uint32_t phase,float base_y)
{
    union { float f; uint32_t u; } bits = {.f=base_y};
    __atomic_fetch_add(&view_sequence,1,__ATOMIC_ACQ_REL);
    __atomic_store_n(&view_owner,(uintptr_t)simulation,__ATOMIC_RELAXED);
    __atomic_store_n(&view_map_id,ride.map_id,__ATOMIC_RELAXED);
    __atomic_store_n(&view_world,ride.world,__ATOMIC_RELAXED);
    __atomic_store_n(&view_async_owner,ride.async_owner,__ATOMIC_RELAXED);
    __atomic_store_n(&presentation_owner,0,__ATOMIC_RELAXED);
    __atomic_store_n(&view_reference_phase,phase,__ATOMIC_RELAXED);
    __atomic_store_n(&view_current_phase,phase,__ATOMIC_RELAXED);
    __atomic_store_n(&view_base_bits,bits.u,__ATOMIC_RELAXED);
    __atomic_fetch_add(&view_sequence,1,__ATOMIC_RELEASE);
}

static void restore_world_look(WalkingPlayer *player, uint32_t phase)
{
    /* Mounted mouse yaw stays in the boarding frame; render adds rail rotation. */
    float turn = locomotive_heading(phase) - ride.last_heading;
    if (ride.reference_phase & TRAIN_ROUTE_MASK) {
        while (turn > 3.14159265f) turn -= 6.28318531f;
        while (turn < -3.14159265f) turn += 6.28318531f;
    }
    player->camera_yaw += turn;
}

static float magnitude(float value)
{
    return value < 0.0f ? -value : value;
}

static void rest_walking_state(WalkingPlayer *player)
{
    player->vertical_velocity = 0.0f;
    player->walk_velocity_x = player->walk_velocity_z = 0.0f;
    player->grounded = 1;
}

static void place(WalkingPlayer *player, const float pose[5], float along, float side,
                  float feet_y)
{
    player->x = pose[0] + along * pose[3] - side * pose[4];
    player->z = pose[2] + along * pose[4] + side * pose[3];
    player->feet_y = feet_y;
    rest_walking_state(player);
}

static void place_in_cab(WalkingPlayer *player, const float pose[5], uint32_t phase)
{
    if (!(phase & TRAIN_ROUTE_MASK)) {
        place(player, pose, TRAIN_RIDE_ALONG, TRAIN_RIDE_SIDE, pose[1] + TRAIN_RIDE_HEIGHT);
    } else {
        LoopPose car;
        float feet[3];
        train_loop_pose(phase, 0, &car);
        train_loop_cab_position(&car, phase, feet);
        player->x = feet[0];
        player->feet_y = feet[1];
        player->z = feet[2];
        rest_walking_state(player);
    }
    ride.cab_feet[0] = player->x;
    ride.cab_feet[1] = player->feet_y;
    ride.cab_feet[2] = player->z;
    for (unsigned i = 0; i < 3; ++i) {
        union { float position; uint32_t bits; } value = {.position = ride.cab_feet[i]};
        __atomic_store_n(&view_cab_bits[i], value.bits, __ATOMIC_RELAXED);
    }
}

static void step_down(WalkingPlayer *player, const float pose[5])
{
    place(player, pose, ride.along, ride.side * TRAIN_EXIT_SIDE, pose[1] + ride.floor_offset);
    if ((ride.reference_phase & TRAIN_ROUTE_MASK) &&
        !train_step_exit_floor(player, player->x, player->z, pose[1], &player->feet_y)) {
        /* At a different stop the boarding platform's relative height may
           be underground. Let native gravity land at the new location. */
        if (player->feet_y < pose[1])
            player->feet_y = pose[1];
        player->grounded = 0;
    }
}

static float locomotive_heading(uint32_t phase)
{
    if (phase & TRAIN_ROUTE_MASK) {
        float heading = train_loop_heading(phase);
        while (heading > 3.14159265f) heading -= 6.28318531f;
        while (heading < -3.14159265f) heading += 6.28318531f;
        return heading;
    }
    unsigned sample = phase / 2500000;
    if (sample >= 128)
        return train_view_headings[128];
    float fraction = (float)(phase % 2500000) / 2500000.0f;
    return train_view_headings[sample] + fraction *
        (train_view_headings[sample + 1] - train_view_headings[sample]);
}

static void clear_ride(enum TrainSeatEvent reason)
{
    ride = (RideState){0};
    finish_ride(reason);
}

__attribute__((visibility("hidden")))
int train_ride_player_at_phase(void *simulation, const float pose[5], int active,
                              unsigned button, uint32_t phase)
{
    if (!train_ride_accepts_simulation(simulation))
        return 0;
    WalkingPlayer *player = simulation;
    uint64_t world = current_world();
    if (!active || !pose) {
        if (!train_ride_is_owner(simulation))
            clear_ride(TRAIN_SEAT_WORLD_CHANGED);
        return 0;
    }
    uintptr_t map_id = train_ride_map_id(simulation);
    /* The live map ID is metadata. While mounted, the accepted actor and
       native generation own the route, even if this metadata is changing. */
    int mounted = train_ride_is_owner(simulation);
    if (ride.owner != simulation || ride.world != world || (ride.map_id != map_id && !mounted)) {
        finish_ride(TRAIN_SEAT_WORLD_CHANGED);
        ride = (RideState){ .owner = simulation, .map_id = map_id, .world = world };
    }
    if (player->on_foot != 1) {
        /* The stock commit hook owns actual vehicle transitions. Other
           observations of this flag cannot replace the mounted driver. */
        if (!mounted) ride.held = 1;
        return 0;
    }

    /* Filter the press edge; a lost foreground window still owns the rider. */
    int pressed = button == 1 && !ride.held;
    ride.held = button != 0;

    if (__atomic_load_n(&train_has_rider, __ATOMIC_RELAXED)) {
        if (pressed) {
            restore_world_look(player, phase);
            step_down(player, pose);
            player->first_person = ride.first_person_before;
            player->camera_mode = ride.camera_mode_before;
            ride.awaiting_release = 1;
            finish_ride(TRAIN_SEAT_E_EXIT);
        } else {
            float heading = locomotive_heading(phase);
            __atomic_store_n(&view_current_phase, phase, __ATOMIC_RELEASE);
            player->heading = heading;
            /* If the loaded world's ID briefly disappears, keep the driver's
               last view through native fallback camera defaults. */
            if (ride.map_id && map_id != ride.map_id) {
                player->first_person = ride.first_person_active;
                player->camera_mode = ride.camera_mode_active;
            } else {
                ride.first_person_active = player->first_person;
                ride.camera_mode_active = player->camera_mode;
            }
            place_in_cab(player, pose, phase);
        }
        for (int i = 0; i < 5; ++i)
            ride.last_pose[i] = pose[i];
        return 1;
    }

    if (ride.awaiting_release) {
        if (button == 0)
            ride.awaiting_release = 0;
        return 0;
    }
    if (pressed)
        __atomic_fetch_add(&train_boarding_requests, 1, __ATOMIC_RELAXED);
    if (!pressed || !player->grounded)
        return 0;
    float x = player->x - pose[0];
    float z = player->z - pose[2];
    float along = x * pose[3] + z * pose[4];
    float side = z * pose[3] - x * pose[4];
    if (!(magnitude(along) <= TRAIN_BOARDING_ALONG &&
          magnitude(side) <= TRAIN_BOARDING_SIDE)) return 0;
    if ((phase & TRAIN_ROUTE_MASK) && magnitude(player->feet_y - pose[1]) > 1.75f)
        return 0;

    float floor_y = player->feet_y;
    ride.floor_offset = floor_y - pose[1];
    ride.along = TRAIN_RIDE_ALONG;
    ride.side = side < 0.0f ? -1.0f : 1.0f;
    ride.first_person_before = player->first_person;
    ride.camera_mode_before = player->camera_mode;
    ride.last_heading = locomotive_heading(phase);
    ride.reference_phase = phase;
    player->first_person = ride.first_person_active = 1;
    player->camera_mode = ride.camera_mode_active = 4;
    player->heading = ride.last_heading;
    player->camera_yaw = ride.last_heading;
    player->camera_pitch = 0.0f;
    place_in_cab(player, pose, phase);
    ride.async_owner = train_ride_is_async_simulation(simulation);
    for (int i = 0; i < 5; ++i)
        ride.last_pose[i] = pose[i];
    publish_camera_reference(simulation,ride.reference_phase,pose[1]);
    __atomic_fetch_add(&train_boarding_count, 1, __ATOMIC_RELAXED);
    __atomic_store_n(&train_has_rider, 1, __ATOMIC_RELEASE);
    train_log_seat_event(TRAIN_SEAT_BOARDED);
    return 1;
}

__attribute__((visibility("hidden")))
uint32_t train_ride_contact_phase(void)
{
    uint32_t phase = __atomic_load_n(&train_published_phase, __ATOMIC_ACQUIRE);
    uint32_t reference = __atomic_load_n(&view_reference_phase, __ATOMIC_RELAXED);
    return train_ride_motion_phase(phase, reference);
}

int train_ride_player_with_button(void *simulation, const float pose[5], int active, unsigned button)
{
    uint32_t phase = __atomic_load_n(&train_published_phase, __ATOMIC_ACQUIRE);
    return train_ride_player_at_phase(simulation, pose, active, button, phase);
}

int train_ride_player(void *simulation, const float pose[5], int active)
{
    unsigned button = 0;
    if (active && simulation && pose && ((const WalkingPlayer *)simulation)->on_foot == 1)
        button = train_ride_button();
    return train_ride_player_with_button(simulation, pose, active, button);
}
