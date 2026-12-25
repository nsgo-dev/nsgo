package dev.oneo.nsgo;

import java.io.DataInputStream;
import java.io.IOException;

/** Reads documents Go's writeDocument wrote, each followed by ranges, and prints each range's pieces as Accessibility.Document finds them, one line per range: view:from-to pieces, separated by spaces. */
public final class DocumentCheck {
    public static void main(String[] args) throws IOException {
        DataInputStream in = new DataInputStream(System.in);
        StringBuilder out = new StringBuilder();
        for (int docs = in.readInt(); docs > 0; docs--) {
            Accessibility.Document d = Accessibility.Document.read(in);
            out.append(d == null ? "none" : d.text + "|" + d.start + "-" + d.end).append('\n');
            for (int ranges = in.readInt(); ranges > 0; ranges--) {
                int start = in.readInt(), end = in.readInt();
                int[] p = d.pieces(start, end);
                for (int i = 0; i < p.length; i += 3) {
                    if (i > 0) out.append(' ');
                    out.append(p[i]).append(':').append(p[i + 1]).append('-').append(p[i + 2]);
                }
                out.append('\n');
            }
        }
        System.out.print(out);
    }
}
