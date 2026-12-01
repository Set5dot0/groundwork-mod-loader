.intel_syntax noprefix
.text

.global check_shared_deliver
check_shared_deliver:
    mov eax, dword ptr [rsp + 8]
    push rbp
    push rbx
    sub rsp, 0x3300
    lea rbp, [rsp + 0x60]
    mov dword ptr [rbp + 0x3270], eax
    mov qword ptr [rbp + 0x3278], r9
    mov al, byte ptr [r9 + 0x11f0]
    mov byte ptr [rbp + 0x11b0], al
    mov eax, dword ptr [r9 + 0x11e4]
    mov dword ptr [rbp + 0x11a4], eax
    mov dword ptr [rbp + 0x2684], 0xdeadbeef
    mov ebx, ecx
    mov r11, rdi
    mov r9, r8
    mov rcx, rsi
    lea rax, [rip + .Ldone]
    push rax
    # Keep the synthetic return out of the native call site's Win64 home area.
    sub rsp, 0x30
    jmp r11
.Ldone:
    mov eax, dword ptr [rbp + 0x2684]
    mov edx, ebx
    shl rdx, 32
    or rax, rdx
    add rsp, 0x3300
    pop rbx
    pop rbp
    ret

.section .note.GNU-stack,"",@progbits
