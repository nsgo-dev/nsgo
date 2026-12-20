package dev.oneo.nsgo;

final class Text {
    static final class LineHeight {
        final int height;
        LineHeight(int height) { this.height = height; }
    }

    static int argb(int rgba) { return (rgba >>> 8) | (rgba << 24); }
}
