package android.graphics;

/** Records into a canvas of its own. */
public final class RenderNode {
    public RenderEffect effect;
    public Canvas recorded;

    public RenderNode(String name) {}

    public boolean setPosition(int left, int top, int right, int bottom) { return true; }
    public boolean setClipToBounds(boolean clip) { return true; }
    public boolean setRenderEffect(RenderEffect effect) { this.effect = effect; return true; }
    public Canvas beginRecording() { return recorded = new Canvas(); }
    public void endRecording() {}
}
