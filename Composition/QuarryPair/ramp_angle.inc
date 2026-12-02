quarry_ramp_angle:
    pushfq
    push rax
    push rcx
    mov rcx,rsi
    sub rsp,40
    call quarry_trailer_kind
    add rsp,40
    cmp eax,1
    je .Lhopper_level
    cmp eax,2
    jne .Lstock_ramp_angle
    mulss xmm6,dword ptr [rip+quarry_tub_total_radians]
    jmp .Langle_ready
.Lhopper_level:
    xorps xmm6,xmm6
    jmp .Langle_ready
.Lstock_ramp_angle:
    mulss xmm6,dword ptr [rip+quarry_native_platform_ramp_angle]
.Langle_ready:
    pop rcx
    pop rax
    popfq
    jmp quarry_ramp_angle_return
