package dev.oneo.nsgo;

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

/** Lists MediaCodecList's decoders for core.CanPlayMedia and core.MediaDecoders off the pipe's thread (EXT_DECODERS, DECODERS_REPLY). */
final class Decoders {
    private Decoders() {}

    interface Reporter {
        void report(byte[] reply);
    }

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
            reporter.report(reply(id, error, decoders));
        });
    }

    /** DECODERS_REPLY's payload: ID, error ("" for none), then each decoder's name and the types it decodes, in MediaCodecList's order. */
    private static byte[] reply(int id, String error, List<MediaCodecInfo> decoders) {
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
        } catch (IOException impossible) {
            throw new AssertionError(impossible);
        }
        return bytes.toByteArray();
    }
}
