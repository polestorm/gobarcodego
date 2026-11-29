"""Reads PDF417 symbols with the pdf417decoder package, used as a black box (docs/provenance.md).

    .venv/bin/python -I pdf417decode.py -version
    .venv/bin/python -I pdf417decode.py IMAGE...

For every image one line: the path, a tab, and the bytes of the first symbol in hex, or "-" and the reason
when no symbol was read. The image is converted to RGB first: the decoder finds nothing in a paletted PNG.
"""
import sys


def main():
    import cv2
    import numpy
    import PIL
    from importlib.metadata import version
    from PIL import Image
    from pdf417decoder import PDF417Decoder

    if sys.argv[1:] == ["-version"]:
        print("pdf417decoder %s (Python %s, opencv-python %s, numpy %s, Pillow %s)" % (
            version("pdf417decoder"), sys.version.split()[0], cv2.__version__, numpy.__version__, PIL.__version__))
        return
    for path in sys.argv[1:]:
        try:
            decoder = PDF417Decoder(Image.open(path).convert("RGB"))
            if decoder.decode() > 0:
                print("%s\t%s" % (path, bytes(decoder.barcodes_data[0]).hex()))
            else:
                print("%s\t-\tno symbol found" % path)
        except Exception as e:  # the decoder is a black box: any failure is "not read"
            print("%s\t-\t%s: %s" % (path, type(e).__name__, str(e).replace("\n", " ")[:200]))
        sys.stdout.flush()


main()
