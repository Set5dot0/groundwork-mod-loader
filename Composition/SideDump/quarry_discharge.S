.intel_syntax noprefix
.text
.globl quarry_discharge_before_parcels
.type quarry_discharge_before_parcels, @function
quarry_discharge_before_parcels:
    /* The displaced call passes output in RCX, World in RDX, and dt in XMM2. */
    sub rsp, 0x88
    mov [rsp + 0x20], rcx
    mov [rsp + 0x28], rdx
    mov [rsp + 0x30], r8
    mov [rsp + 0x38], r9
    movaps [rsp + 0x40], xmm0
    movaps [rsp + 0x50], xmm1
    movaps [rsp + 0x60], xmm2
    movaps [rsp + 0x70], xmm3
    mov rcx, rdx
    movaps xmm1, xmm2
    call quarry_side_dump_discharge
    movaps xmm3, [rsp + 0x70]
    movaps xmm2, [rsp + 0x60]
    movaps xmm1, [rsp + 0x50]
    movaps xmm0, [rsp + 0x40]
    mov r9, [rsp + 0x38]
    mov r8, [rsp + 0x30]
    mov rdx, [rsp + 0x28]
    mov rcx, [rsp + 0x20]
    add rsp, 0x88
    jmp quarry_native_advance_parcels
.size quarry_discharge_before_parcels, .-quarry_discharge_before_parcels
.section .note.GNU-stack,"",@progbits
