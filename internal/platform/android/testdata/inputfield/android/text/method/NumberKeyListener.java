package android.text.method;

import android.text.InputFilter;
import android.text.Spanned;

public abstract class NumberKeyListener implements KeyListener, InputFilter {
    protected abstract char[] getAcceptedChars();

    public abstract int getInputType();

    @Override
    public CharSequence filter(CharSequence source, int start, int end, Spanned dest, int dstart, int dend) {
        char[] accept = getAcceptedChars();
        StringBuilder filtered = null;
        for (int i = start; i < end; i++) {
            char c = source.charAt(i);
            boolean ok = false;
            for (char a : accept) {
                if (a == c) {
                    ok = true;
                    break;
                }
            }
            if (!ok) {
                if (filtered == null) {
                    filtered = new StringBuilder();
                    filtered.append(source, start, i);
                }
            } else if (filtered != null) {
                filtered.append(c);
            }
        }
        return filtered;
    }
}
