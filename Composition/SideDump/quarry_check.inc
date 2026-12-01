.macro quarry_matches trailer:req, home=40
    push rcx
    push rax
    lea rcx, [\trailer]
    lea rsp, [rsp - \home]
    call quarry_side_dump_instance
    test eax, eax
    lea rsp, [rsp + \home]
    pop rax
    pop rcx
.endm
