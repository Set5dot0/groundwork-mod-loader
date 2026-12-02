.intel_syntax noprefix
.section .train_code,"ax",@progbits
# The stock processor handles already-paid orders. RBP-0x50 holds this call's
# target trailer. RBP-0x48 is scratch for the resolved coupled machine slot.
# Once the slot is consumed, its low four bytes hold the active bed capacity.
# The native deposit result is a separate float at RBP-0x44.
.global hopper_silo_order_resolve
hopper_silo_order_resolve:
    mov qword ptr [rbp-0x50],0
    test rax,rax
    jz silo_order_no_machines
    mov rcx,[rcx]
    sub rcx,0xd30
    lea r8,[rbp-0x48]
    call hopper_silo_order_tractor
    mov [rbp-0x50],rax
    mov r8,[rbp-0x38]
    mov rdx,[rbp-0x20]
    mov rcx,[rbp-0x30]
    mov rax,[r8+0x10]
    cmp qword ptr [rbp-0x50],0
    je silo_order_stock_search
    mov rbx,[rbp-0x48]
    jmp silo_order_found_slot

# Silo positions are checked every dispensing step. A detached trailer no
# longer resolves, and therefore uses the native missing-vehicle refund.
.global hopper_silo_order_alignment
hopper_silo_order_alignment:
    cmp qword ptr [rbp-0x50],0
    je silo_stock_aligned
    mov rcx,[rbp-0x50]
    jmp hopper_silo_can_dispense

.global hopper_silo_order_key
hopper_silo_order_key:
    mov rcx,[rbp-0x50]
    test rcx,rcx
    je .Lkeep_machine_key
    call hopper_silo_capacity
    movss [rbp-0x48],xmm0
    mov rcx,[rbp-0x50]
    call quarry_side_dump_key
    mov rbx,rax
.Lkeep_machine_key:
    mov r12,[rbp-0x30]
    mov r14,[r12]
    jmp silo_order_key_continue

.global hopper_silo_order_cap
hopper_silo_order_cap:
    movzx esi,byte ptr [r15+0x616]
    cmp qword ptr [rbp-0x50],0
    jne .Lhopper_capacity
    lea rax,[rip+silo_stock_capacities]
    movss xmm9,[rax+rsi*4]
    jmp silo_order_cap_continue
.Lhopper_capacity:
    movss xmm9,[rbp-0x48]
    jmp silo_order_cap_continue

.global hopper_silo_order_set_cap
hopper_silo_order_set_cap:
    cmp qword ptr [rbp-0x50],0
    je silo_stock_set_capacity
    mov eax,[rbp-0x48]
    mov [rcx+0x164],eax
    ret

.global hopper_silo_order_publish
hopper_silo_order_publish:
    movss xmm0,[rbp-0x44]
    cmp qword ptr [rbp-0x50],0
    je .Lkeep_revision
    xorps xmm1,xmm1
    ucomiss xmm0,xmm1
    jbe .Lkeep_revision
    mov rcx,r14
    mov rdx,rbx
    call hopper_silo_publish_load
    movss xmm0,[rbp-0x44]
.Lkeep_revision:
    jmp silo_order_publish_continue

.section .note.GNU-stack,"",@progbits
