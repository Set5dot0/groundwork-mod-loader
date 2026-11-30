.intel_syntax noprefix
.section .train_code,"ax",@progbits

# R12 is the current vehicle. R15B holds the native occupied-pickup flag,
# used by additional effects downstream. Preserve it even when stopping the
# owned engine-start voice. The matcher preserves everything except RAX/flags.
.global coupe_pickup_starter_state
coupe_pickup_starter_state:
    test r15b, r15b
    jz .Lnative_start
    push rax
    push rcx
    mov rcx, r12
    call combined_pickup_variant
    test eax, eax
    pop rcx
    pop rax
    jz .Lnative_start
    cmp byte ptr [r14+0x4e7], 0
    je .Lstarter_done
    mov byte ptr [r14+0x4e7], 0
    jmp coupe_native_pickup_start_stop
.Lstarter_done:
    jmp coupe_native_pickup_start_done
.Lnative_start:
    cmp r15b, byte ptr [r14+0x4e7]
    jmp coupe_native_pickup_start_compare

# After native gear transition/eligibility/variation selection, this branch
# distinguishes the pickup cue from heavy and articulated shift cues. Skip
# only its sample and retain the native cooldown and subsequent processing.
.global coupe_pickup_shift_event
coupe_pickup_shift_event:
    cmp r9d, 11
    jne .Lother_shift
    push rax
    push rcx
    mov rcx, r12
    call combined_pickup_variant
    test eax, eax
    pop rcx
    pop rax
    jnz .Lshift_done
    jmp coupe_native_pickup_shift
.Lother_shift:
    jmp coupe_native_other_shift
.Lshift_done:
    jmp coupe_native_shift_done

# The positional event packet will lose its fleet index when the game appends
# it to the pending sound queue. At this point the outer vehicle snapshot
# still has its validated fleet index, and the pending packet carries its own
# source kind. Preserve the native queue for doors, brakes, horns and peers.
.global coupe_filter_positional_powertrain_event
coupe_filter_positional_powertrain_event:
    cmp byte ptr [rbp+0x45f], 11
    jne .Lqueue_event
    cmp byte ptr [rbp+0x600], 1
    jbe .Lcheck_event_source
    cmp byte ptr [rbp+0x600], 5
    jne .Lqueue_event
.Lcheck_event_source:
    push rax
    push rcx
    mov rax, qword ptr [rbp+0x5f8]
    mov rcx, qword ptr [rbp+0x110]
    cmp rcx, qword ptr [rax+0x2e50]
    jae .Lkeep_checked_event
    imul rcx, rcx, 0x620
    add rcx, qword ptr [rax+0x2e48]
    cmp byte ptr [rcx+0x616], 11
    jne .Lkeep_checked_event
    call combined_pickup_variant
    test eax, eax
    jz .Lkeep_checked_event
    pop rcx
    pop rax
    jmp coupe_native_next_positional_event
.Lkeep_checked_event:
    pop rcx
    pop rax
.Lqueue_event:
    mov rsi, qword ptr [rbp+0x358]
    jmp coupe_native_queue_positional_event

.section .note.GNU-stack,"",@progbits
