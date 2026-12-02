#include <stddef.h>
#include <stdint.h>
#include "dealer_thumbnails.h"

#define NATIVE __attribute__((ms_abi, visibility("hidden")))
#define COUNT(array) (sizeof(array) / sizeof((array)[0]))

typedef struct {
    uint8_t x, y, width, height;
    uint8_t red, green, blue, alpha;
} ThumbnailRect;

#include "thumbnail_rectangles.inc"

#if DEALER_HOPPER
#include "../HopperDealer/hopper_rectangles.inc"
#endif

typedef struct {
    uint8_t tag;
    uint8_t uuid[16];
} ImageUuid;

typedef struct {
    uint8_t atlas[THUMBNAIL_IMAGE_COMPONENT_HANDLE];
    ImageUuid image;
    uint8_t handle_padding[7];
    uint32_t color_variant;
    uint32_t rgb[3];
} ImageNode;

/* The fields outside the Node and Glyphs payloads stay in place. */
typedef struct {
    uint8_t transform_and_entities[0x38];
    uint32_t kind;
    uint8_t item_fields[THUMBNAIL_EXTRACTED_COLOR - 0x3c];
    uint32_t rgb[3];
    float alpha;
    float rect_min[2], rect_max[2];
    uint8_t node_fields_end[THUMBNAIL_ASSET_OFFSET - 0x6c];
    ImageUuid image;
} ExtractedNode;

typedef struct {
    float rgba[4];
    float min[2], max[2], center[2];
} Glyph;

typedef struct {
    size_t node_capacity;
    void *nodes;
    size_t node_length;
    size_t glyph_capacity;
    Glyph *glyphs;
    size_t glyph_length;
} ExtractedNodes;

enum { UI_GLYPHS = 2, LINEAR_RGBA = 1, WHITE_CHANNEL = 0x3f800000 };
_Static_assert(offsetof(ImageNode, image) == THUMBNAIL_IMAGE_COMPONENT_HANDLE, "ImageNode Handle");
_Static_assert(offsetof(ImageNode, color_variant) == THUMBNAIL_IMAGE_COMPONENT_COLOR, "ImageNode Color");
_Static_assert(sizeof(Glyph) == 40, "ExtractedGlyph stride");
_Static_assert(offsetof(ExtractedNode, kind) == 0x38, "ExtractedUiItem");
_Static_assert(offsetof(ExtractedNode, image) == THUMBNAIL_ASSET_OFFSET, "ExtractedUiNode image");
_Static_assert(offsetof(ExtractedNode, rect_min) == 0x5c, "ExtractedUiItem Node rect");
_Static_assert(offsetof(ExtractedNode, rgb) == THUMBNAIL_EXTRACTED_COLOR, "extracted LinearRgba");
_Static_assert(offsetof(ExtractedNodes, glyph_length) == 0x28, "ExtractedUiNodes glyph Vec");

static const ImageUuid white_image = {
    1, {0x97, 0x12, 0x8b, 0xb1, 0x25, 0x88, 0x48, 0x0b,
        0xbd, 0xc6, 0x87, 0xb4, 0xad, 0xbe, 0xc4, 0x77}
};
static const uint8_t thumbnail_uuid[15] = {
    (uint8_t)(THUMBNAIL_UUID_PREFIX), (uint8_t)(THUMBNAIL_UUID_PREFIX >> 8),
    (uint8_t)(THUMBNAIL_UUID_PREFIX >> 16), (uint8_t)(THUMBNAIL_UUID_PREFIX >> 24),
    0x8a, 0x39, 0x4c, 0xc1, 0x9f, 0xb6, 0x17, 0xd3, 0xee, 0xa1, 0xcf
};

typedef struct {
    const ThumbnailRect *rectangles;
    unsigned count, width, height;
} Thumbnail;

#define THUMBNAIL(image) (Thumbnail){image##_rects, COUNT(image##_rects), image##_width, image##_height}

static Thumbnail thumbnail_for(unsigned index)
{
    switch (index) {
#if DEALER_COUPE
    case 1: return THUMBNAIL(coupe);
#endif
#if DEALER_SLOTS
    case 2: return THUMBNAIL(slots);
#endif
#if DEALER_TANKER
    case 3: return THUMBNAIL(tanker);
#endif
#if DEALER_DUMP
    case 4: return THUMBNAIL(dump);
#endif
#if DEALER_HOPPER
    case 5: return THUMBNAIL(hopper);
#endif
    default: return (Thumbnail){0};
    }
}

static unsigned product_index(uint16_t product)
{
    switch (product) {
#if DEALER_COUPE
    case 0x0200: return 1;
#endif
#if DEALER_SLOTS
    case DEALER_SLOTS_SUBTYPE << 8: return 2;
#endif
#if DEALER_TANKER
    case 0x0103: return 3;
#endif
#if DEALER_DUMP
    case 0x8102: return 4;
#endif
#if DEALER_HOPPER
    case 0x8302: return 5;
#endif
    default: return 0;
    }
}

int NATIVE dealer_thumbnail_mark(ImageUuid *out, uint16_t product)
{
    unsigned index = product_index(product);
    if (!index)
        return 0;
    out->tag = 1;
    for (unsigned i = 0; i < sizeof(thumbnail_uuid); ++i)
        out->uuid[i] = thumbnail_uuid[i];
    out->uuid[15] = index;
    return 1;
}

#if DEALER_HOPPER
enum { THUMBNAIL_MAX_INDEX = 5 };
#else
enum { THUMBNAIL_MAX_INDEX = 4 };
#endif

static unsigned tint_index(const uint32_t rgb[3])
{
    unsigned index = rgb[0] - THUMBNAIL_RED_BASE;
    if (index >= 1 && index <= THUMBNAIL_MAX_INDEX && rgb[1] == THUMBNAIL_GREEN && rgb[2] == THUMBNAIL_BLUE)
        return index;
    return 0;
}

static unsigned selection_uuid(const ImageUuid *image)
{
    if (image->tag != 1)
        return 0;
    for (unsigned i = 0; i < sizeof(thumbnail_uuid); ++i) {
        if (image->uuid[i] != thumbnail_uuid[i])
            return 0;
    }
    return image->uuid[15];
}

int NATIVE dealer_thumbnail_bind(ImageNode *node, uint16_t product)
{
    int changed = 0;
    unsigned index = product_index(product);
    /* The detail dispatcher uses a temporary UUID to enter the native
       image update. Keep an actual image resource on the widget. */
    if (selection_uuid(&node->image)) {
        node->image = white_image;
        changed = 1;
    }

    unsigned previous = node->color_variant == LINEAR_RGBA ? tint_index(node->rgb) : 0;
    if (index == previous)
        return changed;
    if (index) {
        node->color_variant = LINEAR_RGBA;
        node->rgb[0] = THUMBNAIL_RED_BASE + index;
        node->rgb[1] = THUMBNAIL_GREEN;
        node->rgb[2] = THUMBNAIL_BLUE;
    } else {
        node->rgb[0] = node->rgb[1] = node->rgb[2] = WHITE_CHANNEL;
    }
    return 1;
}

extern NATIVE void *dealer_thumbnail_resize(void *buffer, size_t bytes);

static Glyph *reserve_glyphs(ExtractedNodes *nodes, size_t count)
{
    const size_t maximum = SIZE_MAX / sizeof(Glyph);
    size_t start = nodes->glyph_length;
    size_t capacity = nodes->glyph_capacity;
    if (start > capacity || capacity > maximum || count > maximum - start)
        return NULL;
    size_t needed = start + count;
    if (needed > capacity) {
        size_t doubled = capacity < maximum / 2 ? capacity * 2 : maximum;
        size_t next = doubled > needed ? doubled : needed;
        Glyph *buffer = dealer_thumbnail_resize(capacity ? nodes->glyphs : NULL, next * sizeof(Glyph));
        if (!buffer)
            return NULL;
        nodes->glyphs = buffer;
        nodes->glyph_capacity = next;
    }
    return nodes->glyphs + start;
}

void NATIVE dealer_thumbnail_geometry(ExtractedNode *node, ExtractedNodes *nodes)
{
    if (node->kind == UI_GLYPHS)
        return;
    unsigned index = tint_index(node->rgb);
    if (!index)
        return;
    Thumbnail thumbnail = thumbnail_for(index);

    /* Use the stock white UI image if the geometry cannot be drawn. */
    node->rgb[0] = node->rgb[1] = node->rgb[2] = WHITE_CHANNEL;
    if (!thumbnail.count)
        return;
    float width = node->rect_max[0] - node->rect_min[0];
    float height = node->rect_max[1] - node->rect_min[1];
    if (!(width > 0 && height > 0 && width <= 65536 && height <= 65536))
        return;
    Glyph *glyphs = reserve_glyphs(nodes, thumbnail.count);
    if (!glyphs)
        return;

    float scale_x = width / thumbnail.width;
    float scale_y = height / thumbnail.height;
    float scale = scale_x < scale_y ? scale_x : scale_y;
    float left = -0.5f * thumbnail.width;
    float top = -0.5f * thumbnail.height;
    for (unsigned index = 0; index < thumbnail.count; ++index) {
        ThumbnailRect tile = thumbnail.rectangles[index];
        Glyph *glyph = &glyphs[index];
        glyph->rgba[0] = srgb_linear[tile.red];
        glyph->rgba[1] = srgb_linear[tile.green];
        glyph->rgba[2] = srgb_linear[tile.blue];
        glyph->rgba[3] = (tile.alpha / 255.0f) * node->alpha;
        glyph->min[0] = glyph->min[1] = 0.0f;
        glyph->max[0] = tile.width * scale;
        glyph->max[1] = tile.height * scale;
        glyph->center[0] = (left + tile.x + tile.width * 0.5f) * scale;
        glyph->center[1] = (top + tile.y + tile.height * 0.5f) * scale;
    }
    node->image = white_image;
    node->kind = UI_GLYPHS;
    size_t start = nodes->glyph_length;
    nodes->glyph_length += thumbnail.count;
    size_t end = nodes->glyph_length;
    __builtin_memcpy((uint8_t *)node + 0x40, &start, sizeof(start));
    __builtin_memcpy((uint8_t *)node + 0x48, &end, sizeof(end));
}
