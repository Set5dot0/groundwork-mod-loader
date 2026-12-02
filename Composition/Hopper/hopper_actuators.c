#include "hopper_geometry.h"
#define NATIVE __attribute__((ms_abi, visibility("hidden")))
typedef struct { float rotation[4], position[3]; } GatePose;
extern NATIVE int quarry_side_dump_instance(const unsigned char *trailer);

NATIVE int quarry_actuator_transform(const unsigned char *trailer, unsigned int part, GatePose *pose)
{
    if (part != 8 || !quarry_side_dump_instance(trailer)) return 0;
    float progress;
    __builtin_memcpy(&progress, trailer + 0x1e4, sizeof progress);
    *pose = (GatePose){{0,0,0,1}, {0, HOPPER_GATE_CENTER_Y, HOPPER_GATE_CENTER_Z + hopper_travel(progress)}};
    return 1;
}
