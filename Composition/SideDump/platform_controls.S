.intel_syntax noprefix

.section .text,"ax",@progbits
.global quarry_platform_paid_default, quarry_platform_world_default, quarry_platform_reset_default
.global quarry_platform_snap_default, quarry_platform_step_attach, quarry_platform_inline_step_attach
.global quarry_platform_g_attach, quarry_platform_restore_default
.global quarry_platform_action_select, quarry_platform_action_gate

# Trailer kind 1 uses the raised stock ramp endpoint as the closed tub.
# Preserve the native mode when creating or resetting a parked trailer.
quarry_platform_paid_default:
    mov qword ptr [rbp + 0x2684], 0
    pushfq
    cmp bl, 1
    jne .Lpaid_continue
    mov dword ptr [rbp + 0x2684], 0x3f800000
.Lpaid_continue:
    popfq
    jmp quarry_platform_paid_default_return

quarry_platform_world_default:
    mov dword ptr [rbp + 0x188], 0
    pushfq
    cmp bl, 1
    jne .Lworld_continue
    mov dword ptr [rbp + 0x184], 0x3f800000
.Lworld_continue:
    popfq
    jmp quarry_platform_world_default_return

quarry_platform_reset_default:
    movups xmmword ptr [rsi + 0x1e4], xmm10
    pushfq
    cmp r15b, 1
    jne .Lreset_continue
    mov dword ptr [rsi + 0x1e4], 0x3f800000
.Lreset_continue:
    popfq
    jmp quarry_platform_reset_default_return

quarry_platform_snap_default:
    mov byte ptr [rsi + rdi + 0x232], 2
    mov dword ptr [rsi + rdi + 0x1e4], 0
    pushfq
    cmp byte ptr [rsi + rdi + 0x230], 1
    jne .Lsnap_continue
    mov dword ptr [rsi + rdi + 0x1e4], 0x3f800000
.Lsnap_continue:
    popfq
    jmp quarry_platform_snap_default_return

quarry_platform_step_attach:
    mov byte ptr [rsi + 0x232], 2
    pushfq
    cmp byte ptr [rsi + 0x230], 1
    jne .Lattach_continue
    mov dword ptr [rsi + 0x1e4], 0x3f800000
.Lattach_continue:
    popfq
    jmp quarry_platform_step_attach_return

quarry_platform_inline_step_attach:
    mov byte ptr [rdi + 0x232], 2
    pushfq
    cmp byte ptr [rdi + 0x230], 1
    jne .Linline_attach_continue
    mov dword ptr [rdi + 0x1e4], 0x3f800000
.Linline_attach_continue:
    popfq
    jmp quarry_platform_inline_step_attach_return

quarry_platform_g_attach:
    mov byte ptr [rdi + 0x232], cl
    pushfq
    cmp byte ptr [rdi + 0x230], 1
    jne .Lg_continue
    mov dword ptr [rdi + 0x1e4], 0x3f800000
.Lg_continue:
    popfq
    jmp quarry_platform_g_attach_return

quarry_platform_restore_default:
    movlps qword ptr [r13 + 0x1e4], xmm1
    pushfq
    cmp byte ptr [r13 + 0x230], 1
    jne .Lrestore_continue
    cmp byte ptr [r13 + 0x232], 0
    jne .Lrestore_continue
    mov dword ptr [r13 + 0x1e4], 0x3f800000
.Lrestore_continue:
    popfq
    jmp quarry_platform_restore_default_return

# Expose an immediately coupled, already-closed platform as stage 4 only
# to the load-control state machine. The persisted G/hitch state remains 2.
quarry_platform_action_select:
    pushfq
    cmp byte ptr [rax + rcx + 0x232], 2
    jne .Lselect_native
    cmp byte ptr [rax + rcx + 0x230], 1
    jne .Lselect_native
    cmp dword ptr [rax + rcx + 0x1e4], 0x3f800000
    jne .Lselect_native
    mov eax, 4
    jmp .Lselect_continue
.Lselect_native:
    movzx eax, byte ptr [rax + rcx + 0x232]
.Lselect_continue:
    popfq
    jmp quarry_platform_action_select_return

quarry_platform_action_gate:
    movzx eax, byte ptr [rsi + r14 + 0x232]
    pushfq
    cmp al, 2
    jne .Lgate_continue
    cmp byte ptr [rsi + r14 + 0x230], 1
    jne .Lgate_continue
    cmp dword ptr [rsi + r14 + 0x1e4], 0x3f800000
    jne .Lgate_continue
    mov eax, 4
.Lgate_continue:
    popfq
    jmp quarry_platform_action_gate_return

.section .note.GNU-stack,"",@progbits
