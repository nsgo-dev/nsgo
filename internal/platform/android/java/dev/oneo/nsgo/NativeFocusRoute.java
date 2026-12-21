package dev.oneo.nsgo;

/**
 * Which focusing native element holds the window's keyboard focus, in its view or, handed, in views of its own
 * (NsgoFocusable, NsgoComponent.focus), and what each move of the focus asks of it. NsgoView feeds it the window's
 * focus moves and carries out what Host is asked.
 */
final class NativeFocusRoute<N> {
    /** Tab's directions: android.view.View.FOCUS_FORWARD and FOCUS_BACKWARD. */
    static final int FORWARD = 2, BACKWARD = 1;

    interface Host<N> {
        /** n's element takes the engine's focus. */
        void focused(N n);

        /** n's component blurs; with report, its element reports the blur. */
        void blurred(N n, boolean report);

        /** On the next turn, n's component is asked to move the focus into a view of its own. */
        void hand(N n, int direction);

        /** The focus moves on to the stop after n's view, or with backward before it. */
        void beside(N n, boolean backward);
    }

    private final Host<N> host;
    private N holder;
    private boolean handed;

    NativeFocusRoute(Host<N> host) {
        this.host = host;
    }

    N holder() {
        return holder;
    }

    /**
     * The window's focus moved into to's view (null for none of a focusing element), onView when to its view itself, by
     * a Tab in direction (FORWARD or BACKWARD), 0 for a touch or a request. Its component blurs if it left one; reaching
     * an element's view hands the focus in, and reaching a view of its own first, as a touch or Shift+Tab does, gives its
     * element the focus.
     */
    void moved(N to, boolean onView, int direction) {
        if (holder != null && holder != to) {
            N was = holder;
            holder = null;
            handed = false;
            host.blurred(was, true);
        }
        if (to == null) return;
        if (holder == to) {
            if (onView && handed && direction != 0) {
                // Tab came back from the component's own views to its view, as Android's search may order them: on past it.
                host.beside(to, direction == BACKWARD);
            } else if (onView && handed) {
                // Ref.Focus gave the view the focus again: the component hands it in again.
                handed = false;
                host.hand(to, 0);
            }
            return;
        }
        holder = to;
        handed = !onView;
        host.focused(to);
        if (onView || direction != 0) host.hand(to, direction);
    }

    /** n's component was asked to hand the focus in, and it is now inOwn, in a view of its own. */
    void handedIn(N n, boolean inOwn) {
        if (holder == n) handed = inOwn;
    }

    /** n's component goes: it blurs, with no report, if it holds the focus. */
    void gone(N n) {
        if (holder != n) return;
        holder = null;
        handed = false;
        host.blurred(n, false);
    }
}
