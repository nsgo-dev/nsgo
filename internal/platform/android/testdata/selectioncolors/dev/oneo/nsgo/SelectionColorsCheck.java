package dev.oneo.nsgo;

import java.io.DataInputStream;
import java.io.EOFException;

/** Prints SelectionColors.handle of each ARGB color on stdin, one hex color a line. */
public final class SelectionColorsCheck {
    public static void main(String[] args) throws Exception {
        DataInputStream in = new DataInputStream(System.in);
        StringBuilder out = new StringBuilder();
        try {
            for (;;) out.append(String.format("%08x%n", SelectionColors.handle(in.readInt())));
        } catch (EOFException end) {
            System.out.print(out);
        }
    }
}
