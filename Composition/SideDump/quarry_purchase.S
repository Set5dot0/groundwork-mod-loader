.intel_syntax noprefix
.section .text,"ax",@progbits

.equ PLATFORM_STORE_KIND, 2
.equ PLATFORM_NATIVE_KIND, 1
.equ QUARRY_MARKER, 0x81
.equ QUARRY_REQUEST_Y, 0xceb3ed95

.global quarry_purchase_preview, quarry_purchase_write_request, quarry_purchase_read_request
.global quarry_purchase_assign_id, quarry_purchase_label

# The purchase action category remains the native Platform category. The
# secondary action byte is otherwise unused for this trailer category.
quarry_purchase_preview:
    cmp r8b, PLATFORM_STORE_KIND
    jne .Lpreview_stock
    cmp r9b, QUARRY_MARKER
    jne .Lpreview_stock
    lea r8, [rdx + 0x2880]
    add rdx, 0x29f0
    jmp quarry_purchase_generate_id
.Lpreview_stock:
    sub rsp, 0x58
    cmp r8b, 4
    jmp quarry_purchase_preview_resume

# The native simulation computes its own Y from the terrain. Ship the Quarry
# discriminator in that float and preserve the serialized subtype enum.
quarry_purchase_write_request:
    cmp cl, PLATFORM_NATIVE_KIND
    jne .Lwrite_kind
    cmp byte ptr [rbp + 0x19d7], QUARRY_MARKER
    jne .Lwrite_kind
    mov dword ptr [rdi + 0x11e4], QUARRY_REQUEST_Y
.Lwrite_kind:
    mov byte ptr [rdi + 0x11f0], cl
    jmp quarry_purchase_write_resume

quarry_purchase_read_request:
    movzx ebx, byte ptr [rax + 0x11f0]
    cmp bl, PLATFORM_NATIVE_KIND
    jne .Lread_kind
    cmp dword ptr [rax + 0x11e4], QUARRY_REQUEST_Y
    jne .Lread_kind
    mov ebx, QUARRY_MARKER
.Lread_kind:
    jmp quarry_purchase_read_resume

# The temporary in-register tag reaches only the ID call. Restore the vanilla
# subtype before native bounds, render metadata, and saved state are built.
quarry_purchase_assign_id:
    cmp bl, QUARRY_MARKER
    jne .Lassign_stock
    mov ebx, PLATFORM_NATIVE_KIND
    mov dword ptr [rbp + 0x2684], 0x3f800000
    mov r8, r9
    call quarry_purchase_generate_id
    jmp quarry_purchase_assign_resume
.Lassign_stock:
    mov dword ptr [rbp + 0x2684], 0
    mov r8d, ebx
    call quarry_purchase_native_generate_id
    jmp quarry_purchase_assign_resume

quarry_purchase_label:
    cmp dword ptr [rbp + 0x2684], 0x3f800000
    jne .Lstock_label
    lea rdx, [rip + .Lquarry_label]
    mov r8d, .Lquarry_label_end - .Lquarry_label
    jmp quarry_purchase_label_resume
.Lstock_label:
    lea rax, [rip + quarry_purchase_native_name_lengths]
    mov r8, [rax + rbx*8]
    lea rax, [rip + quarry_purchase_native_names]
    mov rdx, [rax + rbx*8]
    jmp quarry_purchase_label_resume

.section .rodata,"a",@progbits
.Lquarry_label:
    .ascii "Quarry Side Dump"
.Lquarry_label_end:

.section .note.GNU-stack,"",@progbits
