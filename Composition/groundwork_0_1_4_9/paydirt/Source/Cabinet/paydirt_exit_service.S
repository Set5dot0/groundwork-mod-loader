.intel_syntax noprefix
.section .train_code,"ax",@progbits
.global paydirt_exit_service
.hidden paydirt_process_exit_request
.type paydirt_exit_service, @function

# Run on the simulation command path after real input, while the
# native event vector still belongs to this command frame.
paydirt_exit_service:
    sub rsp, 0x30
    mov [rsp + 0x20], rax
    mov rcx, [rbp + 0x3290]
    mov rdx, [rbp + 0x3288]
    call paydirt_process_exit_request
    mov rax, [rsp + 0x20]
    add rsp, 0x30
    movaps xmm6, [rbp + 0x32a0]
    jmp paydirt_exit_service_resume

.size paydirt_exit_service, .-paydirt_exit_service

.section .note.GNU-stack,"",@progbits
