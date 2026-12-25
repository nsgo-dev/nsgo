package dev.oneo.nsgo;

import java.io.Closeable;
import java.io.IOException;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/** Open document handles for a surface's picked folders, keyed by a handle ID handed back to Go. Each open handle keeps its provider's descriptor alive across reads or writes until Go closes it or the surface releases, with reference counting so a concurrent close waits until active reads finish. */
final class FolderHandles {
    /** Reads at most n bytes from off on one opened document, or appends to one opened for writing, and releases its descriptor on close. */
    interface Document extends Closeable {
        byte[] read(long off, int n) throws IOException;

        default void write(byte[] b) throws IOException {
            throw new IOException("document is not open for writing");
        }
    }

    /** Opens a document of a picked tree. */
    interface Opener {
        Document open(String tree, String document) throws IOException;
    }

    private static final class Entry {
        final Document doc;
        int refs;
        boolean closing;

        Entry(Document doc) {
            this.doc = doc;
        }
    }

    private final Opener opener, writer;
    private final Map<Integer, Entry> open = new HashMap<>();
    private int next = 1;
    private boolean closed;

    FolderHandles(Opener opener) {
        this(opener, (tree, document) -> {
            throw new IOException("documents cannot be written");
        });
    }

    /** Opens documents for reading with opener, and for writing from their start with writer. */
    FolderHandles(Opener opener, Opener writer) {
        this.opener = opener;
        this.writer = writer;
    }

    int open(String tree, String document) throws IOException {
        return register(opener, tree, document);
    }

    /** Opens a document for writing from its start, truncating it. */
    int openWrite(String tree, String document) throws IOException {
        return register(writer, tree, document);
    }

    private int register(Opener opener, String tree, String document) throws IOException {
        synchronized (this) {
            if (closed) throw new IOException("folder handles closed");
        }
        Document doc = opener.open(tree, document);
        if (doc == null) throw new IOException("no document handle");
        int id;
        synchronized (this) {
            if (closed) {
                closeQuietly(doc);
                throw new IOException("folder handles closed");
            }
            do {
                id = next++;
                if (id == 0) id = next++;
            } while (open.containsKey(id));
            open.put(id, new Entry(doc));
        }
        return id;
    }

    byte[] read(int id, long off, int n) throws IOException {
        if (off < 0 || n < 0) throw new IOException("invalid read range");
        if (n == 0) {
            synchronized (this) {
                if (!open.containsKey(id)) throw new IOException("document handle " + id + " is closed");
            }
            return new byte[0];
        }
        Entry entry;
        synchronized (this) {
            entry = open.get(id);
            if (entry == null) throw new IOException("document handle " + id + " is closed");
            entry.refs++;
        }
        try {
            return entry.doc.read(off, n);
        } finally {
            boolean dispose;
            synchronized (this) {
                entry.refs--;
                dispose = entry.closing && entry.refs == 0;
            }
            if (dispose) closeQuietly(entry.doc);
        }
    }

    /** Appends b to the document opened for writing under id. */
    void write(int id, byte[] b) throws IOException {
        Entry entry;
        synchronized (this) {
            entry = open.get(id);
            if (entry == null) throw new IOException("document handle " + id + " is closed");
            entry.refs++;
        }
        try {
            entry.doc.write(b);
        } finally {
            boolean dispose;
            synchronized (this) {
                entry.refs--;
                dispose = entry.closing && entry.refs == 0;
            }
            if (dispose) closeQuietly(entry.doc);
        }
    }

    /** Closes the document under id, reporting what closing it failed with, such as a write its provider could not finish; a close while it is read or written closes it once that ends. */
    void close(int id) throws IOException {
        Entry entry;
        boolean dispose;
        synchronized (this) {
            entry = open.remove(id);
            if (entry == null) return;
            entry.closing = true;
            dispose = entry.refs == 0;
        }
        if (dispose) entry.doc.close();
    }

    void closeAll() {
        List<Document> toClose = new ArrayList<>();
        synchronized (this) {
            closed = true;
            for (Entry entry : open.values()) {
                entry.closing = true;
                if (entry.refs == 0) toClose.add(entry.doc);
            }
            open.clear();
        }
        for (Document doc : toClose) {
            closeQuietly(doc);
        }
    }

    private static void closeQuietly(Closeable c) {
        try {
            c.close();
        } catch (IOException ignored) {
        }
    }
}
