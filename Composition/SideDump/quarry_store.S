.intel_syntax noprefix
.section .train_code,"ax",@progbits

.equ QUARRY_SECONDARY, 0x81
.hidden quarry_store_row, quarry_store_title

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
    cmp dl, QUARRY_SECONDARY
    je quarry_store_descriptor
    lea rax, [rip + quarry_stock_platform_row]
    ret

.global quarry_store_debug_name
quarry_store_debug_name:
    pushfq
    cmp bl, QUARRY_SECONDARY
    je .Lquarry_debug_name
    mov edx, 8
    lea rax, [rip + quarry_stock_platform_title]
    jmp .Lfinish_debug_name
.Lquarry_debug_name:
    mov edx, quarry_store_title_end - quarry_store_title
    lea rax, [rip + quarry_store_title]
.Lfinish_debug_name:
    popfq
    jmp quarry_store_debug_resume

.global quarry_store_card_name
quarry_store_card_name:
    pushfq
    cmp cl, QUARRY_SECONDARY
    je .Lquarry_card_name
    mov esi, 8
    lea rdi, [rip + quarry_stock_platform_title]
    jmp .Lfinish_card_name
.Lquarry_card_name:
    mov esi, quarry_store_title_end - quarry_store_title
    lea rdi, [rip + quarry_store_title]
.Lfinish_card_name:
    popfq
    jmp quarry_store_card_resume

.macro DETAIL_NAME name, resume
.global \name
\name:
    pushfq
    cmp al, QUARRY_SECONDARY
    je .Lquarry_detail_name_\@
    mov r9d, 8
    lea r8, [rip + quarry_stock_platform_title]
    jmp .Lfinish_detail_name_\@
.Lquarry_detail_name_\@:
    mov r9d, quarry_store_title_end - quarry_store_title
    lea r8, [rip + quarry_store_title]
.Lfinish_detail_name_\@:
    popfq
    lea rcx, [rbp + 0x340]
    jmp \resume
.endm

DETAIL_NAME quarry_store_detail_name, quarry_store_detail_resume
DETAIL_NAME quarry_store_detail_label, quarry_store_detail_label_resume

.global quarry_store_hire_policy
quarry_store_hire_policy:
    pushfq
    lea rdx, [rip + quarry_store_row]
    cmp [rbp + 0x7a8], rdx
    jne .Lfinish_hire
    mov byte ptr [rbp + 0x7b8], 0
.Lfinish_hire:
    popfq
    mov rdx, [rbp + 0x960]
    jmp quarry_store_hire_resume

.global quarry_compare_store_actions
quarry_compare_store_actions:
    movzx r8d, byte ptr [rcx + 1]
    cmp r8b, 2
    jne .Lstock_action_compare
    cmp byte ptr [rdx + 1], 2
    jne .Lstock_action_compare
    mov al, [rcx + 2]
    cmp al, QUARRY_SECONDARY
    je .Lcompare_quarry_action
    cmp byte ptr [rdx + 2], QUARRY_SECONDARY
    jne .Lstock_action_compare
.Lcompare_quarry_action:
    cmp al, [rdx + 2]
    sete al
    pop rbx
    pop rsi
    ret
.Lstock_action_compare:
    mov al, 1
    cmp r8b, [rdx + 1]
    jmp quarry_compare_store_resume

.global quarry_preload_card_hook
quarry_preload_card_hook:
    pushfq
    cmp byte ptr [rbp + 0xa4], 0
    je .Lresume_preload
    SAVE_VOLATILE
    mov rcx, [rbp + 0xa8]
    call quarry_preload_card
    RESTORE_VOLATILE
.Lresume_preload:
    popfq
    cmp rax, 0x28
    mov edi, 0x28
    jmp quarry_preload_card_resume

.global quarry_store_card_image
quarry_store_card_image:
    pushfq
    cmp bl, QUARRY_SECONDARY
    jne .Lstock_card_image
    SAVE_VOLATILE
    lea rcx, [rbp + 0x6a0]
    call quarry_clone_card
    mov [rsp + 0xb0], rax
    RESTORE_VOLATILE
    test eax, eax
    jz .Lstock_card_image
    popfq
    movzx ecx, byte ptr [rbp + 0x6a0]
    mov rax, [rbp + 0x6a8]
    mov rdx, [rbp + 0x6b0]
    jmp quarry_store_card_image_apply
.Lstock_card_image:
    popfq
    mov eax, 0x16
    jmp quarry_store_card_image_resume

.section .rodata,"a",@progbits
.global quarry_store_title
quarry_store_title:
    .ascii "Quarry Side Dump"
quarry_store_title_end:
.section .note.GNU-stack,"",@progbits
