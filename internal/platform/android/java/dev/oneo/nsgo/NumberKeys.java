package dev.oneo.nsgo;

import android.text.InputType;
import android.text.SpannableStringBuilder;
import android.text.Spanned;
import android.text.method.NumberKeyListener;
import java.util.Locale;

/**
 * Key listener for numeric keyboard types: preserves the locale's decimal
 * separator (such as {@code ,} in pt-BR) while keeping {@code DigitsKeyListener}'s
 * single-sign and single-decimal-point rules ({@link NumericChars}).
 */
final class NumberKeys extends NumberKeyListener {
    private final int type;
    private final boolean sign, decimal;
    private final String points;
    private final char[] accepted;

    /** For {@code type}, a {@link InputType#TYPE_CLASS_NUMBER} input type, in {@code locale}. */
    NumberKeys(int type, Locale locale) {
        this.type = type;
        sign = (type & InputType.TYPE_NUMBER_FLAG_SIGNED) != 0;
        decimal = (type & InputType.TYPE_NUMBER_FLAG_DECIMAL) != 0;
        points = NumericChars.decimalPoints(locale);
        accepted = NumericChars.accepted(sign, decimal, points);
    }

    @Override
    protected char[] getAcceptedChars() {
        return accepted;
    }

    /** Keeps the configured numeric keyboard and password variation intact. */
    @Override
    public int getInputType() {
        return type;
    }

    @Override
    public CharSequence filter(CharSequence source, int start, int end, Spanned dest, int dstart, int dend) {
        CharSequence out = super.filter(source, start, end, dest, dstart, dend);
        if (!sign && !decimal) return out;
        if (out != null) {
            source = out;
            start = 0;
            end = out.length();
        }
        boolean[] drop = NumericChars.drops(source, start, end, dest, dstart, dend, sign, decimal, points);
        if (drop == null) return out;
        SpannableStringBuilder kept = new SpannableStringBuilder(source, start, end);
        for (int i = drop.length - 1; i >= 0; i--) {
            if (drop[i]) kept.delete(i, i + 1);
        }
        return kept;
    }
}
