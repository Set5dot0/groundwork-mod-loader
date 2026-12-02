#define NATIVE __attribute__((ms_abi,visibility("hidden")))
typedef unsigned char Byte;
extern NATIVE int quarry_trailer_kind(const Byte *trailer);

#define DECLARE_TRAILER(prefix) \
    extern NATIVE void *prefix##_layout_boxes(void *,const Byte *,unsigned); \
    extern NATIVE float prefix##_world_support(const Byte *,float,float,float); \
    extern NATIVE float prefix##_local_support(const Byte *,float,float); \
    extern NATIVE int prefix##_actuator_transform(const Byte *,unsigned,void *); \
    extern NATIVE int prefix##_native_fill_pose(const Byte *,Byte *,void *)
DECLARE_TRAILER(hopper);
DECLARE_TRAILER(sidedump);

/* The collision assembly has already matched one of the two custom types.
 * Pose hooks also see ordinary platform trailers, which retain the native pose. */
NATIVE void *quarry_layout_boxes(void *out,const Byte *trailer,unsigned on_foot)
{
    if (quarry_trailer_kind(trailer)==1) return hopper_layout_boxes(out,trailer,on_foot);
    return sidedump_layout_boxes(out,trailer,on_foot);
}
NATIVE float quarry_world_support(const Byte *trailer,float x,float z,float max_y)
{
    if (quarry_trailer_kind(trailer)==1) return hopper_world_support(trailer,x,z,max_y);
    return sidedump_world_support(trailer,x,z,max_y);
}
NATIVE float quarry_local_support(const Byte *trailer,float x,float z)
{
    if (quarry_trailer_kind(trailer)==1) return hopper_local_support(trailer,x,z);
    return sidedump_local_support(trailer,x,z);
}
NATIVE int quarry_actuator_transform(const Byte *trailer,unsigned part,void *pose)
{
    switch (quarry_trailer_kind(trailer)) {
    case 1: return hopper_actuator_transform(trailer,part,pose);
    case 2: return sidedump_actuator_transform(trailer,part,pose);
    default: return 0;
    }
}
NATIVE int quarry_fill_pose(const Byte *trailer,Byte *world,void *pose)
{
    switch (quarry_trailer_kind(trailer)) {
    case 1: return hopper_native_fill_pose(trailer,world,pose);
    case 2: return sidedump_native_fill_pose(trailer,world,pose);
    default: return 0;
    }
}
