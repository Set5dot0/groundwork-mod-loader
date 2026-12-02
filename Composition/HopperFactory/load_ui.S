.intel_syntax noprefix
.section .text,"ax",@progbits

# Each of these native calls originally cloned the driven truck's purchase
# identity. The machine slot remains the tractor's slot in the native order.
.macro silo_identity name, world
.global \name
\name:
    mov r9, rdx
    mov rdx, \world
    jmp hopper_silo_identity
.endm

silo_identity hopper_silo_key_input, r12
silo_identity hopper_silo_key_input_card, "QWORD PTR [rbp+0x1a8]"
silo_identity hopper_silo_key_hud, "QWORD PTR [rbp+0x6b8]"
silo_identity hopper_silo_key_cancel, r14

.global hopper_silo_hud_chute
hopper_silo_hud_chute:
    mov r8, r13
    jmp hopper_silo_prompt_aligned

.global hopper_silo_input_chute
hopper_silo_input_chute:
    mov r8, r12
    jmp hopper_silo_prompt_factory

.section .note.GNU-stack,"",@progbits
