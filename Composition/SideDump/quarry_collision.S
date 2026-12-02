.intel_syntax noprefix
#include "quarry_check.inc"

.section .text,"ax",@progbits
.global quarry_platform_collision
.global quarry_world_floor
.global quarry_local_floor

quarry_platform_collision:
    pushfq
    quarry_matches rdx, 32
    jnz .Lquarry_collision
    popfq
    push rbp
    push r15
    push r14
    jmp quarry_platform_collision_resume
.Lquarry_collision:
    popfq
    # The on-foot collector uses the complete mesh-shaped hull. All machine
    # callers use the open stock Platform approach under the fifth wheel.
    xor r8d, r8d
    lea rax, [rip + quarry_player_boxes_after]
    cmp qword ptr [rsp], rax
    sete r8b
    jmp quarry_layout_boxes

# The two on-foot callers have the player state in this parent frame. Limit
# their upward step to the same 0.48 m as the native obstacle solver.
# The unbounded ceiling identifies machine queries to the support solver.
quarry_world_floor:
    quarry_matches rcx
    jz .Lstock_world_floor
    movss xmm3, dword ptr [rip + .Lno_height_limit]
    lea rax, [rip + quarry_player_floor_first_after]
    cmp qword ptr [rsp], rax
    je .Lplayer_height
    lea rax, [rip + quarry_player_floor_next_after]
    cmp qword ptr [rsp], rax
    jne .Lquery_world_floor
.Lplayer_height:
    mov rax, qword ptr [rbp + 0xa00]
    movss xmm3, dword ptr [rax + 0xff4]
    addss xmm3, dword ptr [rip + .Lplayer_step]
.Lquery_world_floor:
    sub rsp, 40
    call quarry_world_support
    jmp .Lreturn_floor
.Lstock_world_floor:
    push r15
    push r14
    push rsi
    jmp quarry_world_floor_continue

# Native machinery also tests contact in trailer-local coordinates.
quarry_local_floor:
    quarry_matches rcx
    jz .Lstock_local_floor
    sub rsp, 40
    call quarry_local_support
.Lreturn_floor:
    add rsp, 40
    xor eax, eax
    ucomiss xmm0, xmm0
    setnp al
    ret
.Lstock_local_floor:
    sub rsp, 0x68
    movaps xmmword ptr [rsp + 0x50], xmm6
    jmp quarry_local_floor_continue

.section .rodata,"a",@progbits
.p2align 2
.Lno_height_limit:
    .long 0x7f800000
.Lplayer_step:
    .float 0.48

.section .note.GNU-stack,"",@progbits
