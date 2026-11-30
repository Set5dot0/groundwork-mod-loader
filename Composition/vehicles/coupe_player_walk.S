.intel_syntax noprefix
.section .train_code,"ax",@progbits
.global coupe_player_walk
.type coupe_player_walk, @function

# This branch is used by the native on-foot obstruction solver for kind 0x0b.
# RBP-0x40 contains an owned temporary copy of the current vehicle record.
coupe_player_walk:
    push rax
    push rcx
    sub rsp, 0x20
    lea rcx, [rbp - 0x40]
    call combined_pickup_variant
    cmp eax, 1
    lea rsp, [rsp + 0x20]
    pop rcx
    pop rax
    jb .Lstock
    ja .Lpaydirt

    movss xmm6, dword ptr [rip + .Lhalf_length]

    # Replay the stock trig block with the already-aligned native frame.
    movss xmm11, dword ptr [rbp + 0x560]
    movaps xmm0, xmm11
    call coupe_player_walk_cosf
    movaps xmm10, xmm0
    movaps xmm0, xmm11
    call coupe_player_walk_sinf
    movss xmm2, dword ptr [rbp + 0x554]
    movss xmm1, dword ptr [rbp + 0x55c]

    # Advance the footprint center along local +Z. The stock solver uses the
    # unchanged original vehicle record and receives the new center in XMM2/1.
    movss xmm4, dword ptr [rip + .Lcenter_along]
    movaps xmm5, xmm4
    mulss xmm4, xmm0
    mulss xmm5, xmm10
    addss xmm2, xmm4
    addss xmm1, xmm5

    # Measure longitudinal position in the rotated, centered footprint.
    mov r11, qword ptr [rbp + 0x940]
    movss xmm4, dword ptr [r11 + 0xff0]
    movss xmm5, dword ptr [r11 + 0xff8]
    subss xmm4, xmm2
    subss xmm5, xmm1
    mulss xmm4, xmm0
    mulss xmm5, xmm10
    addss xmm4, xmm5
    addss xmm4, xmm6
    mulss xmm4, dword ptr [rip + .Lprofile_units_per_meter]
    xorps xmm5, xmm5
    maxss xmm4, xmm5
    minss xmm4, dword ptr [rip + .Lprofile_last_index]
    cvttss2si r9d, xmm4
    cvtsi2ss xmm5, r9d
    subss xmm4, xmm5

    # Adjacent cross-sections join continuously across the full profile.
    lea r10, [rip + .Lprofile]
    movss xmm7, dword ptr [r10 + r9 * 4]
    movss xmm3, dword ptr [r10 + r9 * 4 + 4]
    subss xmm3, xmm7
    mulss xmm3, xmm4
    addss xmm7, xmm3
    jmp coupe_player_walk_solve

.Lpaydirt:
    movss xmm6, dword ptr [rip + .Lpaydirt_half_length]
    movss xmm7, dword ptr [rip + .Lpaydirt_half_width]
    jmp paydirt_player_walk_rectangular

.Lstock:
    movss xmm6, dword ptr [rip + coupe_player_walk_stock_length]
    jmp coupe_player_walk_stock

.size coupe_player_walk, . - coupe_player_walk

.section .rodata.coupe_player_walk,"a",@progbits
.p2align 3
.p2align 2
# The fitted XZ projection has longitudinal limits −2.015...+2.330 m.
# Each table value bounds the projected convex bodies within ±0.09 m
# longitudinally and includes 0.14 m of native-style lateral clearance.
# Neighboring knot values add the measured interpolation shortfall and
# 1 mm rounding so that the interpolated width covers the original fit.
.Lpaydirt_half_length: .float 0.43
.Lpaydirt_half_width:  .float 0.54
.Lhalf_length:   .float 2.2625
.Lcenter_along:  .float 0.1575
.Lprofile_units_per_meter: .float 28.287292817680
.Lprofile_last_index: .float 127.99999000
.Lprofile:
    .float 0.3013, 0.7275, 0.7444, 0.8967, 0.9772, 0.9767, 0.9984, 1.0201
    .float 1.0419, 1.0669, 1.0786, 1.0809, 1.0833, 1.0850, 1.0861, 1.0868
    .float 1.0872, 1.0870, 1.0870, 1.0870, 1.0871, 1.0870, 1.0868, 1.0868
    .float 1.0870, 1.0867, 1.0860, 1.0859, 1.0859, 1.0859, 1.0856, 1.0853
    .float 1.0849, 1.0849, 1.0838, 1.0819, 1.0805, 1.0794, 1.0783, 1.0772
    .float 1.0761, 1.0750, 1.0739, 1.0728, 1.0717, 1.0706, 1.0695, 1.0684
    .float 1.0673, 1.0662, 1.0662, 1.0662, 1.0663, 1.0663, 1.0664, 1.0665
    .float 1.0665, 1.0666, 1.0666, 1.0667, 1.0668, 1.0668, 1.0669, 1.0669
    .float 1.0670, 1.0671, 1.0671, 1.0673, 1.0684, 1.0695, 1.0707, 1.0718
    .float 1.0729, 1.1653, 1.2230, 1.2230, 1.2230, 1.2230, 1.2230, 1.2227
    .float 1.2208, 1.2164, 1.2057, 1.1847, 1.1276, 1.0813, 1.0813, 1.0814
    .float 1.0836, 1.0862, 1.0876, 1.0883, 1.0892, 1.0899, 1.0907, 1.0912
    .float 1.0910, 1.0910, 1.0910, 1.0911, 1.0910, 1.0908, 1.0907, 1.0901
    .float 1.0893, 1.0883, 1.0874, 1.0869, 1.0866, 1.0892, 1.0834, 1.0682
    .float 1.0556, 1.0432, 1.0283, 1.0128, 0.9977, 0.9825, 0.9679, 0.9517
    .float 0.9345, 0.9147, 0.8922, 0.8860, 0.8434, 0.7331, 0.6234, 0.5847
    .float 0.2197

.section .note.GNU-stack,"",@progbits
