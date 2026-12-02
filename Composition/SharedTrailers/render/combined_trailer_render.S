.intel_syntax noprefix
.section .text,"ax",@progbits

# Fuel uses native kind 2. The two platform products use kind 1 and persist
# their independent purchase identities in bits 8-9 of the renderer argument.
# Keep tag 1 for the original fuel model, name, scale and lamp handlers.
.global combined_trailer_capture_model_identity
combined_trailer_capture_model_identity:
    mov byte ptr [rbp + 0x16d], r9b
    mov byte ptr [rbp + 0x16c], 0
    pushfq
    cmp r9d, 0x102
    jne .Lhopper
    mov byte ptr [rbp + 0x16c], 1
    jmp .Lscope_ready
.Lhopper:
    cmp r9d, 0x101
    jne .Lside_dump
    mov byte ptr [rbp + 0x16c], 2
    jmp .Lscope_ready
.Lside_dump:
    cmp r9d, 0x201
    jne .Lscope_ready
    mov byte ptr [rbp + 0x16c], 3
.Lscope_ready:
    popfq
    jmp quarry_model_capture_scope_return

.global combined_trailer_select_model_path
combined_trailer_select_model_path:
    pushfq
    cmp byte ptr [rbp + 0x16c], 2
    jb .Lfuel_or_stock
    popfq
    jmp quarry_model_select_path
.Lfuel_or_stock:
    popfq
    jmp rsg_render_model_path

.section .note.GNU-stack,"",@progbits
