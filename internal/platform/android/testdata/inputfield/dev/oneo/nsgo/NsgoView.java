package dev.oneo.nsgo;

import android.text.InputType;

final class NsgoView {
    static int inputType(int keyboard, boolean masked) {
        if (keyboard == Protocol.KEYBOARD_DECIMAL) return InputType.TYPE_CLASS_NUMBER | InputType.TYPE_NUMBER_FLAG_DECIMAL;
        return InputType.TYPE_CLASS_TEXT | (masked ? InputType.TYPE_TEXT_VARIATION_PASSWORD : 0);
    }
}
