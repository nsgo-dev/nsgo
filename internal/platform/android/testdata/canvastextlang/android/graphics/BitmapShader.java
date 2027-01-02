package android.graphics;

public class BitmapShader extends Shader {
    public final Bitmap bitmap;

    public BitmapShader(Bitmap bitmap, TileMode tileX, TileMode tileY) {
        this.bitmap = bitmap;
    }
}
