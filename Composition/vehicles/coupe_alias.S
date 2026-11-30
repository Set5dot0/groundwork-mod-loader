.intel_syntax noprefix
.section .train_code,"ax",@progbits
.global coupe_alias

# Native machine parser accepts an output pointer, text pointer, and length.
# Forward one exact authored alias through the original PU-44 parser.
coupe_alias:
    cmp r8, .Lcoupe_end - .Lcoupe_name
    jne .Lnative
    mov rax, qword ptr [rip + .Lcoupe_name]
    cmp qword ptr [rdx], rax
    jne .Lnative
    mov rax, qword ptr [rip + .Lcoupe_name + 8]
    cmp qword ptr [rdx + 8], rax
    jne .Lnative
    cmp byte ptr [rdx + 16], 'e'
    jne .Lnative
    lea rdx, [rip + .Ldonor_name]
    mov r8d, .Ldonor_end - .Ldonor_name
.Lnative:
    push rbp
    push r15
    push r14
    jmp coupe_alias_continue

.Lcoupe_name:
    .ascii "orange-road-coupe"
.Lcoupe_end:
.Ldonor_name:
    .ascii "pu-44"
.Ldonor_end:

.section .note.GNU-stack,"",@progbits
