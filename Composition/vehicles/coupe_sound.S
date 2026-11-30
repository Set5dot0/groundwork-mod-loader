.intel_syntax noprefix
.section .train_code,"ax",@progbits
.global coupe_sound_tick
.hidden coupe_publish_sound
.hidden paydirt_seat_tick
# The native audio update already has R8 = Simulation and RCX = bounded active index.
coupe_sound_tick:
    pushfq
    push rax
    push rcx
    push rdx
    push r8
    push r9
    push r10
    push r11
    sub rsp, 0x80
    movdqu [rsp + 0x20], xmm0
    movdqu [rsp + 0x30], xmm1
    movdqu [rsp + 0x40], xmm2
    movdqu [rsp + 0x50], xmm3
    movdqu [rsp + 0x60], xmm4
    movdqu [rsp + 0x70], xmm5
    mov rdx, rcx
    mov rcx, r8
    call coupe_publish_sound

    # The first callback can clobber every Win64 volatile register. Re-read
    # the saved simulation pointer and selected index for the slot callback.
    mov rcx, [rsp + 0x98]
    mov rdx, [rsp + 0xa8]
    call paydirt_seat_tick

    movdqu xmm0, [rsp + 0x20]
    movdqu xmm1, [rsp + 0x30]
    movdqu xmm2, [rsp + 0x40]
    movdqu xmm3, [rsp + 0x50]
    movdqu xmm4, [rsp + 0x60]
    movdqu xmm5, [rsp + 0x70]
    add rsp, 0x80
    pop r11
    pop r10
    pop r9
    pop r8
    pop rdx
    pop rcx
    pop rax
    popfq
    mov rdx, qword ptr [r8 + 0x2e48]
    jmp coupe_sound_continue
.section .note.GNU-stack,"",@progbits
