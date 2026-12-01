.intel_syntax noprefix

.section .text,"ax",@progbits
.global quarry_platform_collision

# Substitute geometry only for the platform donor. Re-enter the native
# function immediately after its displaced pushes for every other trailer.
quarry_platform_collision:
    cmp byte ptr [rdx + 0x230], 1
    je quarry_layout_boxes
    push rbp
    push r15
    push r14
    jmp quarry_platform_collision_resume

.section .note.GNU-stack,"",@progbits
