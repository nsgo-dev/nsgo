package android.graphics;

import java.awt.image.BufferedImage;
import java.nio.Buffer;
import java.nio.ByteBuffer;

public class Bitmap {
    public static final int DENSITY_NONE = 0;

    public enum Config { ARGB_8888, ALPHA_8 }

    public final BufferedImage image;
    public byte[] rawRGBA;

    private Bitmap(int width, int height, Config config) {
        int type = config == Config.ALPHA_8 ? BufferedImage.TYPE_BYTE_GRAY : BufferedImage.TYPE_INT_ARGB;
        this.image = new BufferedImage(Math.max(width, 1), Math.max(height, 1), type);
    }

    public static Bitmap createBitmap(int width, int height, Config config) {
        return new Bitmap(width, height, config);
    }

    public int getWidth() { return image.getWidth(); }
    public int getHeight() { return image.getHeight(); }
    public void setDensity(int density) {}

    public void copyPixelsFromBuffer(Buffer src) {
        ByteBuffer bb = (ByteBuffer) src;
        int w = image.getWidth(), h = image.getHeight();
        rawRGBA = new byte[w * h * 4];
        bb.get(rawRGBA);
        for (int y = 0; y < h; y++) {
            for (int x = 0; x < w; x++) {
                int i = (y * w + x) * 4;
                int r = rawRGBA[i] & 0xff, g = rawRGBA[i + 1] & 0xff, b = rawRGBA[i + 2] & 0xff, a = rawRGBA[i + 3] & 0xff;
                if (a > 0 && a < 255) {
                    r = Math.min(255, (r * 255 + a / 2) / a);
                    g = Math.min(255, (g * 255 + a / 2) / a);
                    b = Math.min(255, (b * 255 + a / 2) / a);
                }
                image.setRGB(x, y, (a << 24) | (r << 16) | (g << 8) | b);
            }
        }
    }

    public void copyPixelsToBuffer(Buffer dst) {
        ByteBuffer bb = (ByteBuffer) dst;
        int w = image.getWidth(), h = image.getHeight();
        for (int y = 0; y < h; y++) {
            for (int x = 0; x < w; x++) {
                int argb = image.getRGB(x, y);
                int a = (argb >>> 24) & 0xff;
                int r = ((argb >> 16) & 0xff) * a / 255;
                int g = ((argb >> 8) & 0xff) * a / 255;
                int b = (argb & 0xff) * a / 255;
                bb.put((byte) r).put((byte) g).put((byte) b).put((byte) a);
            }
        }
    }

    public void eraseColor(int color) {
        int w = image.getWidth(), h = image.getHeight();
        for (int y = 0; y < h; y++) {
            for (int x = 0; x < w; x++) {
                image.setRGB(x, y, color);
            }
        }
    }

    public int getPixel(int x, int y) { return image.getRGB(x, y); }
    public void recycle() {}
}
