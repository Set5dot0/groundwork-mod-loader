.intel_syntax noprefix
.section .text,"ax",@progbits

# Both callers use bit 8 for their tagged trailer. The native kind separates
# the Quarry platform (1) from the Ready-Set-Gas fuel trailer (2).
.global combined_trailer_capture_model_identity
combined_trailer_capture_model_identity:
    mov BYTE PTR [rbp + 0x16d], r9b
    mov BYTE PTR [rbp + 0x16c], 0
    pushfq
    bt r9d, 8
    jnc .Lscope_ready
    cmp r9b, 2
    jne .Lcheck_quarry
    mov BYTE PTR [rbp + 0x16c], 1
    jmp .Lscope_ready
.Lcheck_quarry:
    cmp r9b, 1
    jne .Lscope_ready
    mov BYTE PTR [rbp + 0x16c], 2
.Lscope_ready:
    popfq
    jmp quarry_model_capture_scope_return

.global combined_trailer_select_model_path
combined_trailer_select_model_path:
    pushfq
    cmp BYTE PTR [rbp + 0x16c], 2
    jne .Lready_set_gas_or_stock
    lea r8, [rip + .Lquarry_model_path]
    mov r9d, .Lquarry_model_path_end - .Lquarry_model_path
    popfq
    jmp quarry_model_select_path_return
.Lready_set_gas_or_stock:
    popfq
    jmp rsg_render_model_path

.section .rodata,"a",@progbits
.Lquarry_model_path:
    .ascii "models/quarry-side-dump.glb"
.Lquarry_model_path_end:

.section .note.GNU-stack,"",@progbits
