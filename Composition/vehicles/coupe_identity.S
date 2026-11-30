.intel_syntax noprefix

.section .train_code,"ax",@progbits
.global coupe_identity_matches
.hidden coupe_identity_matches
.type coupe_identity_matches, @function

# Win64: RCX is the native owned String header of a known PU-44. EAX is
# boolean. All other general registers and all SIMD registers are preserved.
coupe_identity_matches:
    push rdx
    push r10
    push r11
    test rcx, rcx
    je .Lno
    mov r11, qword ptr [rcx]
    test r11, r11
    jle .Lno
    mov rdx, qword ptr [rcx + 0x10]
    cmp rdx, r11
    ja .Lno
    mov r10, qword ptr [rcx + 0x08]
    test r10, r10
    je .Lno

    cmp rdx, .Lauthored_end - .Lauthored
    je .Lcheck_authored
    cmp rdx, (.Lprefix_end - .Lprefix) + (.Lsuffix_end - .Lsuffix) + 1
    jb .Lno
    cmp rdx, (.Lprefix_end - .Lprefix) + (.Lsuffix_end - .Lsuffix) + 20
    ja .Lno

    mov rax, qword ptr [r10]
    cmp rax, qword ptr [rip + .Lprefix]
    jne .Lno
    mov eax, dword ptr [r10 + 8]
    cmp eax, dword ptr [rip + .Lprefix + 8]
    jne .Lno
    mov ax, word ptr [r10 + 12]
    cmp ax, word ptr [rip + .Lprefix + 12]
    jne .Lno

    lea r11, [r10 + rdx - (.Lsuffix_end - .Lsuffix)]
    mov rax, qword ptr [r11]
    cmp rax, qword ptr [rip + .Lsuffix]
    jne .Lno
    mov rax, qword ptr [r11 + 8]
    cmp rax, qword ptr [rip + .Lsuffix + 8]
    jne .Lno
    mov ax, word ptr [r11 + 16]
    cmp ax, word ptr [rip + .Lsuffix + 16]
    jne .Lno

    sub rdx, (.Lprefix_end - .Lprefix) + (.Lsuffix_end - .Lsuffix)
    add r10, .Lprefix_end - .Lprefix
    cmp byte ptr [r10], '0'
    jne .Lcheck_length
    cmp rdx, 1
    jne .Lno
.Lcheck_length:
    cmp rdx, 20
    jne .Ldigits

    # Validate canonical 20-digit strings against the largest native index.
    lea r11, [rip + .Luint64_max]
.Lmaximum:
    movzx eax, byte ptr [r10]
    sub eax, '0'
    cmp eax, 9
    ja .Lno
    add al, '0'
    cmp al, byte ptr [r11]
    ja .Lno
    jb .Ldigits
    inc r10
    inc r11
    dec rdx
    jne .Lmaximum
    jmp .Lyes
.Ldigits:
    movzx eax, byte ptr [r10]
    sub eax, '0'
    cmp eax, 9
    ja .Lno
    inc r10
    dec rdx
    jne .Ldigits
    jmp .Lyes

.Lcheck_authored:
    mov rax, qword ptr [r10]
    cmp rax, qword ptr [rip + .Lauthored]
    jne .Lno
    mov rax, qword ptr [r10 + 8]
    cmp rax, qword ptr [rip + .Lauthored + 8]
    jne .Lno
    mov rax, qword ptr [r10 + 16]
    cmp rax, qword ptr [rip + .Lauthored + 16]
    jne .Lno
    mov eax, dword ptr [r10 + 24]
    cmp eax, dword ptr [rip + .Lauthored + 24]
    jne .Lno
.Lyes:
    mov eax, 1
    jmp .Ldone
.Lno:
    xor eax, eax
.Ldone:
    pop r11
    pop r10
    pop rdx
    ret
.size coupe_identity_matches, . - coupe_identity_matches

.section .rodata.coupe_identity,"a",@progbits
.Lauthored:
    .ascii "orange-road-coupe-pu44-donor"
.Lauthored_end:
.Lprefix:
    .ascii "runtime-spawn-"
.Lprefix_end:
.Lsuffix:
    .ascii "-orange-road-coupe"
.Lsuffix_end:
.Luint64_max:
    .ascii "18446744073709551615"

.section .note.GNU-stack,"",@progbits
