.intel_syntax noprefix

.section .train_code,"ax",@progbits
.global coupe_vehicle_light_cache_key
.type coupe_vehicle_light_cache_key, @function

# RCX is the cache record, RDX is the world, and R8 is the machine index.
# Give the coupe its own cache key while retaining the native type and scale.
# The lamp profile itself is still selected by PU-44 kind.
coupe_vehicle_light_cache_key:
    cmp r8, qword ptr [rdx + 0x2e58]
    jae .Lstock_cache_key
    imul rax, r8, 0x620
    add rax, qword ptr [rdx + 0x2e50]
    cmp byte ptr [rax + 0x616], 0x0b
    jne .Lstock_cache_key
    push rcx
    mov rcx, rax
    sub rsp, 0x20
    call coupe_identity_matches
    add rsp, 0x20
    pop rcx
    test eax, eax
    je .Lstock_cache_key
    lea rax, [rip + .Lcoupe_cache_key]
    mov qword ptr [rcx], rax
    mov qword ptr [rcx + 8], .Lcoupe_cache_key_end - .Lcoupe_cache_key
    mov dword ptr [rcx + 0x10], 0x3f800000
    ret
.Lstock_cache_key:
    jmp coupe_vehicle_light_cache_key_native
.size coupe_vehicle_light_cache_key, . - coupe_vehicle_light_cache_key

.global coupe_vehicle_light_layout
.type coupe_vehicle_light_layout, @function

# The native renderer has copied one 48-byte light into this frame. Change
# its local position before the renderer derives both the transform and
# cached descriptor. The shared PU-44 profile is read-only here.
coupe_vehicle_light_layout:
    pushfq
    cmp dil, 0x0b
    jne .Lresume
    cmp byte ptr [rbp + 0x54c], 0 # Chassis mount
    jne .Lresume

    push rax
    push rcx
    push rdx
    mov rcx, qword ptr [rbp + 0x730]
    mov rax, qword ptr [rbp + 0x850]
    cmp rax, qword ptr [rcx + 0x2e58]
    jae .Lrestore
    imul rax, rax, 0x620
    add rax, qword ptr [rcx + 0x2e50]
    cmp byte ptr [rax + 0x616], 0x0b
    jne .Lrestore
    mov rcx, rax
    sub rsp, 0x20
    call coupe_identity_matches
    add rsp, 0x20
    test eax, eax
    je .Lrestore

    mov eax, dword ptr [rbp + 0x530]
    mov ecx, eax
    and ecx, 0x7fffffff
    je .Lrestore
    cmp ecx, 0x7f800000
    jae .Lrestore
    test eax, eax
    jg .Lfront
    cmp byte ptr [rbp + 0x54d], 2 # RearLight
    jne .Lrestore
    lea rcx, [rip + .Lrear]
    mov edx, dword ptr [rbp + 0x528]
    test edx, 0x7fffffff
    jne .Lside
    lea rcx, [rip + .Lcenter_brake]
    xor edx, edx
    jmp .Lposition
.Lfront:
    cmp byte ptr [rbp + 0x54d], 0 # Headlight
    jne .Lrestore
    lea rcx, [rip + .Lheadlamp]
    mov edx, dword ptr [rbp + 0x528]
    test edx, 0x7fffffff
    je .Lrestore
.Lside:
    mov eax, edx
    and eax, 0x7fffffff
    cmp eax, 0x7f800000
    jae .Lrestore
    and edx, 0x80000000
.Lposition:
    mov eax, dword ptr [rcx]
    or eax, edx
    mov dword ptr [rbp + 0x528], eax
    mov rax, qword ptr [rcx + 4]
    mov qword ptr [rbp + 0x52c], rax
.Lrestore:
    pop rdx
    pop rcx
    pop rax
.Lresume:
    popfq
    movsd xmm6, qword ptr [rbp + 0x528]
    movss xmm13, dword ptr [rbp + 0x530]
    jmp coupe_vehicle_light_layout_continue
.size coupe_vehicle_light_layout, . - coupe_vehicle_light_layout

.section .rodata.coupe_lights,"a",@progbits
.Lcoupe_cache_key:
    .ascii "models/map/quarry/orange-road-coupe-pu44.glb"
.Lcoupe_cache_key_end:

.p2align 2
# Local metre coordinates just outside the measured GLB lens faces.
.Lheadlamp:     .float 0.75160, 0.63112,  1.872
.Lrear:         .float 0.60992, 0.78773, -1.862
.Lcenter_brake: .float 0.00000, 0.89848, -1.905

.section .note.GNU-stack,"",@progbits
