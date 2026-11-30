.intel_syntax noprefix
.section .train_code,"ax",@progbits

.equ COUPE_SUBTYPE, 2
.equ PAYDIRT_SUBTYPE, 3
.equ COUPE_CODE, 0x0200
.equ PAYDIRT_CODE, 0x0300
.equ COUPE_MARKER, 0xc7
.equ PAYDIRT_MARKER, 0xc8
.equ PICKUP_SUBTYPE, 11
.equ COUPE_COOKIE, 0x7b512781d234b000
.equ PAYDIRT_COOKIE, 0x7b512781d234c000

.hidden coupe_showroom_row, paydirt_showroom_row
.hidden shared_showroom_descriptor, shared_showroom_append
.hidden shared_preload_cards, shared_clone_card
.hidden coupe_delivery_format, paydirt_delivery_format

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

.global coupe_showroom_append_hook
coupe_showroom_append_hook:
    pushfq
    test dil, dil
    jne .Lappend_done
    SAVE_VOLATILE
    lea rcx, [rbp + 0x6a0]
    call shared_showroom_append
    mov rsi, rax
    RESTORE_VOLATILE
.Lappend_done:
    popfq
    mov rax, qword ptr [rbp + 0x6a0]
    jmp coupe_showroom_append_continue

.macro DEALER_NAME entry, resume
.global \entry
\entry:
    cmp cl, COUPE_SUBTYPE
    je .Lcoupe_name_\@
    cmp cl, PAYDIRT_SUBTYPE
    je .Lpaydirt_name_\@
    call coupe_machine_display_name
    jmp \resume
.Lcoupe_name_\@:
    lea rax, [rip + .Lcoupe_title]
    mov edx, .Lcoupe_title_end - .Lcoupe_title
    jmp \resume
.Lpaydirt_name_\@:
    lea rax, [rip + .Lpaydirt_title]
    mov edx, .Lpaydirt_title_end - .Lpaydirt_title
    jmp \resume
.endm

DEALER_NAME coupe_showroom_name_debug, coupe_showroom_debug_continue
DEALER_NAME coupe_showroom_name_card, coupe_showroom_card_continue

.global coupe_showroom_image_load
coupe_showroom_image_load:
    pushfq
    cmp byte ptr [rbp + 0xa4], 0
    je .Lnative_loader
    SAVE_VOLATILE
    mov rcx, qword ptr [rbp + 0xa8]
    call shared_preload_cards
    RESTORE_VOLATILE
.Lnative_loader:
    popfq
    mov dword ptr [r12], r15d
    mov rax, qword ptr [rsi + 0x10]
    jmp coupe_showroom_image_load_continue

.global coupe_showroom_image_card
coupe_showroom_image_card:
    pushfq
    cmp word ptr [r12 + 0x34], COUPE_CODE
    je .Lcustom_image
    cmp word ptr [r12 + 0x34], PAYDIRT_CODE
    jne .Lstock_image
.Lcustom_image:
    SAVE_VOLATILE
    lea rcx, [rbp + 0x6a0]
    movzx edx, byte ptr [r12 + 0x35]
    call shared_clone_card
    mov edi, eax
    RESTORE_VOLATILE
    popfq
    test edi, edi
    mov edi, 0
    movzx ebx, byte ptr [r12 + 0x35]
    jz coupe_showroom_image_fallback
    movzx ecx, byte ptr [rbp + 0x6a0]
    mov rax, qword ptr [rbp + 0x6a8]
    mov rdx, qword ptr [rbp + 0x6b0]
    jmp coupe_showroom_image_apply
.Lstock_image:
    popfq
    movzx edi, byte ptr [r12 + 0x34]
    movzx ebx, byte ptr [r12 + 0x35]
    jmp coupe_showroom_image_card_continue

.macro DEALER_LABEL entry, stock_continuation, custom_continuation
.global \entry
\entry:
    pushfq
    lea rcx, [rip + coupe_showroom_row]
    cmp qword ptr [rbp + 0x7a8], rcx
    je .Lcoupe_label_\@
    lea rcx, [rip + paydirt_showroom_row]
    cmp qword ptr [rbp + 0x7a8], rcx
    je .Lpaydirt_label_\@
    popfq
    lea rcx, [rip + coupe_stock_dealer_names]
    jmp \stock_continuation
.Lcoupe_label_\@:
    popfq
    lea r8, [rip + .Lcoupe_title]
    mov r9d, .Lcoupe_title_end - .Lcoupe_title
    lea rcx, [rbp + 0x340]
    jmp \custom_continuation
.Lpaydirt_label_\@:
    popfq
    lea r8, [rip + .Lpaydirt_title]
    mov r9d, .Lpaydirt_title_end - .Lpaydirt_title
    lea rcx, [rbp + 0x340]
    jmp \custom_continuation
.endm

DEALER_LABEL coupe_detail_header, coupe_detail_header_stock, coupe_detail_header_custom
DEALER_LABEL coupe_detail_label, coupe_detail_label_stock, coupe_detail_label_custom

.global coupe_showroom_hire_eligibility
coupe_showroom_hire_eligibility:
    /* This store feeds the native Hire label, appearance and action. */
    mov byte ptr [rbp + 0x7b8], al
    lea rax, [rip + coupe_showroom_row]
    cmp qword ptr [rbp + 0x7a8], rax
    je .Ldisable_hire
    lea rax, [rip + paydirt_showroom_row]
    cmp qword ptr [rbp + 0x7a8], rax
    jne .Lhire_continue
.Ldisable_hire:
    mov byte ptr [rbp + 0x7b8], 0
.Lhire_continue:
    jmp coupe_showroom_hire_continue

.global coupe_write_buy_button
coupe_write_buy_button:
    mov byte ptr [rbp + 0xf0], al
    pushfq
    cmp al, 0x26
    jne .Lfinish_write
    # BuyStoreMachine stores the product at bytes 1 and 2. The appended
    # rows use byte 3 to distinguish their real actions from stock tokens.
    mov byte ptr [rbp + 0xf3], 0
    cmp word ptr [rbp + 0xf1], COUPE_CODE
    je .Lverify_coupe_row
    cmp word ptr [rbp + 0xf1], PAYDIRT_CODE
    jne .Lfinish_write
    push r10
    lea r10, [rip + paydirt_showroom_row]
    cmp qword ptr [rbp + 0x7a8], r10
    pop r10
    jne .Lfinish_write
    mov byte ptr [rbp + 0xf3], PAYDIRT_MARKER
    jmp .Lfinish_write
.Lverify_coupe_row:
    push r10
    lea r10, [rip + coupe_showroom_row]
    cmp qword ptr [rbp + 0x7a8], r10
    pop r10
    jne .Lfinish_write
    mov byte ptr [rbp + 0xf3], COUPE_MARKER
.Lfinish_write:
    popfq
    jmp coupe_buy_button_resume

.global coupe_compare_buy_button
coupe_compare_buy_button:
    cmp byte ptr [rdx], 0x26
    jne .Lcompare_stock
    movzx eax, word ptr [rdx + 1]
    cmp ax, COUPE_CODE
    je .Lcompare_owner
    cmp ax, PAYDIRT_CODE
    jne .Lcompare_stock
.Lcompare_owner:
    cmp byte ptr [rcx], 0x26
    jne .Lcompare_stock
    cmp word ptr [rcx + 1], ax
    jne .Lcompare_stock
    mov al, byte ptr [rdx + 3]
    cmp al, byte ptr [rcx + 3]
    je .Lcompare_stock
    xor eax, eax
    jmp coupe_buy_compare_resume
.Lcompare_stock:
    call coupe_buy_action_equal
    jmp coupe_buy_compare_resume

.global coupe_paid_descriptor
coupe_paid_descriptor:
    cmp cl, 0
    jne .Lstock_descriptor
    cmp dl, COUPE_SUBTYPE
    je .Lcustom_descriptor
    cmp dl, PAYDIRT_SUBTYPE
    jne .Lstock_descriptor
.Lcustom_descriptor:
    # Only the purchase and selected-row UI consumers see the new products.
    lea r11, [rip + stock_paid_descriptor_return]
    cmp qword ptr [rsp], r11
    je shared_showroom_descriptor
    lea r11, [rip + stock_selected_catalog_return]
    cmp qword ptr [rsp], r11
    je shared_showroom_descriptor
    lea r11, [rip + stock_card_text_return]
    cmp qword ptr [rsp], r11
    je shared_showroom_descriptor
    lea r11, [rip + stock_selected_description_return]
    cmp qword ptr [rsp], r11
    je shared_showroom_descriptor
.Lstock_descriptor:
    cmp cl, 0x15
    ja stock_descriptor_reject
    jmp stock_descriptor_resume

.global coupe_paid_buy_action
coupe_paid_buy_action:
    movzx ecx, byte ptr [rax + 1]
    test cl, cl
    jnz .Lnative_buy
    cmp byte ptr [rax + 2], COUPE_SUBTYPE
    je .Lcoupe_buy
    cmp byte ptr [rax + 2], PAYDIRT_SUBTYPE
    jne .Lnative_buy
    cmp byte ptr [rax + 3], PAYDIRT_MARKER
    jne stock_event_skip
    jmp .Lnative_buy
.Lcoupe_buy:
    cmp byte ptr [rax + 3], COUPE_MARKER
    jne stock_event_skip
.Lnative_buy:
    movzx eax, byte ptr [rax + 2]
    jmp stock_buy_action_resume

.global coupe_paid_validate_slot
coupe_paid_validate_slot:
    cmp byte ptr [rbp + 0x19d6], 0
    jne stock_paid_validate_slot
    cmp byte ptr [rbp + 0x19d7], COUPE_SUBTYPE
    je .Lvalidate_pickup
    cmp byte ptr [rbp + 0x19d7], PAYDIRT_SUBTYPE
    jne stock_paid_validate_slot
.Lvalidate_pickup:
    # Ask Groundwork to validate its native PU-44 delivery footprint.
    sub rsp, 0x48
    mov r10, qword ptr [rdx]
    mov qword ptr [rsp + 0x20], r10
    lea r10, [rsp + 0x38]
    mov qword ptr [rsp + 0x28], r10
    mov r10, qword ptr [rdx + 0x10]
    mov qword ptr [rsp + 0x30], r10
    mov word ptr [rsp + 0x38], 0x0b00
    lea rdx, [rsp + 0x20]
    mov r8, rdx
    call stock_paid_validate_slot
    add rsp, 0x48
    ret

.global coupe_paid_place_marker
coupe_paid_place_marker:
    cmp byte ptr [rbp + 0x19d6], 0
    jne .Lstock_place
    cmp dl, COUPE_SUBTYPE
    je .Lcoupe_place
    cmp dl, PAYDIRT_SUBTYPE
    jne .Lstock_place
    mov byte ptr [rdi + 0x11c8], PICKUP_SUBTYPE
    mov byte ptr [rdi + 0x11ca], PAYDIRT_MARKER
    jmp stock_place_marker_resume
.Lcoupe_place:
    mov byte ptr [rdi + 0x11c8], PICKUP_SUBTYPE
    mov byte ptr [rdi + 0x11ca], COUPE_MARKER
    jmp stock_place_marker_resume
.Lstock_place:
    mov byte ptr [rdi + 0x11ca], 0
    jmp stock_place_marker_resume

.global coupe_paid_ledger_label
coupe_paid_ledger_label:
    cmp cl, COUPE_SUBTYPE
    je .Lverify_ledger
    cmp cl, PAYDIRT_SUBTYPE
    jne stock_machine_label
.Lverify_ledger:
    # rbp is the purchase recorder frame. Scope the special labels to Buy.
    lea r11, [rip + stock_paid_receipt_return]
    cmp qword ptr [rbp + 0x48], r11
    jne stock_machine_label
    cmp cl, COUPE_SUBTYPE
    je .Lcoupe_receipt
    lea rax, [rip + .Lpaydirt_title]
    mov edx, .Lpaydirt_title_end - .Lpaydirt_title
    ret
.Lcoupe_receipt:
    lea rax, [rip + .Lcoupe_title]
    mov edx, .Lcoupe_title_end - .Lcoupe_title
    ret

.global coupe_paid_purchase_key
coupe_paid_purchase_key:
    test cl, cl
    jne stock_purchase_key
    cmp dl, COUPE_SUBTYPE
    je .Lcoupe_purchase_key
    cmp dl, PAYDIRT_SUBTYPE
    jne stock_purchase_key
    lea rax, [rip + .Lpaydirt_key]
    mov edx, .Lpaydirt_key_end - .Lpaydirt_key
    ret
.Lcoupe_purchase_key:
    lea rax, [rip + .Lcoupe_key]
    mov edx, .Lcoupe_key_end - .Lcoupe_key
    ret

.global coupe_delivery_dispatch
coupe_delivery_dispatch:
    # The native flag remains false in the low byte of its Win64 ABI slot.
    movzx r10d, byte ptr [rsp + 0x30]
    cmp dl, PICKUP_SUBTYPE
    jne .Ldispatch_native
    cmp r10b, COUPE_MARKER
    je .Lcoupe_dispatch
    cmp r10b, PAYDIRT_MARKER
    jne .Ldispatch_native
    movabs r10, PAYDIRT_COOKIE
    jmp .Ldispatch_native
.Lcoupe_dispatch:
    movabs r10, COUPE_COOKIE
.Ldispatch_native:
    mov qword ptr [rsp + 0x30], r10
    jmp coupe_native_deliver_vehicle

.global coupe_delivery_format_gate
coupe_delivery_format_gate:
    lea r10, [rip + coupe_delivery_dispatch_resume]
    cmp qword ptr [rbp + 0x8c8], r10
    jne .Lnative_format
    cmp dil, PICKUP_SUBTYPE
    jne .Lnative_format
    movabs r10, COUPE_COOKIE
    cmp qword ptr [rbp + 0x8f8], r10
    je .Lcoupe_format
    movabs r10, PAYDIRT_COOKIE
    cmp qword ptr [rbp + 0x8f8], r10
    jne .Lnative_format
    mov r9, r13
    jmp paydirt_delivery_format
.Lcoupe_format:
    mov r9, r13
    jmp coupe_delivery_format
.Lnative_format:
    jmp coupe_native_runtime_formatter

.section .rodata
.Lcoupe_title:
    .ascii "Orange Lambo"
.Lcoupe_title_end:
    .zero 5
.Lpaydirt_title:
    .ascii "Paydirt Slot Machine"
.Lpaydirt_title_end:
.Lcoupe_key:
    .ascii "orange-road-coupe-purchase"
.Lcoupe_key_end:
.Lpaydirt_key:
    .ascii "paydirt-cabinet-purchase"
.Lpaydirt_key_end:

.section .note.GNU-stack,"",@progbits
