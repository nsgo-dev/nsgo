package android.graphics;

import java.awt.geom.AffineTransform;

public class Matrix {
    public static final int MSCALE_X = 0;
    public static final int MSKEW_X = 1;
    public static final int MTRANS_X = 2;
    public static final int MSKEW_Y = 3;
    public static final int MSCALE_Y = 4;
    public static final int MTRANS_Y = 5;

    private final float[] m = {1, 0, 0, 0, 1, 0, 0, 0, 1};

    public Matrix() {}

    public Matrix(Matrix src) {
        if (src != null) set(src);
    }

    public void set(Matrix src) {
        System.arraycopy(src.m, 0, m, 0, 9);
    }

    public void getValues(float[] values) {
        System.arraycopy(m, 0, values, 0, 9);
    }

    public void setValues(float[] values) {
        System.arraycopy(values, 0, m, 0, 9);
    }

    public void preTranslate(float dx, float dy) {
        Matrix t = new Matrix();
        t.m[2] = dx;
        t.m[5] = dy;
        preConcat(t);
    }

    public void preScale(float sx, float sy) {
        Matrix s = new Matrix();
        s.m[0] = sx;
        s.m[4] = sy;
        preConcat(s);
    }

    public void setScale(float sx, float sy) {
        m[0] = sx; m[1] = 0; m[2] = 0;
        m[3] = 0; m[4] = sy; m[5] = 0;
        m[6] = 0; m[7] = 0; m[8] = 1;
    }

    public void postTranslate(float dx, float dy) {
        m[2] += dx;
        m[5] += dy;
    }

    public void postConcat(Matrix o) {
        float[] n = new float[9];
        for (int r = 0; r < 3; r++) {
            for (int c = 0; c < 3; c++) {
                n[r * 3 + c] = o.m[r * 3] * m[c] + o.m[r * 3 + 1] * m[3 + c] + o.m[r * 3 + 2] * m[6 + c];
            }
        }
        System.arraycopy(n, 0, m, 0, 9);
    }

    public void preRotate(float degrees) {
        double rad = Math.toRadians(degrees);
        float c = (float) Math.cos(rad), s = (float) Math.sin(rad);
        Matrix r = new Matrix();
        r.m[0] = c; r.m[1] = -s;
        r.m[3] = s; r.m[4] = c;
        preConcat(r);
    }

    public void preRotate(float degrees, float px, float py) {
        preTranslate(px, py);
        preRotate(degrees);
        preTranslate(-px, -py);
    }

    public void preConcat(Matrix o) {
        float[] n = new float[9];
        for (int r = 0; r < 3; r++) {
            for (int c = 0; c < 3; c++) {
                n[r * 3 + c] = m[r * 3] * o.m[c] + m[r * 3 + 1] * o.m[3 + c] + m[r * 3 + 2] * o.m[6 + c];
            }
        }
        System.arraycopy(n, 0, m, 0, 9);
    }

    public boolean invert(Matrix inverse) {
        float det = m[0] * m[4] - m[1] * m[3];
        if (Math.abs(det) < 1e-12f) return false;
        float inv = 1f / det;
        float a = m[4] * inv;
        float b = -m[1] * inv;
        float c = (m[1] * m[5] - m[2] * m[4]) * inv;
        float d = -m[3] * inv;
        float e = m[0] * inv;
        float f = (m[2] * m[3] - m[0] * m[5]) * inv;
        inverse.m[0] = a; inverse.m[1] = b; inverse.m[2] = c;
        inverse.m[3] = d; inverse.m[4] = e; inverse.m[5] = f;
        inverse.m[6] = 0; inverse.m[7] = 0; inverse.m[8] = 1;
        return true;
    }

    public void mapPoints(float[] dst, int dstIndex, float[] src, int srcIndex, int pointCount) {
        for (int i = 0; i < pointCount; i++) {
            float x = src[srcIndex + i * 2], y = src[srcIndex + i * 2 + 1];
            dst[dstIndex + i * 2] = m[0] * x + m[1] * y + m[2];
            dst[dstIndex + i * 2 + 1] = m[3] * x + m[4] * y + m[5];
        }
    }

    public void mapVectors(float[] vecs) {
        for (int i = 0; i + 1 < vecs.length; i += 2) {
            float x = vecs[i], y = vecs[i + 1];
            vecs[i] = m[0] * x + m[1] * y;
            vecs[i + 1] = m[3] * x + m[4] * y;
        }
    }

    public float mapRadius(float radius) {
        float[] v = {radius, 0, 0, radius};
        mapVectors(v);
        float d1 = (float) Math.hypot(v[0], v[1]);
        float d2 = (float) Math.hypot(v[2], v[3]);
        return (d1 + d2) * 0.5f;
    }

    public boolean rectStaysRect() {
        return m[1] == 0f && m[3] == 0f;
    }

    public boolean mapRect(RectF dst, RectF src) {
        float[] pts = {src.left, src.top, src.right, src.top, src.right, src.bottom, src.left, src.bottom};
        mapPoints(pts, 0, pts, 0, 4);
        float minX = pts[0], maxX = pts[0], minY = pts[1], maxY = pts[1];
        for (int i = 2; i < 8; i += 2) {
            minX = Math.min(minX, pts[i]);
            maxX = Math.max(maxX, pts[i]);
            minY = Math.min(minY, pts[i + 1]);
            maxY = Math.max(maxY, pts[i + 1]);
        }
        dst.set(minX, minY, maxX, maxY);
        return rectStaysRect();
    }

    public AffineTransform toAffineTransform() {
        return new AffineTransform(m[0], m[3], m[1], m[4], m[2], m[5]);
    }
}
