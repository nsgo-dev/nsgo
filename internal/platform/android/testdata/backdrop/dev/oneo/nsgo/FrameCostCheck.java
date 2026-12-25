package dev.oneo.nsgo;

import android.content.Context;
import android.view.View;
import java.util.ArrayList;
import java.util.List;

class CanvasNode extends View {
    CanvasNode() { super("canvas", 10, 10, 60, 60); }
}

class ImageNode extends View {
    ImageNode() { super("image", 0, 0, 100, 100); }
}

public class FrameCostCheck {
    public static void main(String[] args) {
        Context context = new Context();
        BoundedLayout outer = new BoundedLayout(context) {};
        BoundedLayout inner = new BoundedLayout(context) {};
        CanvasNode canvas = new CanvasNode();
        outer.addView(inner);
        inner.addView(canvas);
        if (!outer.clipChildren || !inner.clipChildren) throw new AssertionError("bounded content not clipped");
        canvas.matrix.setScale(2, 2);
        inner.onDescendantInvalidated(canvas, canvas);
        if (outer.clipChildren || inner.clipChildren) throw new AssertionError("scaled overflow clipped");
        canvas.matrix.reset();
        inner.onDescendantInvalidated(canvas, canvas);
        if (!outer.clipChildren || !inner.clipChildren) throw new AssertionError("clip not restored");
        Box.bleeding.add(canvas);
        inner.onDescendantInvalidated(canvas, canvas);
        if (outer.clipChildren || inner.clipChildren) throw new AssertionError("outer decoration clipped");
        inner.removeAllViews();
        if (!outer.clipChildren || !inner.clipChildren) throw new AssertionError("removed child still counted");
        for (View view : new View[]{canvas, new ImageNode(), inner}) {
            List<Boolean> changes = new ArrayList<>();
            view.onScreen = false;
            FrameVisibility active = new FrameVisibility(view, changes::add);
            active.watch();
            view.tree.listener.onPreDraw();
            view.onScreen = true;
            view.tree.listener.onPreDraw();
            view.tree.listener.onPreDraw();
            view.attachment.onViewDetachedFromWindow(view);
            if (!changes.equals(List.of(false, true, false))) throw new AssertionError("window changes " + changes);
            active.stop();
            if (view.tree.listener != null || view.attachment != null) throw new AssertionError("listener outlived work");
        }
    }
}
