package dev.oneo.nsgo;

import android.view.View;

class ImageNode extends View {
    boolean playing;

    ImageNode(int x, int y, int w, int h) {
        super(x, y, w, h);
    }

    boolean playsAnimation() {
        return playing;
    }
}
