package dev.oneo.nsgo;

import android.graphics.ImageDecoder;
import android.media.MediaCodecInfo;
import android.media.MediaCodecList;
import android.os.Build;
import java.io.ByteArrayOutputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/**
 * Lists MediaCodecList's decoders for core.CanPlayMedia and core.MediaDecoders, and the types ImageDecoder reads for
 * core.NativeRuntime, off the pipe's thread (EXT_DECODERS, DECODERS_REPLY).
 */
final class Decoders {
    private Decoders() {}

    interface Reporter {
        void report(byte[] reply);
    }

    /** The types ImageDecoder.isMimeTypeSupported takes; it reads HEIF through an HEVC decoder. */
    private static final String[] IMAGE_TYPES = {
        "image/png", "image/jpeg", "image/webp", "image/gif", "image/bmp", "image/x-ico", "image/vnd.wap.wbmp",
        "image/x-sony-arw", "image/x-canon-cr2", "image/x-adobe-dng", "image/x-nikon-nef", "image/x-nikon-nrw",
        "image/x-olympus-orf", "image/x-fuji-raf", "image/x-panasonic-rw2", "image/x-pentax-pef", "image/x-samsung-srw",
        "image/heif", "image/heic", "image/avif",
    };

    private static final ExecutorService LISTER = Executors.newSingleThreadExecutor(r -> {
        Thread t = new Thread(r, "nsgo-decoders");
        t.setDaemon(true);
        return t;
    });

    /** Answers request id on the lister's thread. */
    static void handle(int id, Reporter reporter) {
        LISTER.execute(() -> {
            List<MediaCodecInfo> decoders = new ArrayList<>();
            String error = "";
            try {
                for (MediaCodecInfo info : new MediaCodecList(MediaCodecList.REGULAR_CODECS).getCodecInfos()) {
                    // An alias is another name of a codec the list also has under its own.
                    if (info.isEncoder() || Build.VERSION.SDK_INT >= 29 && info.isAlias()) continue;
                    decoders.add(info);
                }
            } catch (RuntimeException failure) {
                decoders.clear();
                error = failure.toString();
            }
            reporter.report(reply(id, error, decoders, imageTypes(decoders), fontFamilies()));
        });
    }

    /** Resolved UI and generic font family names for core.NativeRuntime. */
    private static String[] fontFamilies() {
        String sans = Text.resolvedGenericFamily(FontFallback.SANS_SERIF);
        String serif = Text.resolvedGenericFamily(FontFallback.SERIF);
        String mono = Text.resolvedGenericFamily(FontFallback.MONOSPACE);
        return new String[] {sans, sans, serif, mono};
    }

    /**
     * The types ImageDecoder reads. Android 9 has no isMimeTypeSupported, so it reads HEIF where an HEVC decoder is; AVIF
     * decodes from Android 12 on, where isMimeTypeSupported answers only for 10-bit pictures.
     */
    private static List<String> imageTypes(List<MediaCodecInfo> decoders) {
        boolean hevc = false;
        for (MediaCodecInfo info : decoders) {
            for (String type : info.getSupportedTypes()) hevc |= type.equalsIgnoreCase("video/hevc");
        }
        List<String> types = new ArrayList<>();
        for (String type : IMAGE_TYPES) {
            boolean heif = type.equals("image/heif") || type.equals("image/heic"), avif = type.equals("image/avif");
            boolean reads;
            if (avif && Build.VERSION.SDK_INT >= 31) {
                reads = true;
            } else if (Build.VERSION.SDK_INT >= 29) {
                reads = ImageDecoder.isMimeTypeSupported(type);
            } else {
                reads = heif ? hevc : !avif;
            }
            if (reads) types.add(type);
        }
        return types;
    }

    /**
     * DECODERS_REPLY's payload: ID, error ("" for none), then each decoder's name and the types it decodes, in
     * MediaCodecList's order, then the types ImageDecoder reads, then optional UI/sans-serif/serif/monospace families.
     */
    private static byte[] reply(int id, String error, List<MediaCodecInfo> decoders, List<String> images, String[] fonts) {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        DataOutputStream out = new DataOutputStream(bytes);
        try {
            out.writeInt(id);
            Protocol.writeString(out, error);
            out.writeInt(decoders.size());
            for (MediaCodecInfo info : decoders) {
                Protocol.writeString(out, info.getName());
                String[] types = info.getSupportedTypes();
                out.writeInt(types.length);
                for (String type : types) Protocol.writeString(out, type.toLowerCase(Locale.ROOT));
            }
            out.writeInt(images.size());
            for (String type : images) Protocol.writeString(out, type);
            for (String family : fonts) Protocol.writeString(out, family);
        } catch (IOException impossible) {
            throw new AssertionError(impossible);
        }
        return bytes.toByteArray();
    }
}
