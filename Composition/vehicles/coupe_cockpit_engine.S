.intel_syntax noprefix
.section .train_code,"ax",@progbits
.global coupe_local_engine_gain
.hidden combined_pickup_variant
# The local mixer owns one bank per kind. The selected machine is fixed for
# this pass. Reset cached gain after smoothing so even a pickup->coupe seat
# switch silences both running engine voices on the very first update.
coupe_local_engine_gain:
    cmp byte ptr [rax+r15*8+4], 11
    jne .Lstore
    cmp byte ptr [rax+r15*8+5], 11
    jb .Lstore
    cmp byte ptr [rax+r15*8+5], 12
    ja .Lstore
    push rcx
    mov rcx, qword ptr [rbp+0x8e0]
    cmp byte ptr [rcx+0x616], 11
    jne .Lrestore_selection
    push rax
    sub rsp, 32
    call combined_pickup_variant
    add rsp, 32
    test eax, eax
    pop rax
    jz .Lrestore_selection
    xorps xmm2, xmm2
.Lrestore_selection:
    pop rcx
.Lstore:
    movss dword ptr [rax+r15*8], xmm2
    jmp coupe_local_engine_gain_continue
.section .note.GNU-stack,"",@progbits
