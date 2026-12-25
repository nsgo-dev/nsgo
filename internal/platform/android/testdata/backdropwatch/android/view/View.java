package android.view;

import android.graphics.Matrix;

public class View {
    public static final int VISIBLE = 0;
    public static final int GONE = 8;

    public ViewParent parent;
    public View root;
    public int winX, winY, width, height;
    public int visibility = VISIBLE;
    public final Matrix matrix = new Matrix();

    public View() {}

    public View(int x, int y, int w, int h) {
        winX = x;
        winY = y;
        width = w;
        height = h;
    }

    public ViewParent getParent() {
        return parent;
    }

    public View getRootView() {
        if (root != null) return root;
        View v = this;
        while (v.parent instanceof View) v = (View) v.parent;
        return v;
    }

    public void getLocationInWindow(int[] out) {
        out[0] = winX;
        out[1] = winY;
    }

    public Matrix getMatrix() {
        return matrix;
    }

    public int getWidth() {
        return width;
    }

    public int getHeight() {
        return height;
    }

    public int getVisibility() {
        return visibility;
    }
}
