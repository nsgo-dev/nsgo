package dev.oneo.nsgo.embedhost;

import android.app.Activity;
import android.content.Intent;
import android.os.Bundle;
import android.util.Log;
import android.view.ViewGroup;
import android.widget.Button;
import android.widget.LinearLayout;
import dev.oneo.nsgo.NsgoEngine;
import dev.oneo.nsgo.NsgoView;
import java.text.DateFormat;
import java.util.Date;
import java.util.Map;

/**
 * Shows the app EngineService keeps running. The system may destroy and
 * recreate this activity, as it does on a rotation: the new one's view shows
 * the same app where it was. A second view, here or in another instance of
 * the activity, shows the app's shared state in a tree of its own.
 */
public class SharedEngineActivity extends Activity {
    private NsgoEngine engine;
    private LinearLayout column;
    private NsgoView app;
    private NsgoView second;
    private int sent;

    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        if (state != null) sent = state.getInt("sent");
        column = new LinearLayout(this);
        column.setOrientation(LinearLayout.VERTICAL);
        column.setFitsSystemWindows(true);
        LinearLayout bar = new LinearLayout(this);
        bar.addView(button("Send", () -> app.send("message", Map.of("text", "Message " + ++sent))));
        bar.addView(button("Second view", this::toggleSecond));
        bar.addView(button("New activity", () -> startActivity(new Intent(this, SharedEngineActivity.class))));
        bar.addView(button("End", () -> {
            // First, as the engine's end waits for the app's process on this thread.
            finishAffinity();
            EngineService.stop(this);
        }));
        column.addView(bar);
        engine = EngineService.start(this);
        app = show();
        setContentView(column);
    }

    /** Adds a view of the shared engine: the app's first surface where no other view shows it, else one of its own. */
    private NsgoView show() {
        NsgoView view = new NsgoView(this);
        // A launch parameter: only the view that starts the app's process sets it.
        view.setParams(Map.of("user", "Ada"));
        view.handle("time", (data, reply) ->
                reply.resolve(DateFormat.getTimeInstance(DateFormat.MEDIUM).format(new Date())));
        view.handle("tapped", (data, reply) -> Log.i("embedhost", "tapped " + data));
        view.setOpenUrlHandler(url -> url.startsWith("https://example.com/orders/"));
        view.setStoppedListener(reason -> {
            // The app ended by itself: its engine cannot start again.
            Log.w("embedhost", "the app stopped: " + reason);
            finish();
            EngineService.stop(this);
        });
        view.registerComponent("host.badge", MainActivity.Badge::new);
        view.attachToEngine(engine);
        column.addView(view, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));
        return view;
    }

    private void toggleSecond() {
        if (second == null) {
            second = show();
            return;
        }
        second.destroySurface();
        column.removeView(second);
        second = null;
    }

    private Button button(String label, Runnable press) {
        Button button = new Button(this);
        button.setText(label);
        button.setAllCaps(false);
        button.setOnClickListener(v -> press.run());
        return button;
    }

    @Override
    protected void onSaveInstanceState(Bundle state) {
        super.onSaveInstanceState(state);
        state.putInt("sent", sent);
    }

    @Override
    protected void onActivityResult(int request, int result, Intent data) {
        super.onActivityResult(request, result, data);
        app.activityResult(request, result, data);
        if (second != null) second.activityResult(request, result, data);
    }

    @Override
    protected void onDestroy() {
        // A further surface ends with its view; the first is only detached, for the next activity's view to take over.
        if (second != null) second.destroySurface();
        app.destroySurface();
        super.onDestroy();
    }
}
