package android.widget;

import android.content.Context;
import android.graphics.drawable.Drawable;
import android.view.View;

public class CompoundButton extends View {
    public interface OnCheckedChangeListener {
        void onCheckedChanged(CompoundButton buttonView, boolean isChecked);
    }

    private boolean checked;
    private OnCheckedChangeListener listener;

    public CompoundButton(Context context) { super(context); }

    public void setGravity(int g) {}
    public void setButtonDrawable(Drawable d) {}
    public boolean isChecked() { return checked; }
    public void setOnCheckedChangeListener(OnCheckedChangeListener l) { listener = l; }

    public void setChecked(boolean c) {
        if (checked != c) {
            checked = c;
            if (listener != null) listener.onCheckedChanged(this, checked);
        }
    }

    public void toggle() {
        setChecked(!checked);
    }
}
