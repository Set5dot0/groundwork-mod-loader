.intel_syntax noprefix
.section .train_code,"ax",@progbits
.global coupe_context_entry_prompt, coupe_overlay_entry_prompt
.hidden coupe_identity_matches
.ifdef ENTRY_PROMPT_PAYDIRT
.hidden paydirt_identity_matches
.endif

# The contextual HUD already has the checked machine record in RDI.
coupe_context_entry_prompt:
    pushfq
    push rax
    push rcx
    mov rcx, rdi
    call .Lselect_format
    pop rcx
    pop rax
    popfq
    jmp coupe_context_entry_resume

# The other HUD path has the simulation and the checked hover index in its
# current frame. Its native name lookup leaves both entries intact.
coupe_overlay_entry_prompt:
    pushfq
    push rax
    push rcx
    mov rax, qword ptr [rbp + 0x1eb8]
    imul rax, rax, 0x620
    mov rcx, qword ptr [rbp + 0x1ea0]
    add rax, qword ptr [rcx + 0x2e50]
    mov rcx, rax
    call .Lselect_format
    pop rcx
    pop rax
    popfq
    jmp coupe_overlay_entry_resume

# Both sites are replacing a LEA into RDX, the Rust format template. The
# native formatter keeps ownership of the resulting string in either case.
.Lselect_format:
    cmp byte ptr [rcx + 0x616], 0x0b
    jne .Lstock
    call coupe_identity_matches
    test eax, eax
    jnz .Llambo
.ifdef ENTRY_PROMPT_PAYDIRT
    call paydirt_identity_matches
    test eax, eax
    jz .Lstock
    lea rdx, [rip + .Lplay_slots_format]
    ret
.else
    jmp .Lstock
.endif
.Llambo:
    lea rdx, [rip + .Llambo_format]
    ret
.Lstock:
    lea rdx, [rip + coupe_stock_entry_format]
    ret

.section .rodata,"a",@progbits
.Llambo_format:
    .byte .Llambo_end - .Llambo_text
.Llambo_text:
    .ascii "Enter Lambo"
.Llambo_end:
    .byte 0
.ifdef ENTRY_PROMPT_PAYDIRT
.Lplay_slots_format:
    .byte .Lplay_slots_end - .Lplay_slots
.Lplay_slots:
    .ascii "Play Slots"
.Lplay_slots_end:
    .byte 0

.endif

.section .note.GNU-stack,"",@progbits
