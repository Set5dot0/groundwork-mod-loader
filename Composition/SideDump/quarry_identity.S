.intel_syntax noprefix

.section .text,"ax",@progbits
.global quarry_side_dump_instance
.hidden quarry_side_dump_instance
.type quarry_side_dump_instance,@function

# Win64 RCX points to a native trailer record. Preserve all other registers
# apart from RAX so the same predicate can be used at native inline sites.
quarry_side_dump_instance:
    test rcx, rcx
    jz .Lnot_quarry
    cmp byte ptr [rcx + 0x230], 1
    jne .Lnot_quarry

    push r10
    push r11
    mov r10, qword ptr [rcx + 0x50]
    cmp r10, .Lprefix_end - .Lprefix + 1
    jb .Lreject
    cmp r10, .Lprefix_end - .Lprefix + 20
    ja .Lreject
    cmp r10, qword ptr [rcx + 0x40]
    ja .Lreject
    cmp qword ptr [rcx + 0x40], 0
    jle .Lreject
    mov r11, qword ptr [rcx + 0x48]
    test r11, r11
    jz .Lreject

    mov rax, qword ptr [r11]
    cmp rax, qword ptr [rip + .Lprefix]
    jne .Lreject
    mov rax, qword ptr [r11 + 8]
    cmp rax, qword ptr [rip + .Lprefix + 8]
    jne .Lreject
    mov rax, qword ptr [r11 + 16]
    cmp rax, qword ptr [rip + .Lprefix + 16]
    jne .Lreject
    cmp byte ptr [r11 + 24], '-'
    jne .Lreject

    add r11, .Lprefix_end - .Lprefix
    sub r10, .Lprefix_end - .Lprefix
.Ldigits:
    movzx eax, byte ptr [r11]
    sub eax, '0'
    cmp eax, 9
    ja .Lreject
    inc r11
    dec r10
    jnz .Ldigits

    mov eax, 1
    jmp .Lrestore
.Lreject:
    xor eax, eax
.Lrestore:
    pop r11
    pop r10
    ret
.Lnot_quarry:
    xor eax, eax
    ret
.size quarry_side_dump_instance, .-quarry_side_dump_instance

.section .rodata,"a",@progbits
.Lprefix:
    .ascii "runtime-quarry-side-dump-"
.Lprefix_end:

.section .note.GNU-stack,"",@progbits
