# Keep the native trailer kind in R9B and carry its custom saved product in
# bits 8-9. The upper bits are internal to our two spawn wrappers.
.macro mark_quarry record
    push rax
    push rcx
    lea rcx,[\record]
    sub rsp,40
    call quarry_trailer_kind
    add rsp,40
    shl eax,8
    and r9d,0xff
    or r9d,eax
    pop rcx
    pop rax
    jmp quarry_native_trailer_spawn
.endm
quarry_model_spawn_sync:
    mark_quarry rsi
quarry_model_spawn_load:
    mark_quarry "rdi-0x238"

quarry_model_capture_scope:
    mov byte ptr [rbp+0x16d],r9b
    pushfq
    push rax
    mov eax,r9d
    shr eax,8
    and eax,3
    mov byte ptr [rbp+0x16c],al
    pop rax
    popfq
    jmp quarry_model_capture_scope_return

quarry_model_select_path:
    pushfq
    cmp byte ptr [rbp+0x16c],1
    jne .Ltry_side_model
    lea r8,[rip+.Lhopper_model]
    mov r9d,.Lhopper_end-.Lhopper_model
    jmp .Lpath_ready
.Ltry_side_model:
    cmp byte ptr [rbp+0x16c],2
    jne .Lstock_path
    lea r8,[rip+.Lquarry_model]
    mov r9d,.Lquarry_model_end-.Lquarry_model
    jmp .Lpath_ready
