#ifndef QUARRY_HATCH_H
#define QUARRY_HATCH_H

#include "quarry_tip.h"

/* The opening and gate travel are in the level tub's authored axes, in meters. */
#define QUARRY_HATCH_CENTER_Y 2.20f
#define QUARRY_HATCH_CENTER_Z (-0.10f)
#define QUARRY_HATCH_HALF_HEIGHT 0.16f
#define QUARRY_HATCH_HALF_WIDTH 0.34f
#define QUARRY_HATCH_TRAVEL_Z 0.77f
#define QUARRY_HATCH_OPEN_ANGLE_START 0.20f
#define QUARRY_HATCH_OPEN_ANGLE_END QUARRY_DISCHARGE_ANGLE
#define QUARRY_HATCH_WALL_SLOPE (0.32f / 0.54f)

static inline float quarry_hatch_outer_x(float y)
{
    return -0.78f - (y - 1.83f) * QUARRY_HATCH_WALL_SLOPE;
}

static inline float quarry_hatch_exposure(float tip)
{
    if (tip <= QUARRY_HATCH_OPEN_ANGLE_START)
        return 0.0f;
    if (tip >= QUARRY_HATCH_OPEN_ANGLE_END)
        return 1.0f;
    const float progress = (tip - QUARRY_HATCH_OPEN_ANGLE_START) /
                           (QUARRY_HATCH_OPEN_ANGLE_END - QUARRY_HATCH_OPEN_ANGLE_START);
    return progress * progress * (3.0f - 2.0f * progress);
}

#endif
