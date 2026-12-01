#include <stddef.h>
#include <stdint.h>

#define WIN __attribute__((ms_abi))
#define INTERNAL __attribute__((visibility("hidden")))

typedef struct {
    size_t capacity;
    const char *bytes;
    size_t length;
} NativeString;

typedef struct {
    unsigned char header[0x40];
    NativeString stable_id;
    unsigned char tail[0x238 - 0x58];
} Trailer;

typedef struct {
    size_t capacity;
    const Trailer *trailer;
    size_t length;
} TrailerVec;

typedef struct {
    const void *root;
    size_t depth;
    size_t length;
} NativeSet;

typedef struct {
    const char *bytes;
    size_t length;
} NativeStrSlice;

typedef struct {
    const void *value;
    const void *formatter;
} NativeFormatArg;

_Static_assert(sizeof(Trailer) == 0x238, "trailer size");
_Static_assert(offsetof(Trailer, stable_id) == 0x40, "trailer ID offset");

extern WIN INTERNAL const void *quarry_purchase_native_set_find(const void *root, size_t depth,
                                                                const char *bytes, size_t length);
extern WIN INTERNAL void quarry_purchase_native_format(NativeString *out, const void *format,
                                                       const NativeFormatArg *args);
extern INTERNAL const unsigned char quarry_purchase_trailer_format[];
extern INTERNAL const unsigned char quarry_purchase_fmt_str[];
extern INTERNAL const unsigned char quarry_purchase_fmt_ordinal[];

static const char id_prefix[] = "runtime-quarry-side-dump-";
static const char id_kind[] = "quarry-side-dump";

static size_t candidate_id(char *id, size_t ordinal)
{
    char reversed[20];
    size_t digits = 0;
    do {
        reversed[digits++] = (char)('0' + ordinal % 10);
        ordinal /= 10;
    } while (ordinal);

    size_t offset = sizeof(id_prefix) - 1;
    for (size_t i = 0; i < offset; ++i)
        id[i] = id_prefix[i];
    while (digits)
        id[offset++] = reversed[--digits];
    return offset;
}

static int in_fleet(const TrailerVec *fleet, const char *id, size_t length)
{
    for (size_t index = 0; index < fleet->length; ++index) {
        const NativeString *existing = &fleet->trailer[index].stable_id;
        if (existing->length != length)
            continue;
        size_t offset = 0;
        while (offset < length && existing->bytes[offset] == id[offset])
            ++offset;
        if (offset == length)
            return 1;
    }
    return 0;
}

WIN INTERNAL void quarry_purchase_generate_id(NativeString *out, const TrailerVec *fleet,
                                              const NativeSet *reserved)
{
    char id[sizeof(id_prefix) - 1 + 20];
    size_t ordinal = fleet->length;
    for (;;) {
        size_t length = candidate_id(id, ordinal);
        if (!in_fleet(fleet, id, length) &&
            (!reserved->root || !quarry_purchase_native_set_find(reserved->root, reserved->depth, id, length)))
            break;
        ++ordinal;
    }

    /* Use the stock Rust formatter and heap for the String taken by the game. */
    const NativeStrSlice kind = {id_kind, sizeof(id_kind) - 1};
    const NativeFormatArg args[] = {
        {&kind, quarry_purchase_fmt_str},
        {&ordinal, quarry_purchase_fmt_ordinal},
    };
    quarry_purchase_native_format(out, quarry_purchase_trailer_format, args);
}
