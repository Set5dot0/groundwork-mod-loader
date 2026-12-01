#include <stddef.h>
#include <stdint.h>

#define WIN __attribute__((ms_abi, visibility("hidden")))

typedef struct {
    uint64_t tag;
    uint64_t *strong_count;
    uint64_t tail;
} ImageHandle;

typedef struct {
    size_t capacity;
    const char *name;
    size_t length;
} BorrowedString;

_Static_assert(sizeof(ImageHandle) == 24, "native image handle width");

extern void WIN quarry_native_load_image(ImageHandle *, const void *, BorrowedString *);
extern void WIN quarry_native_drop_image(uint64_t **);

static ImageHandle image;
static const void *server;
static uint8_t in_use;

static void lock(void) {
    while (__atomic_test_and_set(&in_use, __ATOMIC_ACQUIRE)) {
        __asm__ volatile ("pause");
    }
}

static int has_image(void) {
    return (image.tag & 0xff) == 0 && image.strong_count;
}

void WIN quarry_preload_card(const void *asset_server) {
    if (!asset_server) {
        return;
    }
    lock();
    if (server != asset_server) {
        if (has_image() && __atomic_fetch_sub(image.strong_count, 1, __ATOMIC_ACQ_REL) == 1) {
            quarry_native_drop_image(&image.strong_count);
        }
        static const char path[] = "ui/store-cards/quarry-side-dump.png";
        BorrowedString name = {0, path, sizeof path - 1};
        image = (ImageHandle){0};
        quarry_native_load_image(&image, asset_server, &name);
        server = asset_server;
    }
    __atomic_clear(&in_use, __ATOMIC_RELEASE);
}

int WIN quarry_clone_card(ImageHandle *result) {
    lock();
    int loaded = has_image();
    if (loaded) {
        __atomic_fetch_add(image.strong_count, 1, __ATOMIC_RELAXED);
        *result = image;
    }
    __atomic_clear(&in_use, __ATOMIC_RELEASE);
    return loaded;
}
