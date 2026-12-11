"""Compatibility entry point for regenerating FokusZeit's multi-size icons.

Uses the v1.4.5 pixel-aligned taskbar artwork; never regenerate small layers
from a downsized 256px SVG. Generated Windows COFF resources are checked in.
"""
from generate_taskbar_145 import regenerate

if __name__ == '__main__':
    regenerate()
