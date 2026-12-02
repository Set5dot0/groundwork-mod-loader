.intel_syntax noprefix
.section .train_code,"ax",@progbits

# Only the ghost copy carries an extra key. MachineTransport subjects still
# enter the game's command handler with their original type and index.
.global transport_active_ghost
transport_active_ghost:
    movzx edx, word ptr [rsi + 0x10b8]
    cmp cl, 2
    je .Lactive_vehicle
    cmp cl, 3
    jne .Lactive_done
.Lactive_vehicle:
    push rax
    push rcx
    push r8
    push r9
    push r10
    push r11
    sub rsp, 0x80
    movaps [rsp + 0x20], xmm0
    movaps [rsp + 0x30], xmm1
    movaps [rsp + 0x40], xmm2
    movaps [rsp + 0x50], xmm3
    movaps [rsp + 0x60], xmm4
    movaps [rsp + 0x70], xmm5
    mov rcx, rsi
    call transport_active_key
    mov edx, eax
    shl edx, 8
    mov dl, byte ptr [rsi + 0x10b8]
    movaps xmm0, [rsp + 0x20]
    movaps xmm1, [rsp + 0x30]
    movaps xmm2, [rsp + 0x40]
    movaps xmm3, [rsp + 0x50]
    movaps xmm4, [rsp + 0x60]
    movaps xmm5, [rsp + 0x70]
    lea rsp, [rsp + 0x80]
    pop r11
    pop r10
    pop r9
    pop r8
    pop rcx
    pop rax
.Lactive_done:
    jmp transport_active_continue

.global transport_compare_ghost
transport_compare_ghost:
    cmp byte ptr [rbp + 0xf00], 1
    ja .Lcompare_native
    cmp byte ptr [rbp + 0xf1c], ch
    jne transport_reject_ghost
.Lcompare_native:
    cmp byte ptr [rbp + 0xf64], cl
    jmp transport_compare_continue

# R12B is the normalized kind (0 machine, 1 trailer), with the private model
# key in the high byte of the ghost's two-byte payload.
.global transport_ghost_model
transport_ghost_model:
    cmp r12b, 1
    ja .Lnative_model
    movzx r9d, byte ptr [rbp + 0xf69]
    cmp r9d, 1
    jb .Lnative_model
#if TRANSPORT_HOPPER
    cmp r9d, 5
#else
    cmp r9d, 4
#endif
    ja .Lnative_model
    # The mod model files already specify their in-world dimensions.
    movss xmm12, dword ptr [rip + .Lfull_size]
    jmp transport_model_path
.Lnative_model:
    jmp transport_native_path

.macro return_product_name
    mov edx, dword ptr [rax + 4]
    lea rax, [rax + 12]
.endm

# The native name helper returns the Rust string slice in RAX/RDX.
.global transport_ghost_name
transport_ghost_name:
    push rcx
    sub rsp, 0x20
    call transport_label_for_key
    add rsp, 0x20
    pop rcx
    test rax, rax
    je transport_native_name
    return_product_name
    ret

# Both HUD branches still use the native string formatting and placement cost.
.global transport_overlay_name
transport_overlay_name:
    push rcx
    sub rsp, 0x20
    mov rcx, r13
    call transport_active_product
    add rsp, 0x20
    pop rcx
    test rax, rax
    je transport_native_name
    return_product_name
    ret

.global transport_subject_name
transport_subject_name:
    push rcx
    push rdx
    push r8
    sub rsp, 0x20
    call transport_product
    add rsp, 0x20
    pop r8
    pop rdx
    pop rcx
    test rax, rax
    jz .Lnative_subject
    return_product_name
    ret
.Lnative_subject:
    sub rsp, 0x38
    mov r9, r8
    jmp transport_subject_continue

# When cycling the selected load, the stock notification gets the kind label
# directly. Read the same subject already saved in the tool state.
.global transport_selection_name
transport_selection_name:
    mov rcx, rdi
    mov rdx, qword ptr [rdi + 0x1078]
    mov r8, qword ptr [rdi + 0x1080]
    call transport_product
    mov r10, rax
    movzx eax, byte ptr [rbp - 0x1a]
    shl eax, 16
    movzx edi, word ptr [rbp - 0x1c]
    or edi, eax
    test r10, r10
    jz .Lnative_selection
    mov rax, r10
    return_product_name
    jmp transport_selection_continue
.Lnative_selection:
    mov ecx, edi
    call transport_native_name
    jmp transport_selection_continue

.section .rodata,"a",@progbits
.Lfull_size: .float 1.0
.section .note.GNU-stack,"",@progbits
