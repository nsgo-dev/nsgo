package dev.oneo.nsgo;

import android.view.View;
import android.view.ViewGroup;

/** Places views by their locations in the window, all shown scaled from the host's corner. */
final class WindowPlaces implements Selection.Places {
    private final ViewGroup host;
    float scale = 1;

    WindowPlaces(ViewGroup host) { this.host = host; }

    @Override public float[] toHost(View view, float x, float y) {
        int[] at = new int[2], hostAt = new int[2];
        view.getLocationInWindow(at);
        host.getLocationInWindow(hostAt);
        return new float[] {(x + at[0] - hostAt[0]) * scale, (y + at[1] - hostAt[1]) * scale};
    }

    @Override public float[] fromHost(View view, float x, float y) {
        float[] origin = toHost(view, 0, 0);
        return new float[] {(x - origin[0]) / scale, (y - origin[1]) / scale};
    }
}
