.intel_syntax noprefix
#include "quarry_check.inc"

.section .text,"ax",@progbits
.global quarry_platform_reset_default
.global quarry_platform_snap_default, quarry_platform_step_attach, quarry_platform_inline_step_attach
.global quarry_platform_g_attach, quarry_platform_restore_default
.global quarry_platform_action_select, quarry_platform_action_gate
.global quarry_platform_stable_height

# Only a recorded Quarry instance receives the custom tub defaults.
quarry_platform_reset_default:
    movups xmmword ptr [rsi + 0x1e4], xmm10
    pushfq
    quarry_matches rsi
    jz .Lreset_continue
    mov dword ptr [rsi + 0x1e4], 0x3f800000
.Lreset_continue:
    popfq
    jmp quarry_platform_reset_default_return

quarry_platform_snap_default:
    mov byte ptr [rsi + rdi + 0x232], 2
    mov dword ptr [rsi + rdi + 0x1e4], 0
    pushfq
    quarry_matches "rsi + rdi"
    jz .Lsnap_continue
    mov dword ptr [rsi + rdi + 0x1e4], 0x3f800000
.Lsnap_continue:
    popfq
    jmp quarry_platform_snap_default_return

quarry_platform_step_attach:
    mov byte ptr [rsi + 0x232], 2
    pushfq
    quarry_matches rsi
    jz .Lattach_continue
    mov dword ptr [rsi + 0x1e4], 0x3f800000
.Lattach_continue:
    popfq
    jmp quarry_platform_step_attach_return

quarry_platform_inline_step_attach:
    mov byte ptr [rdi + 0x232], 2
    pushfq
    quarry_matches rdi
    jz .Linline_attach_continue
    mov dword ptr [rdi + 0x1e4], 0x3f800000
.Linline_attach_continue:
    popfq
    jmp quarry_platform_inline_step_attach_return

quarry_platform_g_attach:
    mov byte ptr [rdi + 0x232], cl
    pushfq
    quarry_matches rdi
    jz .Lg_continue
    mov dword ptr [rdi + 0x1e4], 0x3f800000
.Lg_continue:
    popfq
    jmp quarry_platform_g_attach_return

quarry_platform_restore_default:
    movlps qword ptr [r13 + 0x1e4], xmm1
    pushfq
    quarry_matches r13
    jz .Lrestore_continue
    cmp byte ptr [r13 + 0x232], 0
    jne .Lrestore_continue
    mov dword ptr [r13 + 0x1e4], 0x3f800000
.Lrestore_continue:
    popfq
    jmp quarry_platform_restore_default_return

# Expose an immediately coupled, already-closed platform as stage 4 only
# to the load-control state machine. The persisted G/hitch state remains 2.
quarry_platform_action_select:
    pushfq
    cmp byte ptr [rax + rcx + 0x232], 2
    jne .Lselect_native
    quarry_matches "rax + rcx"
    jz .Lselect_native
    cmp dword ptr [rax + rcx + 0x1e4], 0x3f800000
    jne .Lselect_native
    mov eax, 4
    jmp .Lselect_continue
.Lselect_native:
    movzx eax, byte ptr [rax + rcx + 0x232]
.Lselect_continue:
    popfq
    jmp quarry_platform_action_select_return

quarry_platform_action_gate:
    movzx eax, byte ptr [rsi + r14 + 0x232]
    pushfq
    cmp al, 2
    jne .Lgate_continue
    quarry_matches "rsi + r14"
    jz .Lgate_continue
    cmp dword ptr [rsi + r14 + 0x1e4], 0x3f800000
    jne .Lgate_continue
    mov eax, 4
.Lgate_continue:
    popfq
    jmp quarry_platform_action_gate_return

# The stock Platform raises its frame as the ramps lower. Feed the chassis
# height calculation the transport value for Quarry only. The actual progress
# still drives the tub, discharge, hitch state, and its moving colliders.
quarry_platform_stable_height:
    pushfq
    quarry_matches r15
    jz .Lheight_native
    movss xmm0, dword ptr [rip + .Ltransport_progress]
    jmp .Lheight_continue
.Lheight_native:
    movss xmm0, dword ptr [r15 + 0x1e4]
.Lheight_continue:
    popfq
    jmp quarry_platform_stable_height_return


#include "trailer_turn.inc"

# The native target has already been normalized. This site follows the
# tanker's optional hook so either trailer can use the same towing solver.
.macro quarry_turn name, next
    .global \name
\name:
    pushfq
    quarry_matches rsi
    jz .Lquarry_turn_publish\@
    limit_towed_heading rsi
.Lquarry_turn_publish\@:
    popfq
    movaps xmm6, xmm0
    movss DWORD PTR [rsi+0x1e0], xmm0
    jmp \next
.endm
quarry_turn quarry_turn_vehicle, quarry_turn_vehicle_next
quarry_turn quarry_turn_trailer, quarry_turn_trailer_next

.section .rodata,"a",@progbits
.p2align 2
.Ltransport_progress:
    .float 1.0

.section .note.GNU-stack,"",@progbits
