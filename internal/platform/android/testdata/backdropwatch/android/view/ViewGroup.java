package android.view;

import java.util.ArrayList;

public class ViewGroup extends View implements ViewParent {
    private final ArrayList<View> children = new ArrayList<>();

    public ViewGroup() {}

    public ViewGroup(int x, int y, int w, int h) {
        super(x, y, w, h);
    }

    public void addView(View child) {
        child.parent = this;
        children.add(child);
    }

    public int getChildCount() {
        return children.size();
    }

    public View getChildAt(int index) {
        return children.get(index);
    }
}
