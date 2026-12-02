.intel_syntax noprefix
.section .text,"ax",@progbits

.equ PLATFORM_KIND, 1
.equ PLATFORM_STORE_GROUP, 2
.equ QUARRY_PENDING_KIND, 0x81
.equ RSG_PENDING_KIND, 0x82
.equ HOPPER_PENDING_KIND, 0x83

.global shared_trailer_purchase_preview
shared_trailer_purchase_preview:
    cmp r8b, PLATFORM_STORE_GROUP
    je quarry_purchase_preview
    jmp rsg_purchase_preview

.global shared_trailer_write_request
shared_trailer_write_request:
    cmp cl, PLATFORM_KIND
    je quarry_purchase_write_request
    jmp rsg_paid_queue

.global shared_trailer_read_request
shared_trailer_read_request:
    cmp byte ptr [rax + 0x11f0], RSG_PENDING_KIND
    je rsg_delivery_kind
    jmp quarry_purchase_read_request

.global shared_trailer_assign_id
shared_trailer_assign_id:
    cmp bl, HOPPER_PENDING_KIND
    je quarry_purchase_assign_id
    cmp bl, QUARRY_PENDING_KIND
    je quarry_purchase_assign_id

    # The Quarry delivery-label hook reads this local for every trailer.
    mov dword ptr [rbp + 0x2684], 0
    mov r8d, ebx
    jmp rsg_delivery_id_request

.section .note.GNU-stack,"",@progbits
