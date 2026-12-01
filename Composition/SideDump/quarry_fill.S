.intel_syntax noprefix

.section .text,"ax",@progbits
.global quarry_fill_ramp_pose
.hidden quarry_fill_ramp_pose
.type quarry_fill_ramp_pose,@function

# Both native ramp names reach this site with the applied tip quaternion in
# XMM12. Use only Ramp_R for the Quarry dirt, leaving the tub on Ramp_L.
quarry_fill_ramp_pose:
    movaps xmm6, xmmword ptr [rsp + 0x80]
    pushfq
    push rax
    mov rax, qword ptr [rsp + 0x60 + 0x10]
    cmp byte ptr [rax + 22], 'R'
    jne .Lresume

    push rcx
    push rdx
    push r8
    push r9
    push r10
    push r11
    sub rsp, 0xc0
    movaps [rsp + 0x20], xmm0
    movaps [rsp + 0x30], xmm1
    movaps [rsp + 0x40], xmm2
    movaps [rsp + 0x50], xmm3
    movaps [rsp + 0x60], xmm4
    movaps [rsp + 0x70], xmm5

    movaps [rsp + 0x80], xmm12
    movlps [rsp + 0x90], xmm6
    movss [rsp + 0x98], xmm9
    mov rcx, rsi
    mov rdx, r11
    lea r8, [rsp + 0x80]
    call quarry_fill_pose
    test eax, eax
    jz .Lrestore

    # Preserve the native continuation and its change-detection path.
    movlps xmm6, [rsp + 0x90]
    movss xmm0, [rsp + 0x98]
    movss xmm9, xmm0
    mov rax, qword ptr [rsp + 0x9c]
    mov qword ptr [rsp + 0x100 + 0x240], rax
    mov eax, dword ptr [rsp + 0xa4]
    mov dword ptr [rsp + 0x100 + 0x140], eax

.Lrestore:
    movaps xmm0, [rsp + 0x20]
    movaps xmm1, [rsp + 0x30]
    movaps xmm2, [rsp + 0x40]
    movaps xmm3, [rsp + 0x50]
    movaps xmm4, [rsp + 0x60]
    movaps xmm5, [rsp + 0x70]
    add rsp, 0xc0
    pop r11
    pop r10
    pop r9
    pop r8
    pop rdx
    pop rcx
.Lresume:
    pop rax
    popfq
    jmp quarry_fill_ramp_resume
.size quarry_fill_ramp_pose, .-quarry_fill_ramp_pose

.section .note.GNU-stack,"",@progbits
