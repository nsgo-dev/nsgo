package android.graphics;

public class Paint {
    public static final int ANTI_ALIAS_FLAG = 1;

    public Paint() {}

    public Paint(int flags) {}

    public void setColor(int color) {}

    public Shader setShader(Shader shader) {
        return shader;
    }

    public Xfermode setXfermode(Xfermode xfermode) {
        return xfermode;
    }
}
