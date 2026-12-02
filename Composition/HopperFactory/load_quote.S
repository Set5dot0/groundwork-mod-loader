.intel_syntax noprefix
.section .train_code,"ax",@progbits

/* Factory placements can be resized and can have three-axis rotation.
   This entry reuses the stock alignment function's transform and epilogue.
   UINT32_MAX cannot be a stock machine kind. RDI is the three-float output. */
.global hopper_silo_world_mouth
hopper_silo_world_mouth:
    push rsi
    push rdi
    push rbx
    sub rsp,0xb0
    movaps [rsp+0xa0],xmm12
    movaps [rsp+0x90],xmm11
    movaps [rsp+0x80],xmm10
    movaps [rsp+0x70],xmm9
    movaps [rsp+0x60],xmm8
    movaps [rsp+0x50],xmm7
    movaps [rsp+0x40],xmm6
    mov rdi,rcx
    mov ebx,-1
    jmp hopper_silo_transform_start

.global hopper_silo_machine_pose
hopper_silo_machine_pose:
    cmp ebx,-1
    jne .Lstock_pose
    pxor xmm0,xmm0
    movss [rsp+0x30],xmm0
    jmp hopper_silo_pose_done
.Lstock_pose:
    lea rcx,[rsp+0x24]
    mov rdx,rdi
    jmp hopper_silo_pose_call

.global hopper_silo_capture_mouth
hopper_silo_capture_mouth:
    cmp ebx,-1
    jne .Lcontinue_stock_geometry
    movss [rdi],xmm7
    movlps [rdi+4],xmm4
    jmp hopper_silo_transform_epilogue
.Lcontinue_stock_geometry:
    movss xmm3,[rsp+0x24]
    jmp hopper_silo_relative_transform

/* The stock kind mask and first 8 instructions remain native on stock
   dump trucks. A registered/tracked hopper uses the same factory lookup. */
.global hopper_silo_quote_kind
hopper_silo_quote_kind:
    movzx ecx,byte ptr [r14+rax+0x616]
    cmp ecx,0x16
    ja .Llookup
    bt dword ptr [rip+.Lstock_dump_kinds],ecx
    jc hopper_silo_quote_machine
.Llookup:
    push r8
    push r9
    push rax
    sub rsp,0x28
    mov rcx,r12
    mov rdx,r8
    call hopper_silo_trailer
    test rax,rax
    lea rsp,[rsp+0x28]
    pop rax
    pop r9
    pop r8
    jz hopper_silo_quote_refuse
    jmp hopper_silo_quote_machine
.Lstock_dump_kinds:
    .long 0x600200

.global hopper_silo_quote_alignment
hopper_silo_quote_alignment:
    sub rsp,0x38
    mov rcx,r12
    mov rdx,[rbp+0x10]
    call hopper_silo_trailer
    add rsp,0x38
    mov rdx,r15
    test rax,rax
    jz .Lstock_align
    mov rcx,rax
    jmp hopper_silo_aligned
.Lstock_align:
    mov rcx,r14
    jmp hopper_silo_stock_align

.global hopper_silo_quote_gate
hopper_silo_quote_gate:
    sub rsp,0x20
    mov rcx,r12
    mov rdx,[rbp+0x10]
    call hopper_silo_trailer
    add rsp,0x20
    test rax,rax
    jz .Lstock_angle
    movss xmm0,[rax+0x1e4]
    ucomiss xmm0,[rip+.Lclosed]
    jb .Lopen_gate
    ucomiss xmm0,[rip+.Lone]
    ja .Lopen_gate
    jmp hopper_silo_quote_gate_ok
.Lopen_gate:
    mov rcx,rax
    sub rsp,0x20
    call quarry_trailer_kind
    add rsp,0x20
    cmp eax,2
    je .Lraised_bed
    lea rax,[rip+.Lclose_message]
    mov edx,.Lclose_message_end-.Lclose_message
    jmp .Llower_for_loading
.Lraised_bed:
    lea rax,[rip+.Llower_message]
    mov edx,.Llower_message_end-.Llower_message
.Llower_for_loading:
    mov [rsi+8],rax
    mov [rsi+0x10],rdx
    jmp hopper_silo_quote_error_return
.Lstock_angle:
    movss xmm0,[r14+0x5e4]
    jmp hopper_silo_quote_native_angle

.global hopper_silo_quote_room
hopper_silo_quote_room:
    sub rsp,0x30
    mov rcx,r12
    mov rdx,[rbp+0x10]
    call hopper_silo_trailer
    test rax,rax
    jz .Lstock_space
    mov rcx,r12
    mov rdx,rax
    lea r8,[rsp+0x20]
    call hopper_silo_quote_load
    movss xmm7,[rsp+0x20]
    add rsp,0x30
    movaps xmm1,xmm0
    xorps xmm0,xmm0
    mov rdi,[rbp+0x10]
    jmp hopper_silo_quote_remaining
.Lstock_space:
    add rsp,0x30
    movzx eax,byte ptr [r14+0x616]
    jmp hopper_silo_quote_stock_capacity

.global hopper_silo_quote_id
hopper_silo_quote_id:
    mov r9,rdx
    mov rdx,r12
    jmp hopper_silo_identity

.section .rodata
.Lclose_message: .ascii "Close the hopper bottom gate before loading"
.Lclose_message_end:
.Llower_message: .ascii "Lower the side-dump bed before loading"
.Llower_message_end:
.balign 4
.Lclosed: .float 0.985
.Lone: .float 1.0
.section .note.GNU-stack,"",@progbits
