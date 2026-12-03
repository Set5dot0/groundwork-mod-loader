.intel_syntax noprefix
.section .train_code,"ax",@progbits

# The suspension module classifies the machine once at substep entry and writes
# the boolean to an unused Win64 incoming home slot. Keep flags, including the
# condition across the front/rear table loads, and every unrelated register.
.set mode_after_pushfq, 0xce8
# Use the macros below directly: local labels use the expansion index.
.macro fixed name, op, reg, stock, chosen, size=dword
.global wheel_\name
wheel_\name:
    pushfq
    cmp byte ptr [rsp + mode_after_pushfq], 1
    jne .Lstock\@
    popfq
    \op \reg, \size ptr [rip + \chosen]
    jmp wheel_end_\name
.Lstock\@:
    popfq
    \op \reg, \size ptr [rip + \stock]
    jmp wheel_end_\name
.endm

fixed slope_distance, movss, xmm3, wheel_stock_halfbase, .Lhalfbase
fixed slope_grade, divss, xmm7, wheel_stock_base, .Lbase
fixed steering_base, movss, xmm9, wheel_stock_base, .Lbase
# Ackermann geometry uses the front steering pivots. The ground footprint is
# centred on the tire tread, which is 8.5 mm inboard of each front pivot.
fixed steering_in, movss, xmm1, wheel_stock_negative_track, .Lsteer_left
fixed steering_out, addss, xmm8, wheel_stock_positive_track, .Lsteer_right
# In 0.1.4.9 the native front wheels are read from [rsp + 0x140].
# The two legacy hook names follow the 0.1.4.8 load order. Keep their
# stock operands and place the Coupe centres in the native axle slots.
fixed front_centres, movups, xmm1, wheel_stock_front, .Lrear, xmmword
fixed rear_centres, movups, xmm1, wheel_stock_rear, .Lfront, xmmword

# Model coordinates measured from the ground datum. The native chassis uses a
# datum 0.72 m above it. The rotated offset and the scalar offset must agree.
.global wheel_rotated_height
wheel_rotated_height:
    pushfq
    cmp byte ptr [rsp + mode_after_pushfq], 1
    jne .Lrot_stock
    popfq
    push rax
    lea rax, [rip + .Loffset_pairs]
    movq xmm7, qword ptr [rax + rdi * 8]
    mulps xmm7, xmm6
    pop rax
    jmp wheel_end_rotated_height
.Lrot_stock:
    popfq
    movaps xmm7, xmmword ptr [rsp + 0x550]
    jmp wheel_end_rotated_height

.global wheel_scalar_height
wheel_scalar_height:
    pushfq
    cmp byte ptr [rsp + mode_after_pushfq], 1
    jne .Lscalar_stock
    popfq
    push rax
    lea rax, [rip + .Loffset_pairs]
    movss xmm2, dword ptr [rax + rdi * 8]
    pop rax
    jmp wheel_end_scalar_height
.Lscalar_stock:
    popfq
    movss xmm2, dword ptr [rip + wheel_stock_height]
    jmp wheel_end_scalar_height

# During contact sampling, [rsp+0x4c0] holds the one-based wheel number.
# During force application RDI holds the zero-based wheel number. The final
# contact pass stores the validated index in RCX (0..3).
.macro axle_compare which
.ifc \which,probe
    cmp qword ptr [rsp + 0x4c8], 2
    ja 1f
.else
.ifc \which,force
    cmp r12, 0x68  # two 0x34-byte wheel records
    jae 1f
.else
    cmp \which, 2
    jae 1f
.endif
.endif
.endm
.macro axle name, op, reg, stock, front, rear, which
.global wheel_\name
wheel_\name:
    pushfq
    cmp byte ptr [rsp + mode_after_pushfq], 1
    jne .Lstock\@
    axle_compare \which
    popfq
    \op \reg, dword ptr [rip + \front]
    jmp wheel_end_\name
1:  popfq
    \op \reg, dword ptr [rip + \rear]
    jmp wheel_end_\name
.Lstock\@:
    popfq
    \op \reg, dword ptr [rip + \stock]
    jmp wheel_end_\name
.endm

axle contact_depth_a, movss, xmm0, wheel_stock_radius, .Lrf, .Lrr, probe
axle contact_depth_b, movss, xmm1, wheel_stock_radius, .Lrf, .Lrr, probe
axle terrain_lead, movss, xmm2, wheel_stock_lead, .Llead_f, .Llead_r, probe
axle angular_speed, divss, xmm1, wheel_stock_radius, .Lrf, .Lrr, force
axle tread_speed, mulss, xmm9, wheel_stock_radius, .Lrf, .Lrr, force
axle load_torque, mulss, xmm0, wheel_stock_radius, .Lrf, .Lrr, force
axle drive_torque, mulss, xmm2, wheel_stock_radius, .Lrf, .Lrr, force
axle rolling_limit, movss, xmm2, wheel_stock_radius, .Lrf, .Lrr, force
axle slip_torque, mulss, xmm2, wheel_stock_neg_radius, .Lnrf, .Lnrr, force
axle contact_speed, mulss, xmm4, wheel_stock_radius, .Lrf, .Lrr, rcx

# The solver accepts one radius for its shared linked-wheel operation and its
# whole-vehicle load estimate; both receive the mean of the four radii.
fixed load_arm, mulss, xmm1, wheel_stock_radius, .Lmean
fixed fallback_load_arm, movss, xmm1, wheel_stock_fallback_mass_arm, .Ldefault_mass_arm

# Convert a summed four-wheel rotation into actual linear speed before it is
# fed to the linked-wheel solver. XMM10/9 are front rates, XMM8/7 rear rates.
.global wheel_all_speeds
wheel_all_speeds:
    pushfq
    cmp byte ptr [rsp + mode_after_pushfq], 1
    jne .Lspeeds_stock
    popfq
    lea rsp, [rsp - 16]
    movdqu xmmword ptr [rsp], xmm1
    movaps xmm0, xmm10
    addss xmm0, xmm9
    mulss xmm0, dword ptr [rip + .Lrf]
    movaps xmm1, xmm8
    addss xmm1, xmm7
    mulss xmm1, dword ptr [rip + .Lrr]
    addss xmm0, xmm1
    andps xmm0, xmmword ptr [rip + wheel_stock_abs]
    xorps xmm0, xmmword ptr [rip + .Lsign_x]
    movdqu xmm1, xmmword ptr [rsp]
    lea rsp, [rsp + 16]
    jmp wheel_end_all_speeds
.Lspeeds_stock:
    popfq
    mulss xmm0, dword ptr [rip + wheel_stock_neg_radius]
    jmp wheel_end_all_speeds

.global wheel_linked_radius
wheel_linked_radius:
    pushfq
    cmp byte ptr [rsp + mode_after_pushfq], 1
    jne .Llink_stock
    popfq
    mov dword ptr [rsp + 0x30], 0x3eaa3d71 # 0.3325f
    jmp wheel_end_linked_radius
.Llink_stock:
    popfq
    mov dword ptr [rsp + 0x30], 0x3ebba5e3
    jmp wheel_end_linked_radius

# The external shape query takes tire half width, radius and a radius plus
# search margin. Both call sites prepare the same ordered shape.
.macro obstacle name, margin_front, margin_rear, margin_stock
.global wheel_\name
wheel_\name:
    pushfq
    cmp byte ptr [rsp + mode_after_pushfq], 1
    jne .Lob_stock\@
    cmp qword ptr [rsp + 0x4c8], 2
    ja .Lob_rear\@
    popfq
    mov dword ptr [rsp + 0x20], 0x3df0a3d7 # 0.1175f
    mov dword ptr [rsp + 0x28], 0x3ea8f5c3 # 0.33f
    mov dword ptr [rsp + 0x30], \margin_front
    jmp wheel_end_\name
.Lob_rear\@:
    popfq
    mov dword ptr [rsp + 0x20], 0x3e170a3d # 0.1475f
    mov dword ptr [rsp + 0x28], 0x3eab851f # 0.335f
    mov dword ptr [rsp + 0x30], \margin_rear
    jmp wheel_end_\name
.Lob_stock\@:
    popfq
    mov dword ptr [rsp + 0x20], 0x3e0a0f91
    mov dword ptr [rsp + 0x28], 0x3ebba5e3
    mov dword ptr [rsp + 0x30], \margin_stock
    jmp wheel_end_\name
.endm
obstacle shape_cast_a, 0x3eb851ec, 0x3ebae148, 0x3ecb020c
obstacle shape_cast_b, 0x3eae147b, 0x3eb0a3d7, 0x3ec0c49b

# The ground sampler is a nested routine. Check its saved return address is
# inside this substep's contact loop before accessing that caller's frame.
# Save the selected tire dimensions in the sampler's incoming Win64 home area.
# Offset 0x198 is the saved return address; parent RSP = helper RSP+0x1a0.
.global wheel_sampler_entry
wheel_sampler_entry:
    mov rsi, rdx
    mov rdi, rcx
    pushfq
    push rax
    mov dword ptr [rsp + 0x1b0], 0
    lea rax, [rip + wheel_probe_first_return]
    cmp qword ptr [rsp + 0x1a8], rax
    jb .Lsampler_done
    lea rax, [rip + wheel_probe_last_return]
    cmp qword ptr [rsp + 0x1a8], rax
    ja .Lsampler_done
    cmp byte ptr [rsp + 0x1b0 + 0xce0], 1
    jne .Lsampler_done
    mov eax, 1
    cmp qword ptr [rsp + 0x1b0 + 0x4c0], 2
    jbe .Lsampler_save
    mov eax, 2
.Lsampler_save:
    mov dword ptr [rsp + 0x1b0], eax
.Lsampler_done:
    pop rax
    popfq
    jmp wheel_end_sampler_entry

.macro sample name, op, reg, stock, front, rear, size
.global wheel_\name
wheel_\name:
    pushfq
    cmp dword ptr [rsp + 0x1a8], 1
    jb .Lsam_stock\@
    jne .Lsam_rear\@
    popfq
    \op \reg, \size ptr [rip + \front]
    jmp wheel_end_\name
.Lsam_rear\@:
    popfq
    \op \reg, \size ptr [rip + \rear]
    jmp wheel_end_\name
.Lsam_stock\@:
    popfq
    \op \reg, \size ptr [rip + \stock]
    jmp wheel_end_\name
.endm
sample width_xz, movaps, xmm1, wheel_stock_width_xz, .Lwf, .Lwr, xmmword
sample width_y, movss, xmm1, wheel_stock_width_y, .Lwf, .Lwr, dword
sample circumference, mulps, xmm0, wheel_stock_ring, .Lring_f, .Lring_r, xmmword

.section .rodata.coupe_wheels,"a",@progbits
.p2align 4
.Lfront: .float 0.8105, 1.28, -0.8105, 1.28
.Lrear: .float 0.7995, -1.28, -0.7995, -1.28
.Loffset_pairs: .float -0.39,0.39,-0.39,0.39,-0.385,0.385,-0.385,0.385
.Lwf: .float 0.1175,0.1175,0,0
.Lwr: .float 0.1475,0.1475,0,0
.Lring_f: .float -0.33,0.33,0,0
.Lring_r: .float -0.335,0.335,0,0
.Lsign_x: .long 0x80000000,0,0,0
.Lhalfbase: .float 1.28
.Lbase: .float 2.56
.Lsteer_left: .float -0.819
.Lsteer_right: .float 0.819
.Lrf: .float 0.33
.Lrr: .float 0.335
.Lnrf: .float -0.33
.Lnrr: .float -0.335
.Llead_f: .float 0.2145
.Llead_r: .float 0.21775
.Lmean: .float 0.3325
.Ldefault_mass_arm: .float 648.375
.section .note.GNU-stack,"",@progbits
