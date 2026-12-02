/* Called after the shared iterator has validated the body rotation and built
 * the stock descriptor. The side tub's saved cell Z axis starts at its tail. */
WIN HIDDEN void sidedump_configure_receiver(unsigned char *target,const unsigned char *trailer)
{
    Rotation orientation;
    Point translation;
    if (load_pose(trailer,&orientation,&translation))
        configure_bed_shape(target,orientation,bed_origin(orientation,translation));
}
