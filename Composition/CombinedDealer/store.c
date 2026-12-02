#include <stddef.h>
#include <stdint.h>
#define WIN __attribute__((ms_abi,visibility("hidden")))
typedef struct {
    const char *category;
    size_t category_length;
    const char *description;
    size_t description_length;
    int64_t price;
    uint32_t power, fuel, mass;
    uint8_t group, subtype;
    uint16_t options;
} DealerRow;
typedef struct { size_t capacity; const DealerRow **rows; size_t length; } Catalogue;
_Static_assert(sizeof(DealerRow)==0x38 && offsetof(DealerRow,group)==0x34,"dealer ABI");

extern const DealerRow quarry_stock_platform_row __attribute__((visibility("hidden")));
extern WIN void quarry_native_store_reserve(Catalogue *,size_t,size_t,size_t,size_t);
#if HAS_HOPPER
DealerRow quarry_hopper_row __attribute__((visibility("hidden")));
#endif
#if HAS_DUMP
DealerRow quarry_dump_row __attribute__((visibility("hidden")));
#endif
#define TEXT(bytes) bytes,sizeof(bytes)-1

static void setup_row(DealerRow *row, const char *category, size_t category_length,
                      const char *description, size_t description_length, int64_t price, uint8_t subtype)
{
    row->category=category;
    row->category_length=category_length;
    row->description=description;
    row->description_length=description_length;
    row->price=price;
    row->fuel=quarry_stock_platform_row.fuel;
    row->mass=quarry_stock_platform_row.mass;
    row->group=2;
    row->subtype=subtype;
}

static uint8_t ready;
static void initialize(void)
{
    if (__atomic_load_n(&ready,__ATOMIC_ACQUIRE)==2) return;
    uint8_t empty=0;
    if (__atomic_compare_exchange_n(&ready,&empty,1,0,__ATOMIC_ACQ_REL,__ATOMIC_ACQUIRE)) {
        /* Resolve all descriptor strings after image relocation. Only relative
         * references are available inside the appended native payload. */
#if HAS_HOPPER
        setup_row(&quarry_hopper_row,TEXT("BOTTOM DUMP TRAILER"),
                  TEXT("42 m\xc2\xb3 semi trailer with a sliding bottom gate. Use the trailer load control to spread material while driving."),36000,0x83);
#endif
#if HAS_DUMP
        setup_row(&quarry_dump_row,TEXT("SIDE DUMP TRAILER"),
                  TEXT("50 m\xc2\xb3 semi trailer. Set the parking brake before tipping the bed to the left."),34000,0x81);
#endif
        __atomic_store_n(&ready,2,__ATOMIC_RELEASE);
    } else {
        while (__atomic_load_n(&ready,__ATOMIC_ACQUIRE)!=2) __asm__ volatile("pause");
    }
}

WIN const DealerRow *quarry_store_descriptor(unsigned subtype)
{
    initialize();
#if HAS_HOPPER
    if (subtype==0x83) return &quarry_hopper_row;
#endif
#if HAS_DUMP
    if (subtype==0x81) return &quarry_dump_row;
#endif
    return &quarry_stock_platform_row;
}

static void append_missing(Catalogue *catalogue,const DealerRow *row)
{
    for (size_t i=0;i<catalogue->length;++i)
        if (catalogue->rows[i]==row) return;
    if (catalogue->length==catalogue->capacity)
        quarry_native_store_reserve(catalogue,catalogue->length,1,_Alignof(void*),sizeof(void*));
    catalogue->rows[catalogue->length++]=row;
}

WIN size_t quarry_store_append(Catalogue *catalogue)
{
    for (size_t i=0;i<catalogue->length;++i) {
        if (catalogue->rows[i]!=&quarry_stock_platform_row) continue;
        initialize();
#if HAS_HOPPER
        append_missing(catalogue,&quarry_hopper_row);
#endif
#if HAS_DUMP
        append_missing(catalogue,&quarry_dump_row);
#endif
        break;
    }
    return catalogue->length;
}
