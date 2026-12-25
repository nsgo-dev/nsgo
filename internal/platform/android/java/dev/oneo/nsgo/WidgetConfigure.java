package dev.oneo.nsgo;

import android.app.Activity;
import android.appwidget.AppWidgetManager;
import android.appwidget.AppWidgetProviderInfo;
import android.content.Intent;
import android.content.pm.ActivityInfo;
import android.content.pm.PackageManager;
import android.os.Bundle;
import android.util.TypedValue;
import android.view.View;
import android.widget.Button;
import android.widget.LinearLayout;
import android.widget.RadioButton;
import android.widget.RadioGroup;
import android.widget.ScrollView;
import android.widget.TextView;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.File;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.util.HashMap;
import java.util.Locale;
import java.util.Map;

/**
 * The configuration activity of App Widgets whose kind has parameters: the launcher starts it as the user adds a widget, and from Android 12 as they reconfigure one. It lists each parameter's options, which package widget's SetOptions wrote to the kind's directory, and keeps what the user picks for AppWidgets, without starting Go.
 */
public final class WidgetConfigure extends Activity {
    private int id = AppWidgetManager.INVALID_APPWIDGET_ID;
    private final JSONObject picked = new JSONObject();

    @Override protected void onCreate(Bundle state) {
        super.onCreate(state);
        Intent intent = getIntent();
        if (intent != null) id = intent.getIntExtra(AppWidgetManager.EXTRA_APPWIDGET_ID, AppWidgetManager.INVALID_APPWIDGET_ID);
        // A widget whose configuration is cancelled is not added.
        setResult(RESULT_CANCELED, result());
        try {
            if (!show()) finish();
        } catch (Exception error) {
            android.util.Log.w("nsgo", "widgets: configure " + id, error);
            finish();
        }
    }

    /** Shows the parameters that have options; false when the activity has nothing to show. */
    private boolean show() throws Exception {
        if (id == AppWidgetManager.INVALID_APPWIDGET_ID) return false;
        AppWidgetProviderInfo info = AppWidgetManager.getInstance(this).getAppWidgetInfo(id);
        if (info == null || !info.provider.getPackageName().equals(getPackageName())) return false;
        ActivityInfo receiver = getPackageManager().getReceiverInfo(info.provider, PackageManager.GET_META_DATA);
        String kind = receiver.metaData == null ? null : receiver.metaData.getString("dev.oneo.nsgo.widget.kind");
        if (!AppWidgets.validKind(kind)) return false;
        JSONArray parameters = new JSONArray(receiver.metaData.getString(AppWidgets.PARAMETERS, "[]"));
        JSONObject current = AppWidgets.configuration(this, id);
        File dir = AppWidgets.kindDir(this, kind);
        int pad = dp(16);
        LinearLayout list = new LinearLayout(this);
        list.setOrientation(LinearLayout.VERTICAL);
        list.setPadding(pad, pad, pad, pad);
        for (int i = 0; i < parameters.length(); i++) {
            JSONObject parameter = parameters.getJSONObject(i);
            String name = parameter.getString("name");
            JSONArray options = options(dir, name);
            if (options.length() == 0) continue;
            TextView header = new TextView(this);
            header.setText(localized(parameter.optJSONObject("title"), name));
            header.setTextAppearance(android.R.style.TextAppearance_DeviceDefault_Medium);
            header.setPadding(0, list.getChildCount() == 0 ? 0 : pad, 0, dp(4));
            list.addView(header);
            RadioGroup group = new RadioGroup(this);
            Map<Integer, String> ids = new HashMap<>();
            String selected = options.getJSONObject(0).getString("id");
            for (int j = 0; j < options.length(); j++) {
                if (options.getJSONObject(j).getString("id").equals(current.optString(name))) selected = current.optString(name);
            }
            for (int j = 0; j < options.length(); j++) {
                JSONObject option = options.getJSONObject(j);
                RadioButton button = new RadioButton(this);
                button.setId(View.generateViewId());
                button.setText(option.optString("title", option.getString("id")));
                button.setMinHeight(dp(48));
                group.addView(button);
                ids.put(button.getId(), option.getString("id"));
                if (option.getString("id").equals(selected)) group.check(button.getId());
            }
            picked.put(name, selected);
            group.setOnCheckedChangeListener((g, checked) -> {
                try { picked.put(name, ids.get(checked)); } catch (Exception impossible) { }
            });
            list.addView(group);
        }
        if (picked.length() == 0) {
            if (android.os.Build.VERSION.SDK_INT >= 31) {
                // The app has written no options yet: the widget shows the kind's timeline until the user reconfigures it.
                save();
                return true;
            }
            // Before Android 12 a placed widget cannot be reconfigured, so it is not added: the app opens to write its options, and the user adds the widget again.
            Intent launch = getPackageManager().getLaunchIntentForPackage(getPackageName());
            if (launch != null) startActivity(launch);
            return false;
        }
        Button done = new Button(this);
        done.setText(android.R.string.ok);
        done.setOnClickListener(v -> save());
        LinearLayout.LayoutParams end = new LinearLayout.LayoutParams(LinearLayout.LayoutParams.WRAP_CONTENT, LinearLayout.LayoutParams.WRAP_CONTENT);
        end.gravity = android.view.Gravity.END;
        end.topMargin = pad;
        list.addView(done, end);
        ScrollView scroll = new ScrollView(this);
        scroll.setFitsSystemWindows(true);
        scroll.addView(list);
        setContentView(scroll);
        return true;
    }

    private void save() {
        AppWidgets.configure(this, id, picked);
        setResult(RESULT_OK, result());
        finish();
    }

    private Intent result() { return new Intent().putExtra(AppWidgetManager.EXTRA_APPWIDGET_ID, id); }

    private int dp(float value) {
        return Math.round(TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, value, getResources().getDisplayMetrics()));
    }

    /** The options SetOptions wrote for a parameter, in its order. */
    static JSONArray options(File dir, String name) {
        try {
            File file = new File(dir, "options-" + name + ".json");
            if (file.length() > 4 * 1024 * 1024) return new JSONArray();
            JSONObject options = new JSONObject(new String(Files.readAllBytes(file.toPath()), StandardCharsets.UTF_8));
            JSONArray list = options.optInt("v", 0) == 1 ? options.optJSONArray("options") : null;
            return list == null ? new JSONArray() : list;
        } catch (Exception missing) { return new JSONArray(); }
    }

    /** A title in the language closest to the device's, by BCP 47 tag with subtags dropped from the end, then the default "". */
    static String localized(JSONObject titles, String fallback) {
        if (titles == null) return fallback;
        String tag = Locale.getDefault().toLanguageTag();
        while (!tag.isEmpty()) {
            if (titles.has(tag)) return titles.optString(tag, fallback);
            int dash = tag.lastIndexOf('-');
            tag = dash < 0 ? "" : tag.substring(0, dash);
        }
        String title = titles.optString("", "");
        return title.isEmpty() ? fallback : title;
    }
}
