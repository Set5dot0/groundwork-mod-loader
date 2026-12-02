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

# Native trailer speed is projected along its heading, then divided by the
# wheel radius before the six independent wheel angles are integrated.
# Both simulation paths run this operation once per trailer per step.
.global quarry_wheel_roll, quarry_wheel_roll_inline
quarry_wheel_roll:
    pushfq
    quarry_matches r15
    jz .Lstock_wheel_roll
    divss xmm6, dword ptr [rip + .Lwheel_radius]
    jmp .Lwheel_roll_ready
.Lstock_wheel_roll:
    divss xmm6, dword ptr [rbx + 0x74]
.Lwheel_roll_ready:
    popfq
    jmp quarry_wheel_roll_return

quarry_wheel_roll_inline:
    pushfq
    quarry_matches rdi
    jz .Lstock_wheel_roll_inline
    divss xmm9, dword ptr [rip + .Lwheel_radius]
    jmp .Lwheel_roll_inline_ready
.Lstock_wheel_roll_inline:
    divss xmm9, dword ptr [rax + 0x74]
.Lwheel_roll_inline_ready:
    popfq
    jmp quarry_wheel_roll_inline_return

# The terrain/interpolation correction compares the same point on two body
# transforms. Sample the actual hub height on pitched or rolling Quarry rigs.
.global quarry_render_wheel_radius
quarry_render_wheel_radius:
    pushfq
    push r11
    mov r11, qword ptr [rdx]
    quarry_matches r11, 32
    pop r11
    jz .Lstock_render_radius
    movss xmm10, dword ptr [rip + .Lwheel_radius]
    jmp .Lrender_radius_ready
.Lstock_render_radius:
    movss xmm10, dword ptr [rax + 0x74]
.Lrender_radius_ready:
    popfq
    jmp quarry_render_wheel_radius_return

.section .rodata,"a",@progbits
.p2align 2
.Lwheel_radius:
    .float 0.510
.Lquarry_model:
    .ascii "models/quarry-side-dump.glb"
.Lquarry_model_end:

.section .note.GNU-stack,"",@progbits
