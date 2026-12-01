.intel_syntax noprefix
.section .text,"ax",@progbits

# The presentation component's native kind remains Platform Trailer (1).
# Mark only the independently purchased Quarry at the trailer scene spawn.
.global quarry_light_presentation
quarry_light_presentation:
    pushfq
#ifdef QUARRY_WITH_TANKER
    cmp BYTE PTR [rbp + 0x16c], 2
#else
    cmp BYTE PTR [rbp + 0x16c], 1
#endif
    jne .Lpresentation_stock
    cmp bl, 1
    jne .Lpresentation_stock
    mov BYTE PTR [rbp + 0xe0], bl
    mov DWORD PTR [rbp + 0xe4], OFFSET FLAT:.Lquarry_light_tag
    popfq
    jmp quarry_light_presentation_continue
.Lpresentation_stock:
    popfq
#ifdef QUARRY_WITH_TANKER
    jmp rsg_render_light_presentation
#else
    mov BYTE PTR [rbp + 0xe0], bl
    mov DWORD PTR [rbp + 0xe4], 0
    jmp quarry_light_presentation_continue
#endif

.macro is_quarry component, fallback
    cmp BYTE PTR [\component + 0x10], 1
    jne \fallback
    cmp DWORD PTR [\component + 0x14], OFFSET FLAT:.Lquarry_light_tag
    jne \fallback
.endm

.global quarry_light_update_key
quarry_light_update_key:
    pushfq
    is_quarry rdx, .Lupdate_stock
    mov r12d, .Lquarry_key_end - .Lquarry_key
    lea rax, [rip + .Lquarry_key]
    lea rcx, [rip + quarry_stock_light_keys]
    popfq
    jmp quarry_light_update_ready
.Lupdate_stock:
    popfq
#ifdef QUARRY_WITH_TANKER
    jmp rsg_render_light_update_key
#else
    lea rcx, [rip + quarry_stock_light_lengths]
    jmp quarry_light_update_continue
#endif

.global quarry_light_create_key
quarry_light_create_key:
    pushfq
    mov rdx, QWORD PTR [rbp + 0xf8]
    is_quarry rdx, .Lcreate_stock
    mov r14d, .Lquarry_key_end - .Lquarry_key
    lea rsi, [rip + .Lquarry_key]
    lea rdx, [rip + quarry_stock_light_keys]
    popfq
    jmp quarry_light_create_ready
.Lcreate_stock:
    popfq
#ifdef QUARRY_WITH_TANKER
    jmp rsg_render_light_create_key
#else
    lea rdx, [rip + quarry_stock_light_lengths]
    jmp quarry_light_create_continue
#endif

.global quarry_light_name_key
quarry_light_name_key:
    pushfq
    push rdx
    mov rdx, QWORD PTR [rbp + 0xf8]
    is_quarry rdx, .Lname_stock
    lea rcx, [rip + .Lquarry_key]
    mov eax, .Lquarry_key_end - .Lquarry_key
    pop rdx
    lea rdx, [rip + quarry_stock_light_lengths]
    popfq
    jmp quarry_light_name_ready
.Lname_stock:
    pop rdx
    popfq
#ifdef QUARRY_WITH_TANKER
    jmp rsg_render_light_name_key
#else
    lea rcx, [rip + quarry_stock_light_keys]
    jmp quarry_light_name_continue
#endif

.global quarry_light_map
quarry_light_map:
#ifdef QUARRY_WITH_TANKER
    # In the combined profile, the Ready-Set-Gas hook stages its full lamp
    # map first and returns through the extension below.
    jmp rsg_render_lamp_map
.global quarry_extend_tanker_lamp_map
quarry_extend_tanker_lamp_map:
#endif
    pushfq
    cmp BYTE PTR [rip + .Llamp_map_ready], 1
    je .Lpublish_map
    lock bts DWORD PTR [rip + .Llamp_map_lock], 0
    jc .Lwait_for_map
    push rdi
    push rsi
    push rcx
    cld
    lea rdi, [rip + .Llamp_map]
#ifdef QUARRY_WITH_TANKER
    mov rsi, QWORD PTR [rbp + 0x18]
    mov rcx, QWORD PTR [rbp + 0x20]
    sub rcx, 3
#else
    lea rsi, [rip + quarry_stock_light_map]
    mov ecx, OFFSET FLAT:.Lstock_prefix_length
#endif
    rep movsb
    lea rsi, [rip + .Llamp_tail]
    mov ecx, .Llamp_tail_end - .Llamp_tail
    rep movsb
    lea rsi, [rip + .Llamp_map]
    sub rdi, rsi
    mov QWORD PTR [rip + .Llamp_map_length], rdi
    mov BYTE PTR [rip + .Llamp_map_ready], 1
    pop rcx
    pop rsi
    pop rdi
    jmp .Lpublish_map
.Lwait_for_map:
    pause
    cmp BYTE PTR [rip + .Llamp_map_ready], 1
    jne .Lwait_for_map
.Lpublish_map:
    lea rax, [rip + .Llamp_map]
    mov QWORD PTR [rbp + 0x18], rax
    mov QWORD PTR [rbp + 0x38], rax
    mov rax, QWORD PTR [rip + .Llamp_map_length]
    mov QWORD PTR [rbp + 0x20], rax
    mov QWORD PTR [rbp + 0x40], rax
    mov QWORD PTR [rbp + 0x30], 0
    lea rax, [rip + .Llamp_map]
    popfq
    jmp quarry_light_map_continue

.section .rodata,"a",@progbits
.Lquarry_key:
    .ascii "quarry-side-dump.glb"
.Lquarry_key_end:
.Llamp_tail:
    .ascii ",\n  \"quarry-side-dump.glb\": [\n"
    .ascii "    {\"kind\":\"TailBrake\",\"position\":[-1.04,1.08,-5.4],\"yaw_degrees\":180,\"mount\":\"Body\",\"surface\":\"Red3_surface\"},\n"
    .ascii "    {\"kind\":\"TailBrake\",\"position\":[1.04,1.08,-5.4],\"yaw_degrees\":180,\"mount\":\"Body\",\"surface\":\"Red3_surface\"},\n"
.macro quarry_marker x,z,yaw,comma
    .ascii "    {\"kind\":\"SideMarker\",\"position\":[\x,1.429,\z],\"yaw_degrees\":\yaw,\"mount\":\"Body\",\"size\":[0.146,0.076]}\comma\n"
.endm
    quarry_marker -1.246, 3.20, -90, ","
    quarry_marker -1.246, 0.50, -90, ","
    quarry_marker -1.246, -2.04, -90, ","
    quarry_marker -1.246, -4.72, -90, ","
    quarry_marker 1.246, 3.20, 90, ","
    quarry_marker 1.246, 0.50, 90, ","
    quarry_marker 1.246, -2.04, 90, ","
    quarry_marker 1.246, -4.72, 90, ""
    .ascii "  ]\n}\n"
.Llamp_tail_end:

.set .Lquarry_light_tag, 0x514c4d50
.set .Lstock_prefix_length, 0x280a

.section .data,"aw",@progbits
.p2align 3
.Llamp_map_length:
    .quad 0
.Llamp_map_lock:
    .long 0
.Llamp_map_ready:
    .byte 0
.Llamp_map:
    .zero .Lstock_prefix_length + 4096

.section .note.GNU-stack,"",@progbits
