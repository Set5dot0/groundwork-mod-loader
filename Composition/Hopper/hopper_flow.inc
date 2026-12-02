        /* The plate uncovers the rear of the throat first. Place the clod
         * between that fixed edge and the moving edge, including partially
         * open positions. The clod diameter sets the minimum flow opening. */
        const float travel = hopper_travel(progress);
        const float trailing_edge = HOPPER_GATE_CENTER_Z - HOPPER_GATE_HALF_LENGTH + travel;
        const float front = trailing_edge < HOPPER_THROAT_FRONT ? trailing_edge : HOPPER_THROAT_FRONT;
        const float gap = front - HOPPER_THROAT_BACK;
        if (gap < 0.20f) continue;
        const Vec3 outlet = {0, HOPPER_GATE_CENTER_Y - 0.16f, (HOPPER_THROAT_BACK + front) * 0.5f};
        const Vec3 exit = add(origin, rotate(outlet, rotation));
        /* The native solver stores world chassis and yaw velocities beside the
         * pose. Advect the stream with its outlet, ignoring teleport spikes
         * in the first step after a spawn or a transport. */
        Vec3 body_velocity = {0, 0, 0};
        __builtin_memcpy(&body_velocity, trailer + 0x194, sizeof body_velocity);
        if (!(body_velocity.x*body_velocity.x + body_velocity.y*body_velocity.y +
              body_velocity.z*body_velocity.z <= 80.0f*80.0f))
            body_velocity = (Vec3){0, 0, 0};
        const float yaw_rate = read_float(trailer + 0x1a4);
        if (yaw_rate >= -8.0f && yaw_rate <= 8.0f) {
            const Vec3 arm = rotate(outlet, rotation);
            body_velocity.x += yaw_rate * arm.z;
            body_velocity.z -= yaw_rate * arm.x;
        }
        const Vec3 velocity = add(body_velocity, rotate((Vec3){0, -1.30f, 0}, rotation));
        const float rate = 2.6f * gap / (HOPPER_THROAT_FRONT - HOPPER_THROAT_BACK);
