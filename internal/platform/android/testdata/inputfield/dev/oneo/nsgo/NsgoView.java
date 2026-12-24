package dev.oneo.nsgo;

import android.text.InputType;

final class NsgoView {
    static int inputType(int keyboard, boolean masked) {
        return InputType.TYPE_CLASS_TEXT | (masked ? InputType.TYPE_TEXT_VARIATION_PASSWORD : 0);
    }
}
