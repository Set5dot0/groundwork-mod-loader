#include <stdint.h>

#define NATIVE __attribute__((ms_abi, visibility("hidden")))

enum {
    POSITION_X = 0x594,
    POSITION_Y = 0x598,
    POSITION_Z = 0x59c,
    MACHINE_YAW = 0x5a0,
    MACHINE_KIND = 0x616,
    PICKUP_KIND = 11,
};

extern int NATIVE paydirt_identity_matches(const uint8_t *machine);
extern NATIVE float *paydirt_exit_native_position(float *position, uint8_t *machine);
extern float NATIVE paydirt_exit_sinf(float angle);
extern float NATIVE paydirt_exit_cosf(float angle);

static float machine_float(const uint8_t *machine, unsigned offset)
{
    float value;
    __builtin_memcpy(&value, machine + offset, sizeof value);
    return value;
}

NATIVE float *paydirt_exit_place(float *position, uint8_t *machine)
{
    // The native dismount code passes a stack copy of the selected machine.
    if (machine[MACHINE_KIND] != PICKUP_KIND || !paydirt_identity_matches(machine)) {
        return paydirt_exit_native_position(position, machine);
    }

    const float yaw = machine_float(machine, MACHINE_YAW);
    const float distance = 1.15f;
    position[0] = machine_float(machine, POSITION_X) + distance * paydirt_exit_sinf(yaw);
    position[1] = machine_float(machine, POSITION_Y);
    position[2] = machine_float(machine, POSITION_Z) + distance * paydirt_exit_cosf(yaw);

    // Continue through the native terrain probe and view update. The latter
    // adds its own quarter turn to this temporary heading.
    const float exit_yaw = yaw + 1.5707963267948966f;
    __builtin_memcpy(machine + MACHINE_YAW, &exit_yaw, sizeof exit_yaw);
    return position;
}
