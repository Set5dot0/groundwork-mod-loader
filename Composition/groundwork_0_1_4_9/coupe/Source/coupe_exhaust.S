.intel_syntax noprefix

.section .train_code,"ax",@progbits
.hidden coupe_identity_matches

# Each native outlet is 32 bytes: position, direction, smoke size, and a
# mount tag. Zero anchors an outlet directly to the rendered machine root.
# The second record is initially absent on the PU-44.
.macro align_coupe_outlets machine, primary, secondary
    pushfq
    cmp byte ptr [\machine + 0x616], 0x0b
    jne .Lresume\@
    push rax
    push rcx
    mov rcx, \machine
    sub rsp, 0x28
    call coupe_identity_matches
    add rsp, 0x28
    test eax, eax
    je .Lrestore\@

    mov rax, qword ptr [rip + .Lleft_pipe]
    mov qword ptr [rbp + \primary], rax
    mov rax, qword ptr [rip + .Lright_pipe]
    mov qword ptr [rbp + \secondary], rax
    mov eax, dword ptr [rip + .Lpipe_depth]
    mov dword ptr [rbp + \primary + 0x08], eax
    mov dword ptr [rbp + \secondary + 0x08], eax
    mov qword ptr [rbp + \primary + 0x0c], 0
    mov qword ptr [rbp + \secondary + 0x0c], 0
    mov dword ptr [rbp + \primary + 0x14], 0xbf800000
    mov dword ptr [rbp + \secondary + 0x14], 0xbf800000
    mov eax, dword ptr [rbp + \primary + 0x18]
    mov dword ptr [rbp + \secondary + 0x18], eax
    mov byte ptr [rbp + \primary + 0x1c], 0
    mov dword ptr [rbp + \secondary + 0x1c], 0
.Lrestore\@:
    pop rcx
    pop rax
.Lresume\@:
    popfq
.endm

.global coupe_exhaust_cabin_outlets
.type coupe_exhaust_cabin_outlets, @function
coupe_exhaust_cabin_outlets:
    align_coupe_outlets r13, 0x3b0, 0x418
    mov rax, qword ptr [rbp + 0x3c0]
    jmp coupe_exhaust_cabin_resume
.size coupe_exhaust_cabin_outlets, . - coupe_exhaust_cabin_outlets

.global coupe_exhaust_world_outlets
.type coupe_exhaust_world_outlets, @function
coupe_exhaust_world_outlets:
    align_coupe_outlets r15, 0x1c0, 0x2f0
    movups xmm0, xmmword ptr [rbp + 0x1c0]
    jmp coupe_exhaust_world_resume
.size coupe_exhaust_world_outlets, . - coupe_exhaust_world_outlets

.global coupe_exhaust_particle_mask
.type coupe_exhaust_particle_mask, @function
coupe_exhaust_particle_mask:
    # The native emitter ANDs this mask with its incrementing particle serial
    # to choose an outlet. Set bit zero for the coupe, so both pipes share the
    # native particle budget. RSI is the kind and R13 the validated fleet index.
    pushfq
    cmp sil, 0x0b
    jne .Lstock_mask
    push rcx
    mov rax, qword ptr [rbp + 0x560]
    imul rcx, r13, 0x620
    add rcx, qword ptr [rax + 0x2e50]
    sub rsp, 0x20
    call coupe_identity_matches
    add rsp, 0x20
    pop rcx
    test eax, eax
    je .Lstock_mask
    mov eax, 1
    jmp .Lmask_done
.Lstock_mask:
    mov eax, dword ptr [rbp + 0x490]
.Lmask_done:
    popfq
    jmp coupe_exhaust_particle_resume
.size coupe_exhaust_particle_mask, . - coupe_exhaust_particle_mask

.section .rodata.coupe_exhaust,"a",@progbits
.p2align 2
# Centers of the two visible pipe openings in the game-ready GLB.
.Lleft_pipe:  .float -0.568, 0.340625
.Lright_pipe: .float  0.568, 0.340625
.Lpipe_depth: .float -1.940

.section .note.GNU-stack,"",@progbits
