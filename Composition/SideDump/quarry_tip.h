#ifndef QUARRY_TIP_H
#define QUARRY_TIP_H

#define QUARRY_HINGE_X (-1.05f)
#define QUARRY_HINGE_Y 1.59f
#define QUARRY_DISCHARGE_ANGLE 0x1.17e0d2p-1f /* 31.32 degrees */

extern const float quarry_tub_total_radians __attribute__((visibility("hidden")));

typedef struct { float sine, cosine; } QuarryTipHalfRotation;

static inline float quarry_tip_radians(float progress)
{
    if (!__builtin_isfinite(progress) || progress > 1.0f)
        progress = 1.0f;
    if (progress < 0.0f)
        progress = 0.0f;
    return (1.0f-progress)*quarry_tub_total_radians;
}

static inline QuarryTipHalfRotation quarry_tip_half_rotation(float radians)
{
    const float half = radians*0.5f;
    const float squared = half*half;
    /* These terms cover the 0..35 degree quaternion half-angle without a CRT. */
    const float sine = half * (1.0f + squared *
        (-1.0f/6.0f + squared*(1.0f/120.0f + squared*(-1.0f/5040.0f + squared/362880.0f))));
    const float cosine = 1.0f + squared *
        (-1.0f/2.0f + squared*(1.0f/24.0f + squared*(-1.0f/720.0f + squared/40320.0f)));
    return (QuarryTipHalfRotation){sine, cosine};
}

#endif
