package android.graphics;

import java.util.Arrays;

public class Matrix {
    public static final int MSCALE_X = 0, MSKEW_X = 1, MTRANS_X = 2;
    public static final int MSKEW_Y = 3, MSCALE_Y = 4, MTRANS_Y = 5;
    public static final int MPERSP_0 = 6, MPERSP_1 = 7, MPERSP_2 = 8;

    private final float[] values = {1, 0, 0, 0, 1, 0, 0, 0, 1};

    public boolean isIdentity() {
        return values[0] == 1 && values[1] == 0 && values[2] == 0
                && values[3] == 0 && values[4] == 1 && values[5] == 0
                && values[6] == 0 && values[7] == 0 && values[8] == 1;
    }

    public void getValues(float[] out) {
        System.arraycopy(values, 0, out, 0, 9);
    }

    public void set(Matrix src) {
        System.arraycopy(src.values, 0, values, 0, 9);
    }

    public void reset() {
        values[0] = 1; values[1] = 0; values[2] = 0;
        values[3] = 0; values[4] = 1; values[5] = 0;
        values[6] = 0; values[7] = 0; values[8] = 1;
    }

    public void setTranslate(float dx, float dy) {
        reset();
        values[MTRANS_X] = dx;
        values[MTRANS_Y] = dy;
    }

    public void setScale(float sx, float sy) {
        reset();
        values[MSCALE_X] = sx;
        values[MSCALE_Y] = sy;
    }

    @Override
    public boolean equals(Object o) {
        if (!(o instanceof Matrix)) return false;
        return Arrays.equals(values, ((Matrix) o).values);
    }

    @Override
    public int hashCode() {
        return Arrays.hashCode(values);
    }
}
