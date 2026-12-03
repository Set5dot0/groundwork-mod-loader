.intel_syntax noprefix
.section .train_code,"ax",@progbits
.hidden coupe_identity_matches

# Trailer and paid-depot fuel queries put the target index in different
# slots in the same HUD frame. Leave the formatter and its numeric lanes
# alone. RCX contains the machine kind; the result is a slice in RAX:RDX.
.macro fuel_target_name entry, index
.global \entry
.type \entry, @function
\entry:
    pushfq
    cmp cl, 0x0b
    jne .Lstock\@
    push rcx
    mov rax, qword ptr [rbp + \index]
    cmp rax, qword ptr [r13 + 0x2e58]
    jae .Lrestore_stock\@
    imul rax, rax, 0x620
    mov rcx, qword ptr [r13 + 0x2e50]
    add rcx, rax
    cmp byte ptr [rcx + 0x616], 0x0b
    jne .Lrestore_stock\@

    sub rsp, 0x28
    call coupe_identity_matches
    add rsp, 0x28
    test eax, eax
    je .Lrestore_stock\@
    pop rcx
    lea rax, [rip + .Llambo_name]
    mov edx, .Llambo_name_end - .Llambo_name
    popfq
    ret

.Lrestore_stock\@:
    pop rcx
.Lstock\@:
    popfq
    jmp coupe_stock_fuel_target_name
.size \entry, . - \entry
.endm

fuel_target_name coupe_fuel_target_name, 0x4f8
fuel_target_name coupe_depot_fuel_target_name, 0x4f0

.section .rodata.coupe_fuel_prompt,"a",@progbits
.Llambo_name:
    .ascii "Lambo"
.Llambo_name_end:

.section .note.GNU-stack,"",@progbits
