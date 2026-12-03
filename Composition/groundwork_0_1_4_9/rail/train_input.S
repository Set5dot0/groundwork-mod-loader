.intel_syntax noprefix
.section .train_code,"ax",@progbits
.global train_input_context, train_input_capture_gate, train_seated_after_look, train_seated_special_walk
.global train_stock_vehicle_commit
.global train_local_job_prepare,train_local_job_begin
.global train_footstep_gain
.hidden train_input_use_vehicle_context, train_native_input_capture
.hidden train_ride_is_owner,train_ride_stock_vehicle,train_ride_async_prepare,train_ride_async_begin
.hidden train_ride_is_presentation_owner
.hidden train_has_rider

.macro save_input extra
    pushfq
    push rax
    push rcx
    push rdx
    push rdi
    push rsi
    push r8
    push r9
    push r10
    push r11
    sub rsp, \extra
    .irp i,0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15
    movdqu [rsp + \i * 16], xmm\i
    .endr
.endm
.macro restore_input extra
    .irp i,0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15
    movdqu xmm\i, [rsp + \i * 16]
    .endr
    add rsp, \extra
    pop r11
    pop r10
    pop r9
    pop r8
    pop rsi
    pop rdi
    pop rdx
    pop rcx
    pop rax
    popfq
.endm

# Native input producer: R12=simulation; AL/R9B/R10B carry vehicle, foot and conveyor controls.
# Change producer-local classification only for this exact active rider owner.
# Native world on-foot, selected vehicle and mode fields are never written.
train_input_context:
    save_input 256
    mov rdi, r12
    call train_input_use_vehicle_context
    test eax, eax
    je .Lcontext_native
    mov byte ptr [rbp + 0x2a25], 0  # local onFoot=false
    mov byte ptr [rbp + 0x2a20], 11 # generic road vehicle/OldPickup bindings
    mov byte ptr [rsp + 272], 0     # saved R9B: onFoot=false
    mov byte ptr [rsp + 320], 11    # saved AL: generic road vehicle
    mov byte ptr [rsp + 264], 0     # saved R10B: conveyor=false
.Lcontext_native:
    restore_input 256
    mov byte ptr [rbp + 0x2a1f], r10b
    jmp train_input_context_return

# The stock simulation has committed entry into a selected stock vehicle.
train_stock_vehicle_commit:
    mov byte ptr [rsi+0x100c],0
    save_input 256
    mov rdi,rsi
    call train_ride_stock_vehicle
    restore_input 256
    jmp train_stock_vehicle_commit_return

# The task constructor copied the Simulation into this job's storage.
train_local_job_prepare:
    mov [r12+0x30],rbx
    save_input 256
    lea rdi,[rbx+0x10]
    call train_ride_async_prepare
    restore_input 256
    jmp train_local_job_prepare_return

# The worker receives that copy before handing it to either stock tick path.
train_local_job_begin:
    mov rsi,[rbp+0x2add8]
    save_input 256
    mov rdi,rsi
    call train_ride_async_begin
    restore_input 256
    jmp train_local_job_begin_return

# Call this from train_collision_begin BEFORE train_contact_begin.
# The existing native entry has RCX=simulation and RDX=InputFrame. This helper
# preserves all caller-live state; its own entry stack is 8 bytes off alignment.
train_input_capture_gate:
    save_input 264
    mov rdi, rcx
    mov rsi, rdx
    call train_native_input_capture
    restore_input 264
    ret

# The stock routine just wrote pitch after updating both look axes. A railway
# driver still uses native look, but pedestrian velocity, gravity and obstacle
# resolution must never move them out of the cab. The shared exit hook places
# the driver at the current seat and handles the one physical E edge.
train_seated_after_look:
    movss [rax + 0x1004], xmm1
    save_input 256
    mov rdi, rax
    call train_ride_is_owner
    test eax, eax
    jnz .Lseated_after_look
    restore_input 256
    jmp train_seated_after_look_return
.Lseated_after_look:
    restore_input 256
    jmp train_collision_end

# Before native special walking can tail-call out of the shared epilogue.
# An ordinary stock walking mode keeps its original path and flags.
train_seated_special_walk:
    save_input 256
    cmp byte ptr [rcx + 0x691c], 0
    je .Lnative_special_walk
    mov rdi, rcx
    call train_ride_is_owner
    test eax, eax
    jnz .Lseated_after_look
.Lnative_special_walk:
    restore_input 256
    jne train_normal_walk
    jmp train_seated_special_walk_return

# The local worker renderer has already estimated gait from world-space motion
# and is about to read walking actions as a second source. In a locomotive cab,
# neither the engine's motion nor W/S should drive the worker's legs.
.global train_worker_locomotion
train_worker_locomotion:
    save_input 256
    mov rdi, r14
    call train_ride_is_presentation_owner
    test eax, eax
    jnz .Lworker_idle
    restore_input 256
    mov rax, [r15 + 0x10c8]
    jmp train_worker_locomotion_return
.Lworker_idle:
    # Skipping input alone leaves the native pose's prior stride and
    # turn blend alive. Clear the bound local worker gait component before
    # the stock idle path samples it and captures the current heading.
    mov rax, [rbp + 0xab8]
    mov rax, [rax]
    mov dword ptr [rax + 0x08], 0
    mov qword ptr [rax + 0x20], 0
    mov qword ptr [rax + 0x28], 0
    mov dword ptr [rax + 0x30], 0
    restore_input 256
    xorps xmm11, xmm11
    xorps xmm13, xmm13
    movss xmm12, [rip + train_worker_locomotion_unit]
    movss xmm15, [rip + train_worker_locomotion_floor]
    jmp train_worker_locomotion_idle

# The local gameplay mixer uses kinds 0..9 for walking and running loops.
# Zero the blended gain before the stock sink receives it so an already
# playing footstep stops on boarding. Keep the stock game audio mixer and
# the separate RailwaySound helper active. Kind 17 is Windy Pines. Reduce
# its output only after saving native state so the gain never compounds.
train_footstep_gain:
    pushfq
    cmp dword ptr [rip + train_has_rider], 0
    je .Lnative_footstep_gain
    cmp byte ptr [r10 + 4], 9
    jbe .Lmute_footsteps
    cmp byte ptr [r10 + 4], 17
    jne .Lnative_footstep_gain
    test rsi, rsi
    je .Lnative_footstep_gain
    popfq
    mov eax, [rbp + 0x67c]
    mov [r9], eax
    movss [r10], xmm9
    mulss xmm9, [rip + .Lcab_wind_gain]
    # Resume after the two native tick and gain stores reproduced above.
    jmp train_footstep_gain_return + 8
.Lmute_footsteps:
    xorps xmm9, xmm9
.Lnative_footstep_gain:
    popfq
    mov eax, [rbp + 0x67c]
    jmp train_footstep_gain_return

.p2align 2
.Lcab_wind_gain:
    .float 0.55

.section .note.GNU-stack,"",@progbits
