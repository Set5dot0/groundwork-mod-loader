.intel_syntax noprefix

.section .train_code,"ax",@progbits
.global train_caboose_material

# Groundwork 0.1.4.9. Replaces the 10-byte Opaque store at 0x143fe9e14.
# RDI holds the mutable StandardMaterial. R8 and R14 hold the lowercased name and length.
# The marked GLB material is authored BLEND with white baseColorFactor and
# COLOR_0 RGBA. Preserve its imported AlphaMode rather than relying on a
# hand-written Rust enum discriminant. Every other material replays stock.
# The following stock change-tick and base-alpha-one stores still execute;
# vertex alpha is multiplied into base alpha by the stock PBR shader.
train_caboose_material:
    pushfq
    push rax
    cmp r14, 26
    jne .Lstock_opaque
    movabs rax, 0x635f797272617571
    cmp qword ptr [r8], rax
    jne .Lstock_opaque
    movabs rax, 0x635f65736f6f6261
    cmp qword ptr [r8 + 8], rax
    jne .Lstock_opaque
    movabs rax, 0x616c675f7261656c
    cmp qword ptr [r8 + 16], rax
    jne .Lstock_opaque
    cmp word ptr [r8 + 24], 0x7373
    je .Lmaterial_done
.Lstock_opaque:
    mov dword ptr [rdi + 0xc0], 0
.Lmaterial_done:
    pop rax
    popfq
    jmp train_caboose_material_return

.section .note.GNU-stack,"",@progbits
