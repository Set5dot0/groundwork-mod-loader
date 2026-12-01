/* Drive both telescoping cylinders between their authored chassis and tub pins. */
#include <stdint.h>

#include "quarry_tip.h"

#define NATIVE __attribute__((ms_abi, visibility("hidden")))

typedef struct {
    float rotation[4];
    float position[3];
} QuarryActuatorPose;

extern NATIVE int quarry_side_dump_instance(const unsigned char *trailer);

static float square_root(float value)
{
    __asm__("sqrtss %0,%0" : "+x" (value));
    return value;
}

NATIVE int quarry_actuator_transform(const unsigned char *trailer, unsigned int part,
                                     QuarryActuatorPose *pose)
{
    if (part >= 8 || !quarry_side_dump_instance(trailer))
        return 0;

    float progress;
    __builtin_memcpy(&progress, trailer + 0x1e4, sizeof progress);
    const QuarryTipHalfRotation tip = quarry_tip_half_rotation(quarry_tip_radians(progress));
    const float cosine = 1.0f - 2.0f * tip.sine * tip.sine;
    const float sine = 2.0f * tip.sine * tip.cosine;
    const float base_y = 1.134f;
    const float top_offset_y = 1.733f - QUARRY_HINGE_Y;
    const float delta_x = QUARRY_HINGE_X * (1.0f - cosine) - top_offset_y * sine;
    const float delta_y = QUARRY_HINGE_Y - base_y - QUARRY_HINGE_X * sine + top_offset_y * cosine;
    const float length = square_root(delta_x * delta_x + delta_y * delta_y);
    const float half_cosine = square_root((1.0f + delta_y / length) * 0.5f);

    /* The barrel stays at its pin. Each nested sleeve ends one third of the
       exposed stroke farther along the axis and keeps a fixed physical length. */
    const unsigned int sleeve = part % 4;
    const float stroke = (length - 0.50f) / 3.0f;
    const float origin = sleeve == 0 ? 0.0f : 0.50f + sleeve * stroke - 0.46f;
    *pose = (QuarryActuatorPose){
        .rotation = {0.0f, 0.0f, -delta_x / (2.0f * length * half_cosine), half_cosine},
        .position = {origin * delta_x / length, base_y + origin * delta_y / length,
                     part < 4 ? 3.48f : -3.94f},
    };
    return 1;
}
