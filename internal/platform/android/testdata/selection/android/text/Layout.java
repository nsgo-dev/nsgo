package android.text;

/** A single line with ten points per UTF-16 code unit. */
public final class Layout {
    public static final int DIR_LEFT_TO_RIGHT = 1;
    public static final int DIR_RIGHT_TO_LEFT = -1;

    private final String text;
    private final int width, height;

    public Layout(String text, int width, int height) {
        this.text = text;
        this.width = width;
        this.height = height;
    }

    public CharSequence getText() { return text; }

    public int getWidth() { return width; }

    public int getHeight() { return height; }

    public int getLineCount() { return 1; }

    public int getLineStart(int line) { return 0; }

    public int getLineEnd(int line) { return text.length(); }

    public float getLineWidth(int line) { return width; }

    public int getParagraphDirection(int line) { return DIR_LEFT_TO_RIGHT; }

    public int getLineForVertical(int y) { return 0; }

    public int getLineForOffset(int offset) { return 0; }

    public int getLineTop(int line) { return 0; }

    public int getLineBottom(int line) { return height; }

    public float getPrimaryHorizontal(int offset) { return offset * 10; }

    public float getSecondaryHorizontal(int offset) { return offset * 10; }

    public int getOffsetForHorizontal(int line, float x) {
        return Math.min(text.length(), Math.max(0, Math.round(x / 10)));
    }
}
