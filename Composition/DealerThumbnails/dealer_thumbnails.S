#include "dealer_thumbnails.h"

.intel_syntax noprefix
.section .train_code,"ax",@progbits
.global dealer_thumbnail_detail_hook, dealer_thumbnail_detail_existing_hook
.global dealer_thumbnail_card_image_hook, dealer_thumbnail_detail_image_hook
.global dealer_thumbnail_extract_hook, dealer_thumbnail_flags_hook
.global dealer_thumbnail_resize
.hidden dealer_thumbnail_mark, dealer_thumbnail_bind, dealer_thumbnail_geometry, dealer_thumbnail_resize

.macro SAVE_VOLATILE
    push rax
    push rcx
    push rdx
    push r8
    push r9
    push r10
    push r11
    sub rsp, 0x80
    movdqu [rsp + 0x20], xmm0
    movdqu [rsp + 0x30], xmm1
    movdqu [rsp + 0x40], xmm2
    movdqu [rsp + 0x50], xmm3
    movdqu [rsp + 0x60], xmm4
    movdqu [rsp + 0x70], xmm5
.endm

.macro RESTORE_VOLATILE
    movdqu xmm0, [rsp + 0x20]
    movdqu xmm1, [rsp + 0x30]
    movdqu xmm2, [rsp + 0x40]
    movdqu xmm3, [rsp + 0x50]
    movdqu xmm4, [rsp + 0x60]
    movdqu xmm5, [rsp + 0x70]
    lea rsp, [rsp + 0x80]
    pop r11
    pop r10
    pop r9
    pop r8
    pop rdx
    pop rcx
    pop rax
.endm

# The details pane has its own image lookup, separate from the card list.
# The vanilla instructions just before this site save both product bytes.
dealer_thumbnail_detail_hook:
    mov r10, [rbp + 0x7b0]
    pushfq
#if DEALER_HOPPER
    cmp al, 0x83
    je .Ldetail_card
#endif
    cmp al, 0x81
    je .Ldetail_card
    cmp al, 1
    je .Ldetail_card
    cmp al, 2
    je .Ldetail_card
    cmp al, 3
    jne .Ldetail_stock
.Ldetail_card:
    SAVE_VOLATILE
    mov rax, [rbp + 0x7a8]
    movzx edx, word ptr [rax + 0x34]
    lea rcx, [rbp + 0x340]
    call dealer_thumbnail_mark
    test eax, eax
    RESTORE_VOLATILE
    jz .Ldetail_stock
    popfq
    # Keep the pending selection in the native UUID reader's own lane.
    lea rcx, [rbp + 0x340]
    jmp dealer_thumbnail_detail_uuid
.Ldetail_stock:
    popfq
    jmp dealer_thumbnail_detail_continue

# Read the exact selected row when the native card ImageNode is complete.
# Its stock handle has already been constructed and remains valid.
dealer_thumbnail_card_image_hook:
    pushfq
    SAVE_VOLATILE
    mov rax, [rbp + 0x390]
    movzx edx, word ptr [rax + 0x34]
    lea rcx, [r13 + 0xf0]
    call dealer_thumbnail_bind
    RESTORE_VOLATILE
    popfq
    mov dword ptr [rbp + 0x604], 2
    jmp dealer_thumbnail_card_image_continue

# Both native image queries reach here with the selected ImageNode in RDX.
# Refresh its tint even when the image handle comparison skips assignment.
dealer_thumbnail_detail_existing_hook:
    pushfq
    SAVE_VOLATILE
    mov rcx, rdx
    mov rax, [rbp + 0x7a8]
    movzx edx, word ptr [rax + 0x34]
    call dealer_thumbnail_bind
    test eax, eax
    jz .Ldetail_resume
    mov rax, [rbp + 0x7c8]
    mov ecx, [rbp + 0x748]
    mov [rax], ecx
.Ldetail_resume:
    RESTORE_VOLATILE
    popfq
    cmp byte ptr [rdx + 0x20], 0
    mov [rbp + 0x780], rdx
    jmp dealer_thumbnail_detail_existing_continue

# Replace the temporary selection UUID immediately after a native update.
dealer_thumbnail_detail_image_hook:
    pushfq
    SAVE_VOLATILE
    mov rcx, rdx
    mov rax, [rbp + 0x7a8]
    movzx edx, word ptr [rax + 0x34]
    call dealer_thumbnail_bind
    RESTORE_VOLATILE
    popfq
    jmp dealer_thumbnail_detail_image_continue

# The stock extractor has filled an ExtractedUiNode and preserved the
# source ImageNode's linear color, layout, transform and clipping rectangle.
dealer_thumbnail_extract_hook:
    pushfq
    cmp dword ptr [rax + r8 + THUMBNAIL_EXTRACTED_COLOR + 4], THUMBNAIL_GREEN
    jne .Lextract_done
    SAVE_VOLATILE
    mov rdx, rcx
    lea rcx, [rax + r8]
    call dealer_thumbnail_geometry
    RESTORE_VOLATILE
.Lextract_done:
    popfq
    inc r10
    mov [rcx + 0x10], r10
    jmp dealer_thumbnail_extract_continue

# Glyphs ordinarily sample the current UI batch texture. The thumbnail
# glyphs use solid vertex colors with the native untextured shader flag.
dealer_thumbnail_flags_hook:
    inc rsi
    push rax
    cmp byte ptr [r13 + THUMBNAIL_ASSET_OFFSET], 1
    jne .Lflags_textured
    movabs rax, 0x0b488825b18b1297
    cmp qword ptr [r13 + THUMBNAIL_ASSET_OFFSET + 1], rax
    jne .Lflags_textured
    movabs rax, 0x77c4beadb487c6bd
    cmp qword ptr [r13 + THUMBNAIL_ASSET_OFFSET + 9], rax
    je .Lflags_done
.Lflags_textured:
    or ebx, 1
.Lflags_done:
    pop rax
    jmp dealer_thumbnail_flags_continue

# ExtractedGlyph has four-byte alignment. The game uses the process heap
# for this alignment, so its ordinary Vec can keep and free these buffers.
dealer_thumbnail_resize:
    test rcx, rcx
    jnz .Lreallocate
    mov r8, rdx
    xor ecx, ecx
    xor edx, edx
    jmp dealer_thumbnail_game_alloc
.Lreallocate:
    sub rsp, 0x38
    mov [rsp + 0x20], rcx
    mov [rsp + 0x28], rdx
    call qword ptr [rip + dealer_thumbnail_process_heap]
    test rax, rax
    jz .Lno_heap
    mov rcx, rax
    xor edx, edx
    mov r8, [rsp + 0x20]
    mov r9, [rsp + 0x28]
    add rsp, 0x38
    jmp qword ptr [rip + dealer_thumbnail_heap_realloc]
.Lno_heap:
    add rsp, 0x38
    ret

.section .note.GNU-stack,"",@progbits
