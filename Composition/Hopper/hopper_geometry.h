#ifndef HOPPER_GEOMETRY_H
#define HOPPER_GEOMETRY_H
/* glTF and native body-local coordinates are metres, Y up and +Z forward. */
#define HOPPER_GATE_CENTER_Y 0.76f
#define HOPPER_GATE_CENTER_Z 0.43f
#define HOPPER_GATE_STROKE 1.22f
#define HOPPER_GATE_HALF_LENGTH 0.57f
#define HOPPER_THROAT_BACK (-0.10f)
#define HOPPER_THROAT_FRONT 0.96f

typedef struct { float half_width, y, back, front; } HopperRing;
static const HopperRing hopper_rings[] = {
    {0.52f, 0.80f, -0.10f, 0.96f}, {0.92f, 1.70f, -3.05f, 3.22f},
    {1.18f, 2.28f, -4.95f, 5.15f}, {1.23f, 3.45f, -4.97f, 5.17f}
};
static inline float hopper_travel(float progress)
{
    if (!(progress >= 0.0f && progress <= 1.0f)) return 0;
    return (1.0f - progress) * HOPPER_GATE_STROKE;
}
static inline HopperRing hopper_ring_at(HopperRing a, HopperRing b, float f)
{
    return (HopperRing){a.half_width + f*(b.half_width-a.half_width), a.y + f*(b.y-a.y),
                        a.back + f*(b.back-a.back), a.front + f*(b.front-a.front)};
}
#endif
