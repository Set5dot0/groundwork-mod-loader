.intel_syntax noprefix
.section .text,"ax",@progbits
.global quarry_purchase_preview, quarry_purchase_write_request, quarry_purchase_read_request
.global quarry_purchase_assign_id, quarry_purchase_label

/* Keep the native platform subtype while the request travels between UI and
 * simulation. Native terrain placement ignores the incoming Y coordinate. */
quarry_purchase_preview:
    cmp r8b,2
    jne .Lpreview_stock
#if HAS_HOPPER
    cmp r9b,0x83
    je .Lpreview_custom
#endif
#if HAS_DUMP
    cmp r9b,0x81
    je .Lpreview_custom
#endif
.Lpreview_stock:
    sub rsp,0x58
    cmp r8b,4
    jmp quarry_purchase_preview_resume
.Lpreview_custom:
    lea r8,[rdx+0x2878]
    add rdx,0x29e8
    jmp quarry_purchase_generate_id

quarry_purchase_write_request:
    cmp cl,1
    jne .Lwrite
#if HAS_HOPPER
    cmp byte ptr [rbp+0x19d7],0x83
    jne .Lwrite_dump
    mov dword ptr [rdi+0x11e4],0xceb3ed96
    jmp .Lwrite
.Lwrite_dump:
#endif
#if HAS_DUMP
    cmp byte ptr [rbp+0x19d7],0x81
    jne .Lwrite
    mov dword ptr [rdi+0x11e4],0xceb3ed95
#endif
.Lwrite:
    mov [rdi+0x11f0],cl
    jmp quarry_purchase_write_resume

quarry_purchase_read_request:
    movzx ebx,byte ptr [rax+0x11f0]
    cmp bl,1
    jne .Lread
#if HAS_HOPPER
    cmp dword ptr [rax+0x11e4],0xceb3ed96
    jne .Lread_dump
    mov ebx,0x83
    jmp .Lread
.Lread_dump:
#endif
#if HAS_DUMP
    cmp dword ptr [rax+0x11e4],0xceb3ed95
    jne .Lread
    mov ebx,0x81
#endif
.Lread:
    jmp quarry_purchase_read_resume

quarry_purchase_assign_id:
#if HAS_HOPPER
    cmp bl,0x83
    je .Lassign_custom
#endif
#if HAS_DUMP
    cmp bl,0x81
    je .Lassign_custom
#endif
    mov dword ptr [rbp+0x2684],0
    mov r8d,ebx
    call quarry_purchase_native_generate_id
    jmp quarry_purchase_assign_resume
.Lassign_custom:
    mov r8,r9
    mov r9d,ebx
    mov ebx,1
    mov dword ptr [rbp+0x2684],0x3f800000
    call quarry_purchase_generate_id
    jmp quarry_purchase_assign_resume

quarry_purchase_label:
    /* The 0x238-byte record built on this frame has just been copied into the
     * owned fleet. Read the stable ID to distinguish both platform products. */
    lea rcx,[rbp+0x24a0]
    sub rsp,0x20
    call quarry_trailer_kind
    add rsp,0x20
#if HAS_HOPPER
    cmp eax,1
    jne .Llabel_dump
    lea rdx,[rip+quarry_hopper_title]
    mov r8d,13
    jmp quarry_purchase_label_resume
.Llabel_dump:
#endif
#if HAS_DUMP
    cmp eax,2
    jne .Llabel_native
    lea rdx,[rip+quarry_dump_title]
    mov r8d,16
    jmp quarry_purchase_label_resume
#endif
.Llabel_native:
#if DEALER_TANKER
    lea rcx,[rbp+0x24a0]
    sub rsp,0x20
    call transport_fuel_product
    add rsp,0x20
    test rax,rax
    jz .Lstock_label
    mov r8d,[rax+4]
    lea rdx,[rax+12]
    jmp quarry_purchase_label_resume
.Lstock_label:
#endif
    lea rax,[rip+quarry_purchase_native_name_lengths]
    mov r8,[rax+rbx*8]
    lea rax,[rip+quarry_purchase_native_names]
    mov rdx,[rax+rbx*8]
    jmp quarry_purchase_label_resume
.section .note.GNU-stack,"",@progbits
