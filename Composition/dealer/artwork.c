#include <stddef.h>
#include <stdint.h>

#define WIN __attribute__((ms_abi))
#define PRIVATE __attribute__((visibility("hidden")))

typedef struct {
    uint64_t bytes;
    uint64_t *strong_reference;
    uint64_t tail;
} ImageHandle;

typedef struct {
    size_t capacity;
    const char *data;
    size_t length;
} BorrowedGameString;

_Static_assert(sizeof(ImageHandle) == 24, "native Image handle stride");
_Static_assert(offsetof(ImageHandle, strong_reference) == 8, "native Image Arc pointer");

extern void WIN PRIVATE coupe_load_ui_image(ImageHandle *result, const void *server,
                                            BorrowedGameString *asset_path);
extern void WIN PRIVATE coupe_drop_ui_arc(uint64_t **reference);

static uint8_t in_use;
static const void *asset_server;
static ImageHandle cards[2];

static void lock(void)
{
    while (__atomic_test_and_set(&in_use, __ATOMIC_ACQUIRE))
        __asm__ volatile ("pause");
}

static void release(void)
{
    __atomic_clear(&in_use, __ATOMIC_RELEASE);
}

static int has_strong_image(const ImageHandle *handle)
{
    return (handle->bytes & 0xff) == 0 && handle->strong_reference;
}

static void load_card(ImageHandle *card, const void *server, const char *path, size_t length)
{
    if (has_strong_image(card) &&
        __atomic_fetch_sub(card->strong_reference, 1, __ATOMIC_ACQ_REL) == 1)
        coupe_drop_ui_arc(&card->strong_reference);
    BorrowedGameString name = {0, path, length};
    *card = (ImageHandle){0};
    coupe_load_ui_image(card, server, &name);
}

void WIN PRIVATE shared_preload_cards(const void *server)
{
    if (!server)
        return;
    lock();
    if (asset_server != server) {
        static const char coupe_path[] = "ui/store-cards/orange-road-coupe.png";
        static const char paydirt_path[] = "ui/store-cards/paydirt-cabinet.png";
        load_card(&cards[0], server, coupe_path, sizeof(coupe_path) - 1);
        load_card(&cards[1], server, paydirt_path, sizeof(paydirt_path) - 1);
        asset_server = server;
    }
    release();
}

int WIN PRIVATE shared_clone_card(ImageHandle *output, uint8_t subtype)
{
    if (subtype < 2 || subtype > 3)
        return 0;
    lock();
    const ImageHandle *card = &cards[subtype - 2];
    int loaded = has_strong_image(card);
    if (loaded) {
        __atomic_fetch_add(card->strong_reference, 1, __ATOMIC_RELAXED);
        *output = *card;
    }
    release();
    return loaded;
}
