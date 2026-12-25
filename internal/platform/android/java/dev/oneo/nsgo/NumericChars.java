package dev.oneo.nsgo;

import java.text.DecimalFormatSymbols;
import java.util.Arrays;
import java.util.Locale;

/**
 * The characters a numeric keyboard type takes and where a sign and a decimal
 * point may go: plain JDK, shared by {@link NumberKeys} and host JVM tests.
 *
 * <p>TextView's default number key listener (DigitsKeyListener without a
 * locale) accepts only {@code .} as the decimal point, dropping a decimal
 * comma in locales such as pt-BR or de-DE. Here the decimal point is {@code .}
 * or the locale's own separator ({@code ,} in pt-BR, {@code ٫} in Arabic),
 * while dot locales such as en-US stay unchanged.
 */
final class NumericChars {
    private NumericChars() {}

    static final String SIGNS = "-+";

    /** The accepted decimal points: {@code .} and {@code locale}'s separator. */
    static String decimalPoints(Locale locale) {
        char separator = DecimalFormatSymbols.getInstance(locale != null ? locale : Locale.getDefault())
                .getDecimalSeparator();
        return separator == '.' ? "." : "." + separator;
    }

    /** The accepted characters: digits, a sign when {@code sign}, and {@code points} when {@code decimal}. */
    static char[] accepted(boolean sign, boolean decimal, String points) {
        return ("0123456789" + (sign ? SIGNS : "") + (decimal ? points : "")).toCharArray();
    }

    /**
     * Which characters of {@code source[start, end)} to drop when replacing
     * {@code dest[dstart, dend)}: one sign and only at the very start, one
     * decimal point. Returns {@code null} when every character is kept.
     */
    static boolean[] drops(CharSequence source, int start, int end, CharSequence dest, int dstart, int dend,
            boolean sign, boolean decimal, String points) {
        int signAt = -1, pointAt = -1;
        for (int i = 0; i < dstart; i++) {
            char c = dest.charAt(i);
            if (sign && SIGNS.indexOf(c) >= 0) signAt = i;
            else if (decimal && points.indexOf(c) >= 0) pointAt = i;
        }
        boolean[] drop = null;
        for (int i = dend; i < dest.length(); i++) {
            char c = dest.charAt(i);
            // Nothing goes before an existing sign.
            if (sign && SIGNS.indexOf(c) >= 0) {
                drop = new boolean[end - start];
                Arrays.fill(drop, true);
                return drop;
            }
            if (decimal && points.indexOf(c) >= 0) pointAt = i;
        }
        for (int i = end - 1; i >= start; i--) {
            char c = source.charAt(i);
            boolean strip = false;
            if (sign && SIGNS.indexOf(c) >= 0) {
                if (i != start || dstart != 0 || signAt >= 0) strip = true;
                else signAt = i;
            } else if (decimal && points.indexOf(c) >= 0) {
                if (pointAt >= 0) strip = true;
                else pointAt = i;
            }
            if (strip) {
                if (drop == null) drop = new boolean[end - start];
                drop[i - start] = true;
            }
        }
        return drop;
    }
}
