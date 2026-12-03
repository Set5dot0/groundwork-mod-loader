.intel_syntax noprefix
.section .train_code,"ax",@progbits
.global coupe_driver_visibility
.type coupe_driver_visibility, @function

# The local worker renderer is about to choose the avatar's visibility.
# Follow its existing Hidden branch while the player drives the coupe.
coupe_driver_visibility:
    push rax
    push rcx
    mov rax, qword ptr [rbp + 0x960]
    cmp byte ptr [rax + 0x100c], 0
    jne .Lstock
    mov rcx, qword ptr [rax + 0x3178]
    cmp rcx, qword ptr [rax + 0x2e58]
    jae .Lstock
    imul rcx, rcx, 0x620
    add rcx, qword ptr [rax + 0x2e50]
    cmp byte ptr [rcx + 0x616], 0x0b
    jne .Lstock
    sub rsp, 0x20
    call coupe_identity_matches
    add rsp, 0x20
    test eax, eax
    jz .Lstock

    pop rcx
    pop rax
    jmp coupe_driver_visibility_hide

.Lstock:
    pop rcx
    pop rax
    cmp qword ptr [rbp + 0xad0], 0
    jmp coupe_driver_visibility_resume

.size coupe_driver_visibility, . - coupe_driver_visibility

.section .note.GNU-stack,"",@progbits
