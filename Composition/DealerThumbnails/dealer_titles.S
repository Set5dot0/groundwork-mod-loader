#include "dealer_thumbnails.h"

.intel_syntax noprefix
.section .train_code,"ax",@progbits
.global dealer_refresh_title

# This call originally allocated the string for a refreshed detail Text node.
# The caller uses r15 and r12 to copy its selected title into that allocation.
dealer_refresh_title:
#if DEALER_COUPE
    cmp byte ptr [rbp + 0x7c0], 0
    jne .Lafter_coupe
    cmp byte ptr [rbp + 0x798], 2
    jne .Lafter_coupe
    lea r15, [rip + .Lcoupe]
    mov r12d, .Lcoupe_end - .Lcoupe
    jmp .Lallocate
.Lafter_coupe:
#endif
#if DEALER_SLOTS
    cmp byte ptr [rbp + 0x7c0], 0
    jne .Lafter_slots
    cmp byte ptr [rbp + 0x798], DEALER_SLOTS_SUBTYPE
    jne .Lafter_slots
    lea r15, [rip + .Lslots]
    mov r12d, .Lslots_end - .Lslots
    jmp .Lallocate
.Lafter_slots:
#endif
#if DEALER_TANKER
    cmp byte ptr [rbp + 0x7c0], 3
    jne .Lafter_tanker
    cmp byte ptr [rbp + 0x798], 1
    jne .Lafter_tanker
    lea r15, [rip + .Ltanker]
    mov r12d, .Ltanker_end - .Ltanker
    jmp .Lallocate
.Lafter_tanker:
#endif
#if DEALER_HOPPER
    cmp byte ptr [rbp + 0x7c0], 2
    jne .Lafter_hopper
    cmp byte ptr [rbp + 0x798], 0x83
    jne .Lafter_hopper
    lea r15, [rip + .Lhopper]
    mov r12d, .Lhopper_end - .Lhopper
    jmp .Lallocate
.Lafter_hopper:
#endif
#if DEALER_DUMP
    cmp byte ptr [rbp + 0x7c0], 2
    jne .Lallocate
    cmp byte ptr [rbp + 0x798], 0x81
    jne .Lallocate
    lea r15, [rip + .Ldump]
    mov r12d, .Ldump_end - .Ldump
#endif
.Lallocate:
    mov r8, r12
    jmp dealer_title_allocate

.section .rodata,"a",@progbits
#if DEALER_COUPE
.Lcoupe:
    .ascii "Orange Lambo"
.Lcoupe_end:
#endif
#if DEALER_SLOTS
.Lslots:
    .ascii "Paydirt Slot Machine"
.Lslots_end:
#endif
#if DEALER_TANKER
.Ltanker:
    .ascii "Ready-Set-Gas Semi"
.Ltanker_end:
#endif
#if DEALER_DUMP
.Ldump:
    .ascii "Quarry Side Dump"
.Ldump_end:
#endif
#if DEALER_HOPPER
.Lhopper:
    .ascii "Quarry Hopper"
.Lhopper_end:
#endif
.section .note.GNU-stack,"",@progbits
