package dev.oneo.nsgo;

import java.text.BreakIterator;
import java.util.Arrays;

/**
 * Word-boundary segmentation using Android's ICU-backed BreakIterator, refined
 * with the same hard delimiters, horizontal space runs, attachment isolation,
 * and code/URL punctuation splits ('.' outside digit pairs and ':') as
 * internal/driver/word.go.
 */
final class WordBreak {
    static final char ATTACHMENT_RUNE = '\uFFFC';

    private WordBreak() {}

    static boolean isMandatoryBreak(int cp) {
        switch (cp) {
            case '\n':
            case '\r':
            case '\u000B':
            case '\f':
            case 0x85:
            case 0x2028:
            case 0x2029:
                return true;
            default:
                return false;
        }
    }

    static boolean isHardWordDelimiter(int cp) {
        return isMandatoryBreak(cp) || cp == ATTACHMENT_RUNE;
    }

    static boolean isHorizontalSpace(int cp) {
        return cp == '\t' || Character.getType(cp) == Character.SPACE_SEPARATOR;
    }

    /**
     * Returns strictly increasing UTF-16 word boundary offsets [0, ..., segment.length()]
     * from BreakIterator.getWordInstance(), or an empty array for empty text.
     */
    static int[] boundaries(String segment) {
        if (segment == null || segment.isEmpty()) return new int[0];
        BreakIterator words = BreakIterator.getWordInstance();
        words.setText(segment);
        int cap = Math.min(Math.max(segment.length() + 1, 8), 256);
        int[] out = new int[cap];
        int n = 0;
        int prev = -1;
        for (int b = words.first(); b != BreakIterator.DONE; b = words.next()) {
            if (b < 0 || b > segment.length() || b <= prev) continue;
            if (n == out.length) out = Arrays.copyOf(out, out.length * 2);
            out[n++] = b;
            prev = b;
        }
        return Arrays.copyOf(out, n);
    }

    /**
     * Returns the UTF-16 range {start, end} of the word at offset in text,
     * following internal/driver/word.go's WordRangeWith rules.
     */
    static int[] wordRange(CharSequence text, int offset) {
        int total = text == null ? 0 : text.length();
        if (total == 0) return new int[] {0, 0};

        offset = Math.min(Math.max(offset, 0), total);
        if (offset > 0 && offset < total && Character.isLowSurrogate(text.charAt(offset))) {
            offset--;
        }

        // At a line's or the text's end: probe the character before, unless the line is empty.
        if (offset >= total || isMandatoryBreak(Character.codePointAt(text, offset))) {
            if (offset == 0) return new int[] {0, 0};
            int prev = Character.codePointBefore(text, offset);
            if (isMandatoryBreak(prev)) return new int[] {offset, offset};
            offset -= Character.charCount(prev);
        }

        int cp = Character.codePointAt(text, offset);
        int cpLen = Character.charCount(cp);
        if (cp == ATTACHMENT_RUNE) {
            return new int[] {offset, offset + 1};
        }

        if (isHorizontalSpace(cp)) {
            int start = offset;
            while (start > 0) {
                int prev = Character.codePointBefore(text, start);
                if (!isHorizontalSpace(prev)) break;
                start -= Character.charCount(prev);
            }
            int end = offset + cpLen;
            while (end < total) {
                int next = Character.codePointAt(text, end);
                if (!isHorizontalSpace(next)) break;
                end += Character.charCount(next);
            }
            return new int[] {start, end};
        }

        // Isolate the enclosing segment bounded by line breaks and inline attachments.
        int segStart = offset;
        while (segStart > 0) {
            int prev = Character.codePointBefore(text, segStart);
            if (isHardWordDelimiter(prev)) break;
            segStart -= Character.charCount(prev);
        }
        int segEnd = offset + cpLen;
        while (segEnd < total) {
            int next = Character.codePointAt(text, segEnd);
            if (isHardWordDelimiter(next)) break;
            segEnd += Character.charCount(next);
        }

        String segment = text.subSequence(segStart, segEnd).toString();
        int local = offset - segStart;

        BreakIterator words = BreakIterator.getWordInstance();
        words.setText(segment);
        int tokEnd = words.following(local);
        int tokStart = tokEnd == BreakIterator.DONE ? BreakIterator.DONE : words.preceding(tokEnd);
        if (tokStart < 0 || tokEnd <= tokStart || tokEnd > segment.length() || local < tokStart || local >= tokEnd) {
            return new int[] {offset, offset + cpLen};
        }

        int[] sub = refineWordToken(segment, tokStart, tokEnd, local);
        return new int[] {segStart + sub[0], segStart + sub[1]};
    }

    /**
     * Splits a BreakIterator token at ':' and at '.' unless both immediately
     * adjacent code points are digits, returning the sub-token covering local.
     */
    private static int[] refineWordToken(String segment, int tokStart, int tokEnd, int local) {
        int start = tokStart;
        for (int i = tokStart; i < tokEnd; i++) {
            char ch = segment.charAt(i);
            if (ch != '.' && ch != ':') continue;
            if (ch == '.' && i > tokStart && i + 1 < tokEnd) {
                int prev = Character.codePointBefore(segment, i);
                int next = Character.codePointAt(segment, i + 1);
                if (Character.isDigit(prev) && Character.isDigit(next)) continue;
            }
            if (i > start && local < i) {
                return new int[] {start, i};
            }
            if (local < i + 1) {
                return new int[] {i, i + 1};
            }
            start = i + 1;
        }
        if (start < tokEnd) {
            return new int[] {start, tokEnd};
        }
        return new int[] {tokStart, tokEnd};
    }
}
