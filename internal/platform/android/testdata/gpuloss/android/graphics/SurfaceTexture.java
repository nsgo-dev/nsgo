package android.graphics;

public final class SurfaceTexture {
    public boolean released;
    public int bufferWidth, bufferHeight;
    public void release() { released = true; }
    public void setDefaultBufferSize(int width, int height) { bufferWidth = width; bufferHeight = height; }
}
