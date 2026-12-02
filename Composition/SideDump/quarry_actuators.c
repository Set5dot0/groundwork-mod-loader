/* Drive the telescoping cylinders and sliding discharge hatch. */
#include <stdint.h>

#include "quarry_hatch.h"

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
    if (part > 8 || !quarry_side_dump_instance(trailer))
        return 0;

    float progress;
    __builtin_memcpy(&progress, trailer + 0x1e4, sizeof progress);
    const float angle = quarry_tip_radians(progress);
    const QuarryTipHalfRotation tip = quarry_tip_half_rotation(angle);
    const float cosine = 1.0f - 2.0f * tip.sine * tip.sine;
    const float sine = 2.0f * tip.sine * tip.cosine;
    if (part == 8) {
        const float x = quarry_hatch_outer_x(QUARRY_HATCH_CENTER_Y) - QUARRY_HINGE_X;
        const float y = QUARRY_HATCH_CENTER_Y - QUARRY_HINGE_Y;
        *pose = (QuarryActuatorPose){
            .rotation = {0.0f, 0.0f, tip.sine, tip.cosine},
            .position = {QUARRY_HINGE_X + x * cosine - y * sine,
                         QUARRY_HINGE_Y + x * sine + y * cosine,
                         QUARRY_HATCH_CENTER_Z + QUARRY_HATCH_TRAVEL_Z * quarry_hatch_exposure(angle)},
        };
        return 1;
    }

    const float base_y = 1.134f;
    /* The tub pins are carried on the external underside clevises. */
    const float top_offset_y = 1.605f - QUARRY_HINGE_Y;
    const float delta_x = QUARRY_HINGE_X * (1.0f - cosine) - top_offset_y * sine;
    const float delta_y = QUARRY_HINGE_Y - base_y - QUARRY_HINGE_X * sine + top_offset_y * cosine;
    const float length = square_root(delta_x * delta_x + delta_y * delta_y);
    const float half_cosine = square_root((1.0f + delta_y / length) * 0.5f);

    /* The barrel stays at its pin. Each nested sleeve ends one third of the
       exposed stroke farther along the axis and keeps a fixed physical length. */
    const unsigned int sleeve = part % 4;
    const float barrel_length = 0.418f;
    const float sleeve_length = 0.435f;
    const float stroke = (length - barrel_length) / 3.0f;
    const float origin = sleeve == 0 ? 0.0f : barrel_length + sleeve * stroke - sleeve_length;
    *pose = (QuarryActuatorPose){
        .rotation = {0.0f, 0.0f, -delta_x / (2.0f * length * half_cosine), half_cosine},
        .position = {origin * delta_x / length, base_y + origin * delta_y / length,
                     part < 4 ? 3.225f : -3.685f},
    };
    return 1;
}
