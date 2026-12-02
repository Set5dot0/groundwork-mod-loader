# Machine Dealer thumbnails

The card and detail handlers identify the product from the selected
dealer row. The game sizes its ImageNode using a valid image resource.
Image extraction draws the matching artwork as colored rectangles clipped
to the widget. This version uses 208-pixel thumbnails with 8-bit color
channels. The draw hook checks the live image ID so that cached thumbnail
data in a reused node cannot affect font textures.

The detail refresh in dealer_titles.S sets the displayed product name
before the game copies it into an existing text widget.

Each profile compiles artwork for the mods it includes. To refresh the
compiled rectangles, install Pillow and extract the four mod ZIPs into
`coupe`, `paydirt`, `tanker`, and `sidedump` subfolders of one directory.
The generator reads the original preview PNGs included in each ZIP.

```sh
python3 prepare_rectangles.py /path/to/extracted/mods thumbnail_rectangles.inc
```

Run the combined profile builder to package the new artwork. It checks the
hook sites against the supported Groundwork Simulator 0.1.4.8 game
executables before creating a patch.
