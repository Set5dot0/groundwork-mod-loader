#ifndef HOPPER_FILL_LEVEL_H
#define HOPPER_FILL_LEVEL_H
#include "hopper_geometry.h"
#include "quarry_capacity.h"

/* Width and length vary linearly inside each section. Simpson's integral of
 * their quadratic product is exact, including the tapered head and tail. */
static inline float area(HopperRing r)
{
    return 2.0f*r.half_width*(r.front-r.back);
}
static inline float layer_volume(HopperRing a, HopperRing b)
{
    return (b.y-a.y)*(area(a) + 4.0f*area(hopper_ring_at(a,b,0.5f)) + area(b))/6.0f;
}
static inline HopperRing ring_for_volume(float volume)
{
    if (!(volume > 0.0f)) return hopper_rings[0];
    if (volume > QUARRY_BED_CAPACITY_M3) volume = QUARRY_BED_CAPACITY_M3;
    for (unsigned i=1; i<sizeof(hopper_rings)/sizeof(hopper_rings[0]); ++i) {
        HopperRing a=hopper_rings[i-1], b=hopper_rings[i];
        float available=layer_volume(a,b);
        if (volume <= available) {
            float low=0, high=1;
            for (unsigned step=0; step<13; ++step) {
                float f=0.5f*(low+high);
                if (layer_volume(a,hopper_ring_at(a,b,f)) < volume) low=f;
                else high=f;
            }
            return hopper_ring_at(a,b,0.5f*(low+high));
        }
        volume-=available;
    }
    return hopper_rings[3];
}
#endif
