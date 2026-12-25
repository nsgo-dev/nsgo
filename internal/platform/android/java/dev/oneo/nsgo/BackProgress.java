package dev.oneo.nsgo;

/**
 * Pure state and wire-parameter logic for Android 14+ predictive back
 * gestures, shared by NsgoView and host JVM tests.
 */
final class BackProgress {
    interface Sink {
        void emit(int kind, int edge, int phase, float progress);
    }

    boolean active;
    boolean fromRight;
    float progress;

    static float clamp(float progress) {
        if (Float.isNaN(progress) || progress <= 0f) return 0f;
        if (progress >= 1f) return 1f;
        return progress;
    }

    int edge() {
        return fromRight ? Protocol.BACK_EDGE_RIGHT : Protocol.BACK_EDGE_LEFT;
    }

    float start(float initialProgress, boolean rightEdge, Sink sink) {
        float p = clamp(initialProgress);
        active = true;
        fromRight = rightEdge;
        progress = p;
        sink.emit(Protocol.EVENT_BACK_STARTED, edge(), Protocol.GESTURE_BEGAN, p);
        return p;
    }

    /**
     * Updates gesture progress. Returns true when active; when hasNativePreview
     * is false, forwards EVENT_BACK_PROGRESS to sink with the original edge.
     */
    boolean move(float nextProgress, boolean hasNativePreview, Sink sink) {
        if (!active) return false;
        float p = clamp(nextProgress);
        progress = p;
        if (!hasNativePreview) {
            sink.emit(Protocol.EVENT_BACK_PROGRESS, edge(), Protocol.GESTURE_CHANGED, p);
        }
        return true;
    }

    /** Cancels an active gesture, reporting EVENT_BACK_CANCELLED. Returns true if one was active. */
    boolean cancel(Sink sink) {
        if (!active) return false;
        active = false;
        sink.emit(Protocol.EVENT_BACK_CANCELLED, edge(), Protocol.GESTURE_CANCELLED, 0f);
        return true;
    }

    /**
     * Finishes a back invocation: returns true when this invocation came from an
     * active predictive back gesture (and emits gesture-finished EVENT_BACK when
     * hasNativePreview is false), or false for a plain one-step back button press.
     */
    boolean invoke(boolean hasNativePreview, Sink sink) {
        boolean fromGesture = active;
        active = false;
        if (fromGesture && !hasNativePreview) {
            sink.emit(Protocol.EVENT_BACK, edge(), Protocol.GESTURE_ENDED, 1f);
        }
        return fromGesture;
    }
}
