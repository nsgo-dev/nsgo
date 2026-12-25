package dev.oneo.nsgo;

import android.view.View;
import android.view.ViewGroup;

/**
 * Host JVM test covering {@link BackdropWatch}: bounded/unbounded invalidations,
 * self/descendant filtering, move/resize/matrix detection, scaled ancestor
 * fallback, animated-image and ripple fallbacks, and window isolation.
 */
public final class BackdropWatchCheck {
    private static void check(String msg, boolean ok) {
        if (!ok) throw new AssertionError(msg);
    }

    public static void main(String[] args) {
        Ripple.animating = false;

        ViewGroup windowRoot = new ViewGroup(0, 0, 1080, 2400);
        ViewGroup observer = new ViewGroup(0, 0, 1080, 2400);
        windowRoot.addView(observer);

        ImageNode behindImage = new ImageNode(0, 0, 300, 300);
        View farLeaf = new View(600, 600, 50, 50);
        View nearLeaf = new View(120, 120, 50, 50);
        ViewGroup scaledGroup = new ViewGroup(500, 500, 100, 100);
        scaledGroup.matrix.setScale(2f, 2f);
        View scaledLeaf = new View(600, 600, 40, 40);
        scaledGroup.addView(scaledLeaf);

        ViewGroup shaderHost = new ViewGroup(100, 100, 100, 100);
        View hostChild = new View(110, 110, 20, 20);
        shaderHost.addView(hostChild);

        ImageNode frontImage = new ImageNode(100, 100, 100, 100);
        frontImage.playing = true;

        observer.addView(behindImage);
        observer.addView(farLeaf);
        observer.addView(nearLeaf);
        observer.addView(scaledGroup);
        observer.addView(shaderHost);
        observer.addView(frontImage);

        BackdropWatch watch = new BackdropWatch(shaderHost, observer);
        check("not watching before start", !BackdropWatch.any());
        watch.ensureStarted(shaderHost);
        check("watching after start", BackdropWatch.any());
        check("initially due", watch.due(120, 120, 10));

        // Taken clears due; animated image IN FRONT does not trigger live fallback.
        watch.taken(120, 120, 10);
        check("clean after taken", !watch.due(120, 120, 10));

        // ensureStarted on same attached view does not reset stale.
        watch.ensureStarted(shaderHost);
        check("ensureStarted preserves clean state", !watch.due(120, 120, 10));

        // Self and descendant invalidations are ignored.
        BackdropWatch.changed(observer, shaderHost, false);
        check("self invalidation ignored", !watch.due(120, 120, 10));
        BackdropWatch.changed(observer, hostChild, false);
        check("descendant invalidation ignored", !watch.due(120, 120, 10));

        // Bounded non-overlapping leaf does not mark stale.
        BackdropWatch.changed(observer, farLeaf, true);
        check("far bounded invalidation ignored", !watch.due(120, 120, 10));

        // Bounded overlapping leaf marks stale.
        BackdropWatch.changed(observer, nearLeaf, true);
        check("overlapping bounded invalidation marks due", watch.due(120, 120, 10));
        watch.taken(120, 120, 10);

        // Scaled ancestor makes bounded invalidation unbounded.
        BackdropWatch.changed(observer, scaledLeaf, true);
        check("scaled ancestor forces due", watch.due(120, 120, 10));
        watch.taken(120, 120, 10);

        // Different window invalidation does not affect this watch.
        ViewGroup otherWindow = new ViewGroup(0, 0, 500, 500);
        View otherView = new View(100, 100, 100, 100);
        otherWindow.addView(otherView);
        BackdropWatch.changed(otherWindow, otherView, false);
        check("other window invalidation ignored", !watch.due(120, 120, 10));

        // Unbounded invalidation in same window marks due.
        BackdropWatch.changed(observer, farLeaf, false);
        check("unbounded invalidation marks due", watch.due(120, 120, 10));
        watch.taken(120, 120, 10);

        // Host move, resize, or matrix change makes due.
        shaderHost.winX = 105;
        check("host move makes due", watch.due(120, 120, 10));
        watch.taken(120, 120, 10);
        check("host resize makes due", watch.due(130, 120, 10));
        shaderHost.matrix.setTranslate(3f, 0f);
        check("host matrix change makes due", watch.due(120, 120, 10));
        watch.taken(120, 120, 10);

        // Ripple animating forces due until settled.
        Ripple.animating = true;
        check("ripple animating forces due", watch.due(120, 120, 10));
        Ripple.animating = false;
        check("ripple settled clears due", !watch.due(120, 120, 10));

        // Animated image behind host forces live due.
        behindImage.playing = true;
        watch.taken(120, 120, 10);
        check("animated image behind forces due", watch.due(120, 120, 10));
        behindImage.playing = false;
        watch.taken(120, 120, 10);
        check("stopped image clears live", !watch.due(120, 120, 10));

        // Unobserved dialog window always falls back to due.
        ViewGroup dialogRoot = new ViewGroup(0, 0, 400, 400);
        View dialogHost = new View(10, 10, 100, 100);
        dialogRoot.addView(dialogHost);
        BackdropWatch dialogWatch = new BackdropWatch(dialogHost, observer);
        dialogWatch.ensureStarted(dialogHost);
        dialogWatch.taken(100, 100, 0);
        check("unobserved dialog window stays due", dialogWatch.due(100, 100, 0));

        watch.stop();
        dialogWatch.stop();
        check("no active watches after stop", !BackdropWatch.any());
        System.out.println("ok");
    }
}
