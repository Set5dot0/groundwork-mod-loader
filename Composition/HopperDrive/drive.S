.intel_syntax noprefix
.section .text,"ax",@progbits

# At these two entries the native input mapper has already accepted the
# driver's trailer-load action. A bottom slide changes no hitch geometry,
# deploys no stabilizers and has no dependency on the tractor parking brake.
.macro gate_command name, native_continue, target, message, end
.global \name
\name:
    mov rcx, qword ptr [rbp+0xd20]
    mov rdx, r15
    call hopper_silo_trailer
    test rax, rax
    jz .Lstock_action\@
    mov rcx, rax
    call quarry_trailer_kind
    cmp eax, 1
    jne .Lstock_action\@
    movzx eax, byte ptr [rcx+0x232]
    sub eax, 2
    cmp eax, 3
    ja .Lstock_action\@
    mov byte ptr [rcx+0x232], \target
    mov edi, \end - \message
    mov r8, rdi
    xor edx, edx
    call hopper_drive_allocate
    test rax, rax
    jz hopper_drive_oom
    mov rbx, rax
    mov rcx, rax
    lea rdx, [rip+\message]
    mov r8, rdi
    call hopper_drive_copy
    # The ordinary gate path clones a machine before posting both native
    # events. This path has no machine clone for the common epilogue to drop.
    mov qword ptr [rbp+0x590], 0
    jmp hopper_drive_post
.Lstock_action\@:
    mov rax, qword ptr [rbp+0xd20]
    jmp \native_continue
.endm
gate_command hopper_gate_close, hopper_close_native, 3, .Lclosing, .Lclosing_end
gate_command hopper_gate_open, hopper_open_native, 5, .Lopening, .Lopening_end

# Both physics implementations reach this comparison after they have solved
# the hitch and positioned the platform chassis. Its native ramp-transition
# block can write back into the tractor. The slide instead advances only its
# own serialized progress/stage, at the same 4.5 second travel rate.
.macro check_moving stage, trailer, fallback
    cmp \stage, 3
    je .Lcheck_id\@
    cmp \stage, 5
    jne \fallback
.Lcheck_id\@:
    cmp qword ptr [\trailer], 1
    jne \fallback
    push rcx
    push rax
    lea rcx, [\trailer]
    sub rsp, 32
    call quarry_trailer_kind
    cmp eax, 1
    lea rsp, [rsp+32]
    pop rax
    pop rcx
    jne \fallback
.endm

.macro step_gate trailer, step
    movss xmm1, dword ptr [\step]
    movss xmm0, dword ptr [\trailer+0x1e4]
    cmp byte ptr [\trailer+0x232], 3
    je .Lclosing_tick\@
    subss xmm0, xmm1
    xorps xmm1, xmm1
    maxss xmm0, xmm1
    ucomiss xmm0, xmm1
    ja .Lstore_gate\@
    mov byte ptr [\trailer+0x232], 2
    mov word ptr [\trailer+0x22c], 0
    jmp .Lstore_gate\@
.Lclosing_tick\@:
    addss xmm0, xmm1
    movss xmm1, dword ptr [rip+.Lone]
    minss xmm0, xmm1
    ucomiss xmm0, xmm1
    jb .Lstore_gate\@
    mov byte ptr [\trailer+0x232], 4
.Lstore_gate\@:
    movss dword ptr [\trailer+0x1e4], xmm0
.endm

.global hopper_gate_fixed_step
hopper_gate_fixed_step:
    check_moving bl, r13, .Lstock_fixed
    step_gate r13, "rip+hopper_gate_fixed_delta"
    mov r15, r13
    lea rsi, [rbp+0x70]
    jmp hopper_fixed_tow
.Lstock_fixed:
    cmp bl, 3
    je hopper_fixed_close_native
    jmp hopper_fixed_other_native

.global hopper_gate_frame_step
hopper_gate_frame_step:
    # RDI is reloaded from the per-trailer slot because some entries here
    # come directly from the hitch solver, before the native ramp sets RDI.
    mov rdi, qword ptr [rbp+0x6be0]
    check_moving sil, rdi, .Lstock_frame
    step_gate rdi, "rbp+0x6770"
    mov r12, qword ptr [rbp+0x6bd0]
    mov rdx, qword ptr [rbp+0x6ad0]
    mov dword ptr [rbp+0x68d0], 0
    mov dword ptr [rbp+0x68a0], 0
    jmp hopper_frame_tow
.Lstock_frame:
    cmp sil, 3
    je hopper_frame_close_native
    jmp hopper_frame_other_native

# The fixed-rate solver already uses its constant transport frame height.
# Apply the same independent gate/chassis treatment to its frame-rate twin.
.global hopper_drive_frame_height
hopper_drive_frame_height:
    pushfq
    push rcx
    push rax
    mov rcx, rdi
    sub rsp, 40
    call quarry_trailer_kind
    cmp eax, 1
    lea rsp, [rsp+40]
    pop rax
    pop rcx
    jne .Lstock_height
    movss xmm0, dword ptr [rip+.Lone]
    jmp .Lheight_done
.Lstock_height:
    movss xmm0, dword ptr [rdi+0x1e4]
.Lheight_done:
    popfq
    jmp hopper_frame_height_native

.section .rodata,"a",@progbits
.p2align 2
.Lone: .float 1.0
.Lopening: .ascii "QUARRY HOPPER - BOTTOM GATE OPENING"
.Lopening_end:
.Lclosing: .ascii "QUARRY HOPPER - BOTTOM GATE CLOSING"
.Lclosing_end:
.section .note.GNU-stack,"",@progbits
