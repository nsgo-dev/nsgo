package android.text;

public class SpannableStringBuilder implements CharSequence {
    private final StringBuilder sb;

    public SpannableStringBuilder(CharSequence source, int start, int end) {
        this.sb = new StringBuilder(source.subSequence(start, end));
    }

    public SpannableStringBuilder delete(int st, int en) {
        sb.delete(st, en);
        return this;
    }

    @Override public int length() { return sb.length(); }
    @Override public char charAt(int index) { return sb.charAt(index); }
    @Override public CharSequence subSequence(int start, int end) { return sb.subSequence(start, end); }
    @Override public String toString() { return sb.toString(); }
}
