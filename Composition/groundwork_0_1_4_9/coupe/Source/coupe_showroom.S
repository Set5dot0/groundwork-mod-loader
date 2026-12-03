.intel_syntax noprefix
.section .train_code,"ax",@progbits

.global coupe_showroom_append_hook
.global coupe_showroom_name_debug
.global coupe_showroom_name_card
.global coupe_showroom_select
.hidden coupe_showroom_paid
.hidden coupe_showroom_append

# Builder has completed its stock selection. Tab 0 is Machines & Equipment.
coupe_showroom_append_hook:
    pushfq
    test dil, dil
    jne .Lrestore_append_flags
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
    lea rcx, [rbp + 0x690]
    call coupe_showroom_append
    mov rsi, rax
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
.Lrestore_append_flags:
    popfq
    mov rax, qword ptr [rbp + 0x690]
    jmp coupe_showroom_append_continue

# Both sites already dispatch only the machine group.
coupe_showroom_name_debug:
    cmp cl, 2
    jne .Lstock_debug
    lea rax, [rip + .Lname]
    mov edx, .Lname_end - .Lname
    jmp coupe_showroom_debug_continue
.Lstock_debug:
    call coupe_machine_display_name
    jmp coupe_showroom_debug_continue

coupe_showroom_name_card:
    cmp cl, 2
    jne .Lstock_card
    cmp dword ptr [rip + coupe_showroom_paid], 0
    je .Lpreview_card
    lea rax, [rip + .Lname]
    mov edx, .Lname_end - .Lname
    jmp coupe_showroom_card_continue
.Lpreview_card:
    lea rax, [rip + .Lpreview]
    mov edx, .Lpreview_end - .Lpreview
    jmp coupe_showroom_card_continue
.Lstock_card:
    call coupe_machine_display_name
    jmp coupe_showroom_card_continue

# StoreSelect opens details; in preview the scoped pair must never set selected product.
coupe_showroom_select:
    cmp word ptr [rax + 1], 0x0200
    jne .Lselect_native
    cmp dword ptr [rip + coupe_showroom_paid], 0
    je coupe_showroom_select_noop
.Lselect_native:
    movzx ecx, byte ptr [rax + 1]
    movzx eax, byte ptr [rax + 2]
    jmp coupe_showroom_select_continue

.Lname:
    .ascii "Orange Lambo"
.Lname_end:
.Lpreview:
    .ascii "Orange Lambo - Preview Only"
.Lpreview_end:

.section .note.GNU-stack,"",@progbits
