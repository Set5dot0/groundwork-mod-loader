.intel_syntax noprefix
.section .train_code,"ax",@progbits

.global combined_pickup_variant
.hidden combined_pickup_variant
.type combined_pickup_variant, @function

# A native owned MachineState starts with its string identity. Preserve
# all registers except RAX and flags, as both existing matchers do.
# 0 = stock pickup, 1 = Orange Road Coupe, 2 = Paydirt cabinet.
combined_pickup_variant:
    sub rsp, 0x28
    call coupe_identity_matches
    test eax, eax
    jne .Lvariant_return
    call paydirt_identity_matches
    add eax, eax
.Lvariant_return:
    lea rsp, [rsp + 0x28]
    ret
.size combined_pickup_variant, . - combined_pickup_variant

.global combined_body_pickup
.type combined_body_pickup, @function

# The stock renderer reaches this hook only for PU-44. Its bounded
# machine index is already converted to a record offset in R8.
combined_body_pickup:
    push rax
    push rcx
    sub rsp, 0x20
    lea rcx, [rax + r8]
    call combined_pickup_variant
    cmp eax, 1
    lea rsp, [rsp + 0x20]
    pop rcx
    pop rax
    jb .Lstock_body
    ja .Lpaydirt_body

    lea r14, [rip + .Lcoupe_model]
    mov ebx, .Lcoupe_model_end - .Lcoupe_model
    jmp coupe_body_finish
.Lpaydirt_body:
    lea r14, [rip + .Lpaydirt_model]
    mov ebx, .Lpaydirt_model_end - .Lpaydirt_model
    jmp coupe_body_finish
.Lstock_body:
    mov ebx, 21
    jmp coupe_body_stock
.size combined_body_pickup, . - combined_body_pickup

.global combined_rock_collision
.type combined_rock_collision, @function

# Substitute only the default five-box PU-44 specification. By leaving
# the native transformation and allocation intact, both shapes use the
# same collision ownership contract as the stock pickup.
combined_rock_collision:
    cmp byte ptr [rcx + 0x616], 11
    jne .Lnative_rocks
    cmp r8, 5
    jne .Lnative_rocks
    lea rax, [rip + coupe_stock_rock_specs]
    cmp rdx, rax
    jne .Lnative_rocks

    push rax
    sub rsp, 0x20
    call combined_pickup_variant
    cmp eax, 1
    lea rsp, [rsp + 0x20]
    pop rax
    jb .Lnative_rocks
    ja .Lpaydirt_rocks

    lea rdx, [rip + .Lcoupe_rocks]
    mov r8d, (.Lcoupe_rocks_end - .Lcoupe_rocks) / 28
    jmp .Lnative_rocks
.Lpaydirt_rocks:
    lea rdx, [rip + .Lpaydirt_rocks_specs]
    mov r8d, (.Lpaydirt_rocks_end - .Lpaydirt_rocks_specs) / 28
.Lnative_rocks:
    jmp coupe_native_rock_collision
.size combined_rock_collision, . - combined_rock_collision

.section .rodata.pickup_variants,"a",@progbits
.Lcoupe_model:
    .ascii "models/map/quarry/orange-road-coupe-pu44.glb"
.Lcoupe_model_end:
.Lpaydirt_model:
    .ascii "models/map/quarry/paydirt-cabinet.glb"
.Lpaydirt_model_end:
.p2align 2
.Lcoupe_rocks:
    .include "coupe_rock_boxes.inc"
.Lcoupe_rocks_end:
.Lpaydirt_rocks_specs:
    .include "paydirt_rock_boxes.inc"
.Lpaydirt_rocks_end:

.section .note.GNU-stack,"",@progbits
