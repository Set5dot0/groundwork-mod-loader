/* A distinct dealer descriptor in the game's existing semi-trailer category. */
#include <stddef.h>
#include <stdint.h>

#include "quarry_capacity.h"

#define WIN __attribute__((ms_abi, visibility("hidden")))

typedef struct {
    const char *class_name;
    size_t class_name_length;
    const char *description;
    size_t description_length;
    int64_t price;
    uint32_t power_kw;
    uint32_t fuel_lph;
    uint32_t mass_kg;
    uint8_t group;
    uint8_t subtype;
    uint16_t options;
} DealerRow;

typedef struct {
    size_t capacity;
    const DealerRow **entries;
    size_t length;
} RowVector;

_Static_assert(sizeof(DealerRow) == 0x38, "native dealer row width");
_Static_assert(offsetof(DealerRow, group) == 0x34, "native dealer product fields");

extern const DealerRow quarry_stock_platform_row __attribute__((visibility("hidden")));
extern void WIN quarry_native_store_reserve(RowVector *, size_t, size_t, size_t, size_t);

DealerRow quarry_store_row __attribute__((visibility("hidden")));
static uint8_t row_state;

WIN const DealerRow *quarry_store_descriptor(void) {
    if (__atomic_load_n(&row_state, __ATOMIC_ACQUIRE) == 2) {
        return &quarry_store_row;
    }
    uint8_t empty = 0;
    if (__atomic_compare_exchange_n(&row_state, &empty, 1, 0, __ATOMIC_ACQ_REL, __ATOMIC_ACQUIRE)) {
        static const char category[] = "SIDE DUMP TRAILER";
        static const char description[] =
            QUARRY_BED_CAPACITY_LABEL " semi trailer. Set the parking brake before tipping the bed to the left.";
        quarry_store_row = (DealerRow){
            .class_name = category,
            .class_name_length = sizeof category - 1,
            .description = description,
            .description_length = sizeof description - 1,
            .price = 34000,
            .fuel_lph = quarry_stock_platform_row.fuel_lph,
            .mass_kg = quarry_stock_platform_row.mass_kg,
            .group = 2,
            .subtype = 0x81,
        };
        __atomic_store_n(&row_state, 2, __ATOMIC_RELEASE);
    } else {
        while (__atomic_load_n(&row_state, __ATOMIC_ACQUIRE) != 2) {
            __asm__ volatile ("pause");
        }
    }
    return &quarry_store_row;
}

size_t WIN quarry_store_append(RowVector *rows) {
    int can_buy_platform = 0;
    for (size_t index = 0; index < rows->length; ++index) {
        if (rows->entries[index] == &quarry_store_row) {
            return rows->length;
        }
        can_buy_platform |= rows->entries[index] == &quarry_stock_platform_row;
    }
    if (!can_buy_platform) {
        return rows->length;
    }
    const DealerRow *row = quarry_store_descriptor();
    if (rows->capacity == rows->length) {
        quarry_native_store_reserve(rows, rows->length, 1, _Alignof(void *), sizeof(void *));
    }
    rows->entries[rows->length++] = row;
    return rows->length;
}
