.intel_syntax noprefix
.section .train_code,"ax",@progbits
.global coupe_hitch_visuals_stock
.type coupe_hitch_visuals_stock, @function

# The coupe owns the shared render entry. Let Paydirt classify the cabinet
# when the model at that entry belongs to another vehicle.
coupe_hitch_visuals_stock:
    jmp paydirt_hitch_visual
.size coupe_hitch_visuals_stock, . - coupe_hitch_visuals_stock

.section .note.GNU-stack,"",@progbits
