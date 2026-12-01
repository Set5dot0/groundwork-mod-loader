.intel_syntax noprefix
#include "quarry_check.inc"

.section .text,"ax",@progbits
.global quarry_platform_collision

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
    jmp quarry_layout_boxes

.section .note.GNU-stack,"",@progbits
