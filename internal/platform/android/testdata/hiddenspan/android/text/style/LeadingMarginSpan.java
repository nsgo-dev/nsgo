package android.text.style;

public interface LeadingMarginSpan {
    int getLeadingMargin(boolean first);

    class Standard implements LeadingMarginSpan {
        private final int first, rest;

        public Standard(int first, int rest) {
            this.first = first;
            this.rest = rest;
        }

        @Override
        public int getLeadingMargin(boolean first) {
            return first ? this.first : rest;
        }
    }
}
