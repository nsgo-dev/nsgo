package dev.oneo.nsgo;

import java.io.DataInputStream;

/** Prints InputField.caretAfter for each old text, caret and new text on standard input. */
public final class CaretCheck {
    public static void main(String[] args) throws Exception {
        DataInputStream in = new DataInputStream(System.in);
        for (int n = in.readInt(); n > 0; n--) {
            String old = in.readUTF();
            int caret = in.readInt();
            System.out.println(InputField.caretAfter(old, caret, in.readUTF()));
        }
    }
}
