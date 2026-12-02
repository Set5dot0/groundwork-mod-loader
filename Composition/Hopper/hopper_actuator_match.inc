    # This native branch guarantees exactly 23 name bytes.
    movabs rax, 0x425f726570706f48     # Hopper_B
    cmp qword ptr [rcx], rax
    jne .Lordinary_part
    movabs rax, 0x6c535f6d6f74746f     # ottom_Sl
    cmp qword ptr [rcx+8], rax
    jne .Lordinary_part
    cmp dword ptr [rcx+16], 0x47656469   # ideG
    jne .Lordinary_part
    cmp word ptr [rcx+20], 0x7461        # at
    jne .Lordinary_part
    cmp byte ptr [rcx+22], 'e'
    jne .Lordinary_part
    mov eax, 8
