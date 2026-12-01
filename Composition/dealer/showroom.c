#include <stddef.h>
#include <stdint.h>

#define WIN __attribute__((ms_abi))
#define PRIVATE __attribute__((visibility("hidden")))

enum {
    COUPE_SUBTYPE = 2,
    PAYDIRT_SUBTYPE = 3
};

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
} StoreRow;

typedef struct {
    size_t capacity;
    const StoreRow **items;
    size_t length;
} RowVector;

_Static_assert(sizeof(StoreRow) == 0x38, "native descriptor stride");
_Static_assert(offsetof(StoreRow, price) == 0x20, "native dealer price");
_Static_assert(offsetof(StoreRow, group) == 0x34, "native group");
_Static_assert(offsetof(StoreRow, subtype) == 0x35, "native subtype");

extern void WIN PRIVATE coupe_showroom_reserve(RowVector *vector, size_t length,
                                               size_t additional, size_t alignment, size_t width);

PRIVATE StoreRow coupe_showroom_row;
PRIVATE StoreRow paydirt_showroom_row;
static uint8_t configured;

static void setup_rows(void)
{
    if (__atomic_load_n(&configured, __ATOMIC_ACQUIRE) == 2)
        return;

    uint8_t expected = 0;
    if (__atomic_compare_exchange_n(&configured, &expected, 1, 0,
                                     __ATOMIC_ACQ_REL, __ATOMIC_ACQUIRE)) {
        static const char coupe_category[] = "ROAD COUPE";
        static const char coupe_description[] =
            "Two-seat V10 road coupe with a tuned road suspension. Delivered to an open equipment bay.";
        static const char paydirt_category[] = "SLOT MACHINE";
        static const char paydirt_description[] =
            "Three-reel cabinet. Delivered to a free equipment bay. Walk up and press Enter Machine to play.";

        coupe_showroom_row = (StoreRow) {
            .class_name = coupe_category,
            .class_name_length = sizeof(coupe_category) - 1,
            .description = coupe_description,
            .description_length = sizeof(coupe_description) - 1,
            .price = 1000000,
            .power_kw = 412,
            .mass_kg = 1950,
            .subtype = COUPE_SUBTYPE,
        };
        paydirt_showroom_row = (StoreRow) {
            .class_name = paydirt_category,
            .class_name_length = sizeof(paydirt_category) - 1,
            .description = paydirt_description,
            .description_length = sizeof(paydirt_description) - 1,
            .price = 1000,
            .mass_kg = 120,
            .subtype = PAYDIRT_SUBTYPE,
        };
        __atomic_store_n(&configured, 2, __ATOMIC_RELEASE);
        return;
    }

    while (__atomic_load_n(&configured, __ATOMIC_ACQUIRE) != 2)
        __asm__ volatile ("pause");
}

PRIVATE const StoreRow *WIN shared_showroom_descriptor(uint8_t group, uint8_t subtype)
{
    if (group != 0 || (subtype != COUPE_SUBTYPE && subtype != PAYDIRT_SUBTYPE))
        return NULL;
    setup_rows();
    return subtype == COUPE_SUBTYPE ? &coupe_showroom_row : &paydirt_showroom_row;
}

static void append_row(RowVector *vector, const StoreRow *row)
{
    for (size_t i = 0; i < vector->length; ++i)
        if (vector->items[i] == row)
            return;

    if (vector->length == vector->capacity)
        coupe_showroom_reserve(vector, vector->length, 1, _Alignof(void *), sizeof(void *));
    vector->items[vector->length++] = row;
}

size_t WIN PRIVATE shared_showroom_append(RowVector *vector)
{
    setup_rows();
    append_row(vector, &coupe_showroom_row);
    append_row(vector, &paydirt_showroom_row);
    return vector->length;
}
