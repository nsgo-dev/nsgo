package dev.oneo.nsgo;

import android.content.Context;
import java.io.File;
import java.util.List;

final class NsgoView {
    static ProcessBuilder processBuilder(Context context, List<String> flags, File storage) {
        return new ProcessBuilder("libnsgo.so");
    }

    static NsgoEngine.ProcessHandler createProcessHandler(NsgoEngine engine) {
        return (kind, payload) -> false;
    }
}
