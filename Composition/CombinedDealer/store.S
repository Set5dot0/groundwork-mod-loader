.intel_syntax noprefix
.section .train_code,"ax",@progbits



.macro SAVE_VOLATILE
    push rax
    push rcx
    push rdx
    push r8
    push r9
    push r10
    push r11
    sub rsp, 0x80
    movdqu [rsp + 0x20], xmm0
    movdqu [rsp + 0x30], xmm1
    movdqu [rsp + 0x40], xmm2
    movdqu [rsp + 0x50], xmm3
    movdqu [rsp + 0x60], xmm4
    movdqu [rsp + 0x70], xmm5
.endm

.macro RESTORE_VOLATILE
    movdqu xmm0, [rsp + 0x20]
    movdqu xmm1, [rsp + 0x30]
    movdqu xmm2, [rsp + 0x40]
    movdqu xmm3, [rsp + 0x50]
    movdqu xmm4, [rsp + 0x60]
    movdqu xmm5, [rsp + 0x70]
    add rsp, 0x80
    pop r11
    pop r10
    pop r9
    pop r8
    pop rdx
    pop rcx
    pop rax
.endm

.global quarry_store_append_hook
quarry_store_append_hook:
    pushfq
    test dil, dil
    jne .Lappend_stock
    SAVE_VOLATILE
    lea rcx, [rbp + 0x6a0]
    call quarry_store_append
    mov rsi, rax
    RESTORE_VOLATILE
    mov rax, [rbp + 0x6a0]
.Lappend_stock:
    popfq
    mov [rbp + 0x3c0], rax
    jmp quarry_store_append_resume

.global quarry_lookup_platform_descriptor
quarry_lookup_platform_descriptor:
    movzx ecx,dl
    jmp quarry_store_descriptor

/* The UI uses different register pairs for its list, accessibility name, and
 * details panel. Each receives the name and byte length for the selected row. */
.macro product_name subtype,length,pointer
#if HAS_HOPPER
    cmp \subtype,0x83
    jne .Lname_dump\@
    mov \length,quarry_hopper_title_end-quarry_hopper_title
    lea \pointer,[rip+quarry_hopper_title]
    jmp .Lname_done\@
.Lname_dump\@:
#endif
#if HAS_DUMP
    cmp \subtype,0x81
    jne .Lname_stock\@
    mov \length,quarry_dump_title_end-quarry_dump_title
    lea \pointer,[rip+quarry_dump_title]
    jmp .Lname_done\@
#endif
.Lname_stock\@:
    mov \length,8
    lea \pointer,[rip+quarry_stock_platform_title]
.Lname_done\@:
.endm
.global quarry_store_debug_name
quarry_store_debug_name:
    pushfq
    product_name bl,edx,rax
    popfq
    jmp quarry_store_debug_resume
.global quarry_store_card_name
quarry_store_card_name:
    pushfq
    product_name cl,esi,rdi
    popfq
    jmp quarry_store_card_resume
.macro detail_name name,continuation
.global \name
\name:
    pushfq
    product_name al,r9d,r8
    popfq
    lea rcx,[rbp+0x340]
    jmp \continuation
.endm
detail_name quarry_store_detail_name,quarry_store_detail_resume
detail_name quarry_store_detail_label,quarry_store_detail_label_resume

.global quarry_store_hire_policy
quarry_store_hire_policy:
    pushfq
#if HAS_HOPPER
    lea rdx,[rip+quarry_hopper_row]
    cmp [rbp+0x7a8],rdx
    je .Lno_hire
#endif
#if HAS_DUMP
    lea rdx,[rip+quarry_dump_row]
    cmp [rbp+0x7a8],rdx
    je .Lno_hire
#endif
    jmp .Lhire_done
.Lno_hire:
    mov byte ptr [rbp+0x7b8],0
.Lhire_done:
    popfq
    mov rdx,[rbp+0x960]
    jmp quarry_store_hire_resume

.global quarry_compare_store_actions
quarry_compare_store_actions:
    movzx r8d,byte ptr [rcx+1]
    cmp r8b,2
    jne .Lstock_action
    cmp byte ptr [rdx+1],2
    jne .Lstock_action
    mov al,[rcx+2]
#if HAS_HOPPER
    cmp al,0x83
    je .Lcompare
    cmp byte ptr [rdx+2],0x83
    je .Lcompare
#endif
#if HAS_DUMP
    cmp al,0x81
    je .Lcompare
    cmp byte ptr [rdx+2],0x81
    je .Lcompare
#endif
.Lstock_action:
    mov al,1
    cmp r8b,[rdx+1]
    jmp quarry_compare_store_resume
.Lcompare:
    cmp al,[rdx+2]
    sete al
    pop rbx
    pop rsi
    ret
.section .rodata,"a",@progbits
.global quarry_hopper_title, quarry_dump_title
quarry_hopper_title:
    .ascii "Quarry Hopper"
quarry_hopper_title_end:
quarry_dump_title:
    .ascii "Quarry Side Dump"
quarry_dump_title_end:
.section .note.GNU-stack,"",@progbits
