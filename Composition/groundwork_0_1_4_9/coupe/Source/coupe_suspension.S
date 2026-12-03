.intel_syntax noprefix
.section .train_code,"ax",@progbits

# The pickup chassis wrapper calls the substep here with RCX = MachineState+0x44c.
# Win64 gives the substep a private, unused home area. Tag one byte of that
# invocation only, including when different machines tick on different threads.
.global coupe_suspension_substep
coupe_suspension_substep:
    mov byte ptr [rsp+8], 0
    cmp byte ptr [rcx + 0x616 - 0x44c], 11
    jne .Lbegin
    push rcx
    sub rsp, 0x20
    lea rcx, [rcx-0x44c]
    call coupe_identity_matches
    add rsp, 0x20
    pop rcx
    mov byte ptr [rsp+8], al
.Lbegin:
    jmp suspension_native_substep

# The machine is classified once for this solver invocation. Its original
# stack home is at RSP+0xce0 after the native pushes and local allocation.
# The native load instructions do not change flags; some continuations use
# the carry/zero/parity state from their preceding floating point comparisons.
.macro select_constant name, instruction, reg, size, road, stock
.global coupe_suspension_\name
coupe_suspension_\name:
    pushfq
    cmp byte ptr [rsp+0xce8], 1
    jne .Lstock\@
    \instruction \reg, \size ptr [rip+.L\road]
    popfq
    jmp suspension_after_\name
.Lstock\@:
    \instruction \reg, \size ptr [rip+suspension_stock_\stock]
    popfq
    jmp suspension_after_\name
.endm

select_constant lower_probe, movss, xmm15, dword, extension, extension
select_constant upper_probe, movss, xmm15, dword, compression, compression
select_constant upper_probe_search, movss, xmm9, dword, compression, compression
select_constant upper_probe_miss, movss, xmm15, dword, compression, compression
select_constant upper_probe_ray, movss, xmm15, dword, compression, compression
select_constant midpoint, movss, xmm12, dword, midpoint, midpoint
select_constant lower_bracket, movss, xmm15, dword, extension, extension
select_constant quarters, lea, rcx, byte, quarters, quarters
select_constant lower_contact, movss, xmm15, dword, extension, extension
select_constant upper_contact, movss, xmm3, dword, compression, compression
select_constant lower_sweep, movss, xmm1, dword, extension, extension
select_constant upper_sweep, movss, xmm0, dword, compression, compression
select_constant full_extension, movss, xmm14, dword, extension, extension
select_constant lower_pair, movsd, xmm4, qword, lower_pair, lower_pair
select_constant upper_pair, movsd, xmm2, qword, upper_pair, upper_pair

# The support-force term is in XMM9 at this site. Add the rear preload
# before native damping and support-force clamping.
.global coupe_suspension_speed_damping
coupe_suspension_speed_damping:
    pushfq
    cmp byte ptr [rsp+0xce8], 1
    jne .Lstock_damping
    cmp rdi, 2
    jb .Lcoupe_damping
    addss xmm9, dword ptr [rip+.Lrear_ride_height_preload]
.Lcoupe_damping:
    lea rax, [rip+.Lhigh_damping]
    popfq
    jmp suspension_after_speed_damping
.Lstock_damping:
    lea rax, [rip+suspension_stock_high_damping]
    popfq
    jmp suspension_after_speed_damping

# Select the native support calculation's axle inputs. The weight share and
# gravitational preload retain native static equilibrium at the stock chassis
# mass. The front and rear use separately tuned rates throughout the stroke.
.global coupe_suspension_axle
coupe_suspension_axle:
    cmp byte ptr [rsp+0xce0], 1
    jne .Lstock_axle
    # Preserve the stock intermediate vectors loaded before the axle branch.
    movaps xmm2, xmmword ptr [rsp + 0x350]
    movaps xmm1, xmmword ptr [rsp + 0x80]
    cmp rdi, 2
    jae .Lrear_axle
    movss xmm5, dword ptr [rip+.Lfront_bump_start]
    movss xmm3, dword ptr [rip+.Lfront_damping]
    movss xmm4, dword ptr [rip+.Lfront_fast_rate]
    movss xmm0, dword ptr [rip+.Lfront_spring]
    movss xmm9, dword ptr [rip+suspension_stock_front_share]
    movss xmm13, dword ptr [rip+.Lfront_progression]
    jmp suspension_apply_axle
.Lrear_axle:
    movss xmm5, dword ptr [rip+.Lrear_bump_start]
    movss xmm3, dword ptr [rip+.Lrear_damping]
    movss xmm4, dword ptr [rip+.Lrear_fast_rate]
    movss xmm0, dword ptr [rip+.Lrear_spring]
    movss xmm9, dword ptr [rip+suspension_stock_rear_share]
    movss xmm13, dword ptr [rip+.Lrear_progression]
    jmp suspension_apply_axle
.Lstock_axle:
    movss xmm4, dword ptr [rip+suspension_stock_front_fast_rate]
    jmp suspension_after_axle

.section .rodata.coupe_suspension,"a",@progbits
.p2align 3
# Limit upward wheel travel to the space under the coupe's fenders. The probe
# midpoint and quarters follow the same range as the solver's hard stops.
.Lextension:          .float -0.072
.Lcompression:        .float 0.026
.Lmidpoint:           .float -0.023
.Lquarters:           .float -0.0475, 0.0015
.Llower_pair:         .float -8.0, -0.072
.Lupper_pair:         .float 8.0, 0.026
.Lfront_spring:       .float 101200.0
.Lrear_spring:        .float 116380.0
.Lfront_damping:      .float 0.68
.Lrear_damping:       .float 0.72
.Lhigh_damping:       .float 0.82, 0.87
.Lfront_bump_start:   .float 0.011
.Lrear_bump_start:    .float 0.013
.Lfront_progression:  .float 94875.0
.Lrear_progression:   .float 108790.0
.Lfront_fast_rate:    .float 141680.0
.Lrear_fast_rate:     .float 158125.0
# 20 mm at the rear spring's linear rate closes the modeled fender-gap difference.
.Lrear_ride_height_preload: .float 2327.6

.section .note.GNU-stack,"",@progbits
