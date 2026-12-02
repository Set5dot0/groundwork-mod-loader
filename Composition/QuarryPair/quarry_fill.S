.intel_syntax noprefix

.section .text,"ax",@progbits
.global quarry_fill_ramp_pose
.hidden quarry_fill_ramp_pose
.type quarry_fill_ramp_pose,@function

# The native Ramp_R and three material aliases use XMM12 as the input tip.
# Ramp_L still animates the Side Dump tub and hydraulic hardware.
quarry_fill_ramp_pose:
    movaps xmm6, xmmword ptr [rsp + 0x80]
    pushfq
    push rax
    mov rax, qword ptr [rsp + 0x60 + 0x10]
    movzx eax, byte ptr [rax + 22]
    cmp eax, 'R'
    je .Ldirt
    sub eax, '4'
    cmp eax, 2
    ja .Lresume
    add eax, 4
    jmp .Lprepare
.Ldirt:
    mov eax, 1
.Lprepare:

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
    mov r9d, eax
    call quarry_cargo_fill_pose
    test eax, eax
    jz .Lrestore

    # Preserve the native continuation and its change-detection path.
    movaps xmm12, [rsp + 0x80]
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
