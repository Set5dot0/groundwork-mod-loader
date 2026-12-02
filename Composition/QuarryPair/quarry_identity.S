.intel_syntax noprefix
#include "quarry_enabled.h"
.section .text
.global quarry_trailer_kind, quarry_side_dump_instance
.hidden quarry_trailer_kind, quarry_side_dump_instance
# The original inline sites may only clobber RAX. Both IDs have exactly
# 25 prefix bytes followed by a 1..20 digit purchase counter.
quarry_side_dump_instance:
quarry_trailer_kind:
    test rcx,rcx
    jz .Lnone
    cmp byte ptr [rcx+0x230],1
    jne .Lnone
    push r10
    push r11
    mov r10,[rcx+0x50]
    cmp r10,26
    jb .Lreject
    cmp r10,45
    ja .Lreject
    cmp r10,[rcx+0x40]
    ja .Lreject
    cmp qword ptr [rcx+0x40],0
    jle .Lreject
    mov r11,[rcx+0x48]
    test r11,r11
    jz .Lreject
    mov rax,[r11]
    cmp rax,qword ptr [rip+.Lhopper]
    jne .Lreject
    cmp byte ptr [r11+24],'-'
    jne .Lreject
    # Verify the suffix first, leaving EAX free for the final class.
.Ldigit:
    movzx eax,byte ptr [r11+r10-1]
    sub eax,'0'
    cmp eax,9
    ja .Lreject
    dec r10
    cmp r10,25
    ja .Ldigit
#if QUARRY_ENABLE_HOPPER
    mov rax,[r11+8]
    cmp rax,qword ptr [rip+.Lhopper+8]
    jne .Ldump
    mov rax,[r11+16]
    cmp rax,qword ptr [rip+.Lhopper+16]
    jne .Ldump
    mov eax,1
    jmp .Ldone
#endif
.Ldump:
#if QUARRY_ENABLE_DUMP
    mov rax,[r11+8]
    cmp rax,qword ptr [rip+.Lside+8]
    jne .Lreject
    mov rax,[r11+16]
    cmp rax,qword ptr [rip+.Lside+16]
    jne .Lreject
    mov eax,2
    jmp .Ldone
#endif
.Lreject:
    xor eax,eax
.Ldone:
    pop r11
    pop r10
    ret
.Lnone:
    xor eax,eax
    ret
.section .rodata
.Lhopper: .ascii "runtime-quarry-hopper-v1-"
.Lside:   .ascii "runtime-quarry-side-dump-"
.section .note.GNU-stack,"",@progbits
