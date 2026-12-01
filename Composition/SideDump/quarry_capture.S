.intel_syntax noprefix
.section .text,"ax",@progbits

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

.section .note.GNU-stack,"",@progbits
