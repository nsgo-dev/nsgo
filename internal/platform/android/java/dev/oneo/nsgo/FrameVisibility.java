package dev.oneo.nsgo;

import android.graphics.Rect;
import android.view.View;
import android.view.ViewTreeObserver;

/** Scroll and transform changes can expose a stationary view without triggering onVisibilityChanged. Watch only while work is pending. */
final class FrameVisibility implements ViewTreeObserver.OnPreDrawListener, View.OnAttachStateChangeListener {
    interface Listener {
        void visible(boolean visible);
    }

    private final View view;
    private final Rect bounds = new Rect();
    private final Listener listener;
    private final boolean moving;
    private ViewTreeObserver observer;
    private boolean watching, visible;

    FrameVisibility(View view, Listener listener) {
        this(view, false, listener);
    }

    FrameVisibility(View view, boolean moving, Listener listener) {
        this.view = view;
        this.moving = moving;
        this.listener = listener;
    }

    boolean inWindow() {
        if (view.getWindowVisibility() != View.VISIBLE || !view.isShown()) return false;
        if (view.getGlobalVisibleRect(bounds)) return true;
        return moving && view.getParent() instanceof View && ((View) view.getParent()).getGlobalVisibleRect(bounds);
    }

    void watch() {
        if (watching) return;
        watching = true;
        view.addOnAttachStateChangeListener(this);
        if (view.isAttachedToWindow()) onViewAttachedToWindow(view);
        if (watching && !visible) listener.visible(false);
    }

    void stop() {
        if (!watching) return;
        watching = false;
        view.removeOnAttachStateChangeListener(this);
        detach();
    }

    private void detach() {
        if (observer != null && observer.isAlive()) observer.removeOnPreDrawListener(this);
        observer = null;
        visible = false;
    }

    @Override public void onViewAttachedToWindow(View v) {
        observer = v.getViewTreeObserver();
        observer.addOnPreDrawListener(this);
        onPreDraw();
    }

    @Override public void onViewDetachedFromWindow(View v) {
        if (visible) listener.visible(false);
        detach();
    }

    @Override public boolean onPreDraw() {
        if (watching) {
            boolean now = inWindow();
            if (now != visible) {
                visible = now;
                listener.visible(now);
            }
        }
        return true;
    }
}
