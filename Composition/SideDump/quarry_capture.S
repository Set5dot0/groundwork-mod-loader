.intel_syntax noprefix
.section .text,"ax",@progbits

# Stock reads the donor dump truck's 22 m³ ceiling here, then clamps it to
# the live bed capacity. Negative keys in this iterator come only from the
# Quarry adapter. For these beds both clamps should use the live bed capacity
# already loaded in xmm1. Keep the original donor table for regular trucks.
.global quarry_capture_capacity
quarry_capture_capacity:
    movzx ecx, cl
    pushfq
    cmp qword ptr [rbp + 0xb0], 0
    jns .Lstock_capacity
    movaps xmm2, xmm1
    popfq
    jmp quarry_capture_capacity_resume
.Lstock_capacity:
    movss xmm2, dword ptr [r8 + rcx*4]
    popfq
    jmp quarry_capture_capacity_resume

.global quarry_capture_axes
quarry_capture_axes:
    test rsi, rsi
    js .Ltrailer_axes
    mov rdx, qword ptr [r12 + 0x2e50]
    jmp quarry_capture_stock_axes
.Ltrailer_axes:
    mov eax, 9
    jmp quarry_capture_shared_axes

.global quarry_capture_material
quarry_capture_material:
    test r15, r15
    js .Ltrailer_material
    mov rdx, qword ptr [r12 + 0x2e50]
    jmp quarry_capture_stock_material
.Ltrailer_material:
    mov rdi, qword ptr [rax + rcx*8 + 0x70]
    xor esi, esi
    mov eax, 9
    jmp quarry_capture_shared_material

.global quarry_capture_report
quarry_capture_report:
    test r15, r15
    js quarry_capture_finish_report
    cmp r14, rbx
    je quarry_capture_finish_report
    jmp quarry_capture_stock_report

.global quarry_capture_state
quarry_capture_state:
    test r15, r15
    js quarry_capture_finish_state
    mov rdx, qword ptr [r12 + 0x2e50]
    jmp quarry_capture_stock_state

# The fleet remapper copies valid truck beds to their new machine indices.
# Quarry beds instead keep their trailer-stable key in the high-bit namespace.
.global quarry_restore_remap_bed
quarry_restore_remap_bed:
    test r8, r8
    js .Lkeep_quarry_key
    cmp r8, rdi
    jae quarry_restore_remap_next
    jmp quarry_restore_remap_stock
.Lkeep_quarry_key:
    mov r12, r8
    imul rax, rdx, 0x178
    lea rdx, [rcx + rax + 0x60]
    jmp quarry_restore_remap_clone

# Validate each custom bed through the native bed sanitizer instead of
# removing it as an invalid truck index.
.global quarry_restore_sanitize_bed
quarry_restore_sanitize_bed:
    test rdx, rdx
    js quarry_restore_sanitize_keep
    cmp rdx, rsi
    jae quarry_restore_sanitize_remove
    jmp quarry_restore_sanitize_stock

.section .note.GNU-stack,"",@progbits
