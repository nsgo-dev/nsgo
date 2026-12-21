package dev.oneo.nsgo;

import android.content.Context;
import android.content.res.AssetFileDescriptor;
import android.media.MediaExtractor;
import android.media.MediaPlayer;
import android.net.Uri;

import java.io.File;
import java.io.FileDescriptor;
import java.io.FileInputStream;
import java.io.FileNotFoundException;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;

/** Resolves the audio package's sources on the media workers. Go stages its byte sources as files. */
final class AudioSource {
    static final class Limit extends IOException {
        Limit() { super("the sound has more than 8 MiB"); }
    }

    static boolean remote(String source) {
        String scheme = Uri.parse(source).getScheme();
        return "http".equalsIgnoreCase(scheme) || "https".equalsIgnoreCase(scheme);
    }

    private static String asset(String source) {
        return source.substring("asset:".length()).replaceFirst("^/+", "");
    }

    /** What takes a source: MediaPlayer or MediaExtractor. */
    private interface Sink {
        void uri(Uri uri) throws IOException;

        void asset(AssetFileDescriptor file) throws IOException;

        void descriptor(FileDescriptor fd) throws IOException;
    }

    /** Gives the source to MediaPlayer. */
    static void player(Context context, MediaPlayer player, String source) throws IOException {
        open(context, source, new Sink() {
            public void uri(Uri uri) throws IOException { player.setDataSource(context, uri); }
            public void asset(AssetFileDescriptor file) throws IOException { player.setDataSource(file); }
            public void descriptor(FileDescriptor fd) throws IOException { player.setDataSource(fd); }
        });
    }

    /** Gives the source to MediaExtractor. */
    static void extractor(Context context, MediaExtractor extractor, String source) throws IOException {
        open(context, source, new Sink() {
            public void uri(Uri uri) throws IOException { extractor.setDataSource(context, uri, null); }
            public void asset(AssetFileDescriptor file) throws IOException { extractor.setDataSource(file); }
            public void descriptor(FileDescriptor fd) throws IOException { extractor.setDataSource(fd); }
        });
    }

    /** Gives an uncompressed asset's descriptor to the sink. An APK-compressed asset needs a seekable copy. */
    private static void open(Context context, String source, Sink sink) throws IOException {
        if (!source.startsWith("asset:")) {
            sink.uri(Uri.parse(source));
            return;
        }
        String path = asset(source);
        AssetFileDescriptor file;
        try {
            file = context.getAssets().openFd(path);
        } catch (FileNotFoundException compressed) {
            File copy = soundFile(context, source, Long.MAX_VALUE);
            try (FileInputStream in = new FileInputStream(copy)) {
                sink.descriptor(in.getFD());
            } finally {
                copy.delete();
            }
            return;
        }
        try (AssetFileDescriptor fd = file) {
            sink.asset(fd);
        }
    }

    /** Reads at most limit plus one byte into the file the native decoders can seek. */
    static File soundFile(Context context, String source, long limit) throws IOException {
        File file = File.createTempFile("nsgo-sound-", null, context.getCacheDir());
        boolean copied = false;
        try {
            if (remote(source)) {
                download(source, file, limit);
            } else {
                try (InputStream in = open(context, source)) { copy(in, file, limit); }
            }
            copied = true;
            return file;
        } finally {
            if (!copied) file.delete();
        }
    }

    private static InputStream open(Context context, String source) throws IOException {
        if (source.startsWith("asset:")) return context.getAssets().open(asset(source));
        Uri uri = Uri.parse(source);
        if (uri.getScheme() == null) return new FileInputStream(source);
        InputStream in = context.getContentResolver().openInputStream(uri);
        if (in == null) throw new FileNotFoundException("cannot open the audio source");
        return in;
    }

    private static void download(String source, File file, long limit) throws IOException {
        HttpURLConnection connection = (HttpURLConnection) new URL(source).openConnection();
        try {
            connection.setConnectTimeout(15000);
            connection.setReadTimeout(15000);
            if (connection.getContentLengthLong() > limit) throw new Limit();
            try (InputStream in = connection.getInputStream()) { copy(in, file, limit); }
        } finally {
            connection.disconnect();
        }
    }

    private static void copy(InputStream in, File file, long limit) throws IOException {
        try (FileOutputStream out = new FileOutputStream(file)) {
            byte[] buffer = new byte[64 << 10];
            long left = limit;
            for (;;) {
                if (Thread.currentThread().isInterrupted()) throw new IOException("audio load cancelled");
                int n = in.read(buffer, 0, (int) Math.min(buffer.length, left == Long.MAX_VALUE ? left : left + 1));
                if (n < 0) return;
                if (n > left) throw new Limit();
                out.write(buffer, 0, n);
                left -= n;
            }
        }
    }
}
