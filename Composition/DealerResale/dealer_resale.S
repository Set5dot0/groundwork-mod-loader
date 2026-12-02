.intel_syntax noprefix
.section .train_code,"ax",@progbits

.equ NATIVE_PICKUP, 11
.equ COUPE_PRODUCT, 2
#if RESALE_COUPE
.equ SLOTS_PRODUCT, 3
#else
.equ SLOTS_PRODUCT, 2
#endif

# Win64 RCX is an owned MachineState. Return its dealer subtype in EAX.
# The identity matchers preserve the other registers.
.Ldealer_subtype:
    cmp byte ptr [rcx + 0x616], NATIVE_PICKUP
    jne .Lordinary_machine
    sub rsp, 0x28
#if RESALE_COUPE
    # Authored display coupes have a shorter ID than a paid delivery.
    cmp qword ptr [rcx + 0x10], 33
    jb .Ltry_slots
    call coupe_identity_matches
    test eax, eax
    jne .Lcoupe_product
.Ltry_slots:
#endif
#if RESALE_SLOTS
    call paydirt_identity_matches
    test eax, eax
    jne .Lslots_product
#endif
    add rsp, 0x28
.Lordinary_machine:
    xor eax, eax
    ret
#if RESALE_COUPE
.Lcoupe_product:
    mov eax, COUPE_PRODUCT
    add rsp, 0x28
    ret
#endif
#if RESALE_SLOTS
.Lslots_product:
    mov eax, SLOTS_PRODUCT
    add rsp, 0x28
    ret
#endif

.global dealer_resale_match_owned
dealer_resale_match_owned:
    # AL is the selected showroom subtype. R14 is the owned machine.
    cmp byte ptr [r14 + 0x616], NATIVE_PICKUP
    jne .Lcompare_native
    push rax
    push rcx
    sub rsp, 0x20
    mov rcx, r14
    call .Ldealer_subtype
    test eax, eax
    jz .Lrestore_native
    cmp al, byte ptr [rsp + 0x28]
    lea rsp, [rsp + 0x20]
    pop rcx
    pop rax
    jmp dealer_resale_match_resume
.Lrestore_native:
    add rsp, 0x20
    pop rcx
    pop rax
.Lcompare_native:
    cmp byte ptr [r14 + 0x616], al
    jmp dealer_resale_match_resume

.global dealer_resale_find_price
dealer_resale_find_price:
    # The native handler has validated the fleet index and sale eligibility.
    # Use the same showroom row as the quote, then resume native depreciation.
    push rax
    push rcx
    sub rsp, 0x20
    lea rcx, [rax + rcx]
    call .Ldealer_subtype
    test eax, eax
    jz .Lnative_sale_price
#if RESALE_COUPE && RESALE_SLOTS
    mov edx, eax
    xor ecx, ecx
    call shared_showroom_descriptor
#elif RESALE_COUPE
    call coupe_showroom_descriptor
#else
    call paydirt_showroom_descriptor
#endif
    mov rsi, rax
    add rsp, 0x20
    pop rcx
    pop rax
    jmp dealer_resale_custom_price
.Lnative_sale_price:
    add rsp, 0x20
    pop rcx
    pop rax
    movzx eax, byte ptr [rax + rcx + 0x616]
    jmp dealer_resale_price_resume

# CL is the subtype from the sale descriptor. Return the native string slice.
.Lsale_name:
#if RESALE_COUPE
    cmp cl, COUPE_PRODUCT
    je .Lcoupe_name
#endif
#if RESALE_SLOTS
    cmp cl, SLOTS_PRODUCT
    je .Lslots_name
#endif
    xor eax, eax
    ret
#if RESALE_COUPE
.Lcoupe_name:
    lea rax, [rip + .Lcoupe_title]
    mov edx, .Lcoupe_title_end - .Lcoupe_title
    ret
#endif
#if RESALE_SLOTS
.Lslots_name:
    lea rax, [rip + .Lslots_title]
    mov edx, .Lslots_title_end - .Lslots_title
    ret
#endif

.global dealer_resale_receipt_name
dealer_resale_receipt_name:
    sub rsp, 0x28
    call .Lsale_name
    add rsp, 0x28
    test rax, rax
    jz dealer_resale_stock_name
    ret

.global dealer_resale_ledger_name
dealer_resale_ledger_name:
    # Scope the name override to the dealer's confirmed machine sale.
    lea rax, [rip + dealer_resale_ledger_return]
    cmp qword ptr [rsp + 0xb8], rax
    jne .Lnative_ledger
    mov ecx, ebx
    sub rsp, 0x20
    call .Lsale_name
    add rsp, 0x20
    test rax, rax
    jz .Lnative_ledger
    mov rcx, rax
    mov eax, edx
    jmp dealer_resale_ledger_label
.Lnative_ledger:
    movzx eax, bl
    shl eax, 3
    jmp dealer_resale_ledger_resume

.section .rodata.dealer_resale,"a",@progbits
#if RESALE_COUPE
.Lcoupe_title:
    .ascii "Orange Lambo"
.Lcoupe_title_end:
#endif
#if RESALE_SLOTS
.Lslots_title:
    .ascii "Paydirt Slot Machine"
.Lslots_title_end:
#endif

.section .note.GNU-stack,"",@progbits
