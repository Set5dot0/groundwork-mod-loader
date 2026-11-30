.intel_syntax noprefix
.section .train_code,"ax",@progbits
.hidden combined_pickup_variant
.global coupe_spatial_engine_layers, coupe_spatial_engine_retire
.type coupe_spatial_engine_layers,@function
# RAX = start of native fleet, RCX = byte offset to the current vehicle.
# The caller has validated the fleet index. The PU-44's entire spatial
# loop list consists of OldPickupIdle and OldPickupDrive (11 and 12).
coupe_spatial_engine_layers:
    movzx r14d, byte ptr [rax + rcx + 0x616]
    cmp r14d, 11
    jne .Lnormal_layers
    push rax
    push rcx
    lea rcx, [rax + rcx]
    sub rsp, 32
    call combined_pickup_variant
    add rsp, 32
    test eax, eax
    pop rcx
    pop rax
    jne .Lno_engine_layers
.Lnormal_layers:
    jmp coupe_spatial_resolve_layers
.Lno_engine_layers:
    jmp coupe_spatial_next_machine
.size coupe_spatial_engine_layers, . - coupe_spatial_engine_layers

.type coupe_spatial_engine_retire,@function
# RAX = indexed native vehicle, R9 = the existing spatial source component.
# This catches an existing pickup voice whose fleet slot was reused by a
# coupe. Use the game's normal stale-source retirement for that entity.
coupe_spatial_engine_retire:
    cmp dl, 11
    jne .Lnative_source
    cmp byte ptr [r9 + 13], 11
    je .Lcheck_owner
    cmp byte ptr [r9 + 13], 12
    jne .Lnative_source
.Lcheck_owner:
    push rax
    push rcx
    mov rcx, rax
    sub rsp, 32
    call combined_pickup_variant
    add rsp, 32
    test eax, eax
    pop rcx
    pop rax
    jne .Lretire_source
.Lnative_source:
    cmp byte ptr [rax + 0x604], 1
    jmp coupe_spatial_active_check
.Lretire_source:
    jmp coupe_spatial_stale_source
.size coupe_spatial_engine_retire, . - coupe_spatial_engine_retire
.section .note.GNU-stack,"",@progbits
