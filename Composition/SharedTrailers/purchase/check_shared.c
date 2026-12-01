#define CHECK_PURCHASE_ENTRY dealer_purchase_smoke_main
#include "../../../tanker-load-check/dealer-module/check_purchase.c"
#undef CHECK_PURCHASE_ENTRY

extern uint64_t check_shared_deliver(const void *entry, NativeString *id, const Fleet *fleet,
                                     unsigned tagged_kind, const Reserved *reserved,
                                     const void *pending, unsigned storage);

static void expect_shared(const unsigned char *image, const void *pending, const Fleet *fleet,
                          const Reserved *reserved, unsigned native_kind, unsigned label,
                          const char *expected) {
    const unsigned tagged = test_simulator_kind(image + 0x7503a1a, pending);
    for (unsigned storage = 0; storage <= 2; storage += 2) {
        NativeString identity = {0};
        const uint64_t actual = check_shared_deliver(image + 0x7503a8f, &identity, fleet,
                                                    tagged, reserved, pending, storage);
        require((actual >> 32) == native_kind && (uint32_t)actual == label,
                "shared dispatch preserves native kind and Quarry-only label flag");
        require(identity.capacity >= identity.length &&
                equal((String){identity.bytes, identity.length}, expected), expected);
        free((void *)identity.bytes);
    }
    printf("Both native request forms delivered %s as kind %u with label flag %#x\n",
           expected, native_kind, label);
}

int main(int argc, char **argv) {
    require(argc == 2, "usage: check_shared <combined-game.exe>");
    size_t image_size;
    unsigned char *image = map_game(argv[1], &image_size);
    image[0x4c37515] = 0xc3;
    image[0x7503a21] = 0xc3;
    memcpy(image + 0x7503a97, "\x48\x83\xc4\x30\xc3", 5);
    import(image, 0x97f9300, host_copy);
    import(image, 0x97f9310, host_compare);
    import(image, 0x97f9318, host_set);
    import(image, 0x97f9320, host_move);
    import(image, 0x97f9b88, host_realloc);
    import(image, 0x97f9be8, host_alloc);
    import(image, 0x97f9bf8, host_free);
    import(image, 0x97f9c00, host_heap);

    unsigned char platform[0x1208] = {0};
    unsigned char dump[0x1208] = {0};
    unsigned char fuel[0x1208] = {0};
    unsigned char tanker[0x1208] = {0};
    const void *queue = image + 0x4c3750f;
    test_accepted_trailer_purchase(queue, platform, 2, 0, 1);
    test_accepted_trailer_purchase(queue, dump, 2, 0x81, 1);
    test_accepted_trailer_purchase(queue, fuel, 3, 0, 2);
    test_accepted_trailer_purchase(queue, tanker, 3, 1, 2);
    require(platform[0x11f0] == 1 && dump[0x11f0] == 1 && fuel[0x11f0] == 2 && tanker[0x11f0] == 0x82,
            "distinct accepted-purchase transport bytes");
    require(!u32(platform + 0x11e4) && u32(dump + 0x11e4) == 0xceb3ed95 &&
            !u32(fuel + 0x11e4) && !u32(tanker + 0x11e4), "only the Quarry request marks its Y field");

    const Fleet empty = {0};
    const Reserved none = {0};
    expect_shared(image, platform, &empty, &none, 1, 0, "runtime-platform-trailer-0");
    expect_shared(image, dump, &empty, &none, 1, 0x3f800000, "runtime-quarry-side-dump-0");
    expect_shared(image, fuel, &empty, &none, 2, 0, "runtime-fuel-trailer-0");
    expect_shared(image, tanker, &empty, &none, 2, 0, "ready-set-gas-0");

    Trailer two[2] = {0};
    two[0].id = name("ready-set-gas-2");
    two[1].id = name("runtime-quarry-side-dump-2");
    const Fleet existing = {2, two, 2};
    unsigned char leaf[0x118] __attribute__((aligned(8))) = {0};
    const uint16_t entries = 2;
    const NativeString stored[] = {name("ready-set-gas-3"), name("runtime-quarry-side-dump-3")};
    memcpy(leaf + 8, stored, sizeof stored);
    memcpy(leaf + 0x112, &entries, sizeof entries);
    const Reserved reserved = {leaf, 0, entries};
    expect_shared(image, tanker, &existing, &reserved, 2, 0, "ready-set-gas-4");
    expect_shared(image, dump, &existing, &reserved, 1, 0x3f800000, "runtime-quarry-side-dump-4");
    require(munmap(image, image_size) == 0, "unmap test image");
    return EXIT_SUCCESS;
}
