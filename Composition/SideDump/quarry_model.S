.intel_syntax noprefix
#include "quarry_check.inc"

.section .text,"ax",@progbits
.global quarry_model_spawn_sync, quarry_model_spawn_load
.global quarry_model_capture_scope, quarry_model_select_path
.global quarry_ramp_angle

# These are the two native trailer scene-spawn callers. R9B is the native
# kind, and bit 8 carries the Quarry identity into the shared callee.
quarry_model_spawn_sync:
    quarry_matches rsi
    jz .Lspawn_sync
    or r9d, 0x100
.Lspawn_sync:
    jmp quarry_native_trailer_spawn

quarry_model_spawn_load:
    quarry_matches "rdi - 0x238"
    jz .Lspawn_load
    or r9d, 0x100
.Lspawn_load:
    jmp quarry_native_trailer_spawn

quarry_model_capture_scope:
    mov byte ptr [rbp + 0x16d], r9b
    pushfq
    bt r9d, 8
    setc byte ptr [rbp + 0x16c]
    popfq
    jmp quarry_model_capture_scope_return

quarry_model_select_path:
    pushfq
    cmp byte ptr [rbp + 0x16c], 1
    jne .Lstock_path
    lea r8, [rip + .Lquarry_model]
    mov r9d, .Lquarry_model_end - .Lquarry_model
    jmp .Lpath_ready
.Lstock_path:
    lea rax, [rip + quarry_native_trailer_paths_len]
    mov r9, qword ptr [r12 + rax]
    lea rax, [rip + quarry_native_trailer_paths]
    mov r8, qword ptr [r12 + rax]
.Lpath_ready:
    popfq
    jmp quarry_model_select_path_return

quarry_ramp_angle:
    pushfq
    quarry_matches rsi
    jz .Lstock_ramp_angle
    mulss xmm6, dword ptr [rip + quarry_tub_total_radians]
    jmp .Langle_ready
.Lstock_ramp_angle:
    mulss xmm6, dword ptr [rip + quarry_native_platform_ramp_angle]
.Langle_ready:
    popfq
    jmp quarry_ramp_angle_return

.section .rodata,"a",@progbits
.Lquarry_model:
    .ascii "models/quarry-side-dump.glb"
.Lquarry_model_end:

.section .note.GNU-stack,"",@progbits
