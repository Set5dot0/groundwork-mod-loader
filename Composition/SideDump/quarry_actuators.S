.intel_syntax noprefix
.section .text,"ax",@progbits
.global quarry_actuator_pose
.hidden quarry_actuator_pose
.type quarry_actuator_pose,@function

.macro restore_actuator_call
    movaps xmm0, [rsp + 0x20]
    movaps xmm1, [rsp + 0x30]
    movaps xmm2, [rsp + 0x40]
    movaps xmm3, [rsp + 0x50]
    movaps xmm4, [rsp + 0x60]
    movaps xmm5, [rsp + 0x70]
    add rsp, 0xa0
    pop r11
    pop r10
    pop r9
    pop r8
    pop rdx
    pop rcx
.endm

# Stock reached this branch after verifying a platform part has 23 name bytes.
# Apply the dedicated pose to the hydraulic parts and the side sliding hatch.
quarry_actuator_pose:
    mov rcx, qword ptr [rsp + 0x60]
    pushfq
    push rax
    movabs rax, 0x485f797272617551  # Quarry_H
    cmp qword ptr [rcx], rax
    jne .Lcheck_hatch
    movabs rax, 0x63696c7561726479  # ydraulic
    cmp qword ptr [rcx + 8], rax
    jne .Lordinary_part
    cmp dword ptr [rcx + 16], 0x7261505f  # _Par
    jne .Lordinary_part
    cmp word ptr [rcx + 20], 0x5f74  # t_
    jne .Lordinary_part
    movzx eax, byte ptr [rcx + 22]
    sub eax, 'A'
    cmp eax, 7
    ja .Lordinary_part
    jmp .Lresolve_pose

.Lcheck_hatch:
    movabs rax, 0x535f797272617551  # Quarry_S
    cmp qword ptr [rcx], rax
    jne .Lordinary_part
    movabs rax, 0x64696c535f656469  # ide_Slid
    cmp qword ptr [rcx + 8], rax
    jne .Lordinary_part
    cmp dword ptr [rcx + 16], 0x61485f65  # e_Ha
    jne .Lordinary_part
    cmp word ptr [rcx + 20], 0x6374  # tc
    jne .Lordinary_part
    cmp byte ptr [rcx + 22], 'h'
    jne .Lordinary_part
    mov eax, 8

.Lresolve_pose:
    push rcx
    push rdx
    push r8
    push r9
    push r10
    push r11
    sub rsp, 0xa0
    movaps [rsp + 0x20], xmm0
    movaps [rsp + 0x30], xmm1
    movaps [rsp + 0x40], xmm2
    movaps [rsp + 0x50], xmm3
    movaps [rsp + 0x60], xmm4
    movaps [rsp + 0x70], xmm5
    mov rcx, rsi
    mov edx, eax
    lea r8, [rsp + 0x80]
    call quarry_actuator_transform
    test eax, eax
    je .Lrestore_stock

    # Reuse stock transform comparison and ECS update. Scale stays at the
    # asset's authored 1.0 and the frame's other animation registers survive.
    movaps xmm12, [rsp + 0x80]
    movlps xmm6, [rsp + 0x90]
    movss xmm9, [rsp + 0x98]
    restore_actuator_call
    pop rax
    popfq
    mov r8, qword ptr [rsp + 0x38]
    jmp quarry_actuator_publish

.Lrestore_stock:
    restore_actuator_call
.Lordinary_part:
    pop rax
    popfq
    jmp quarry_actuator_stock
.size quarry_actuator_pose, .-quarry_actuator_pose

.section .note.GNU-stack,"",@progbits
