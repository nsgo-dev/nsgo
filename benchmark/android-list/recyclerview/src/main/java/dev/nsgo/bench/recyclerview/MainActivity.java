package dev.nsgo.bench.recyclerview;

import android.app.Activity;
import android.graphics.Color;
import android.graphics.Rect;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.os.Bundle;
import android.util.TypedValue;
import android.view.View;
import android.view.ViewGroup;
import android.widget.LinearLayout;
import android.widget.TextView;

import androidx.recyclerview.widget.LinearLayoutManager;
import androidx.recyclerview.widget.RecyclerView;

/** The list frame-pacing case on RecyclerView: the same 1,000 variable-height rows, look and edge-to-edge window as the NSGo app (../nsgo/main.go). */
public final class MainActivity extends Activity {
    static final int ROWS = 1000;
    static final String[] CLAUSES = {
        "Recycled rows change line count dynamically as items scroll into the viewport.",
        "Fast flings and immediate direction reversals stress layout measurement, text shaping, and native view reuse.",
        "Android 60 Hz and 120 Hz frame pacing depends on keeping Go commits, pipe IPC, Java UI work, and GPU submission within one vsync.",
        "Variable-height text paragraphs avoid uniform slot geometry and require accurate prefix-sum height updates.",
        "Comparing NSGo against native RecyclerView and NSH isolates engine, IPC, and platform rendering overhead.",
        "Consistent datasets allow reproducible P50, P95, and P99 frame-interval and jank checks across hardware profiles.",
    };

    /** Row i's paragraph: 1 to 6 clauses, rotating through the list. */
    static String body(int i) {
        int n = i % CLAUSES.length + 1;
        StringBuilder b = new StringBuilder();
        for (int j = 0; j < n; j++) {
            if (j > 0) b.append(' ');
            b.append(CLAUSES[(i + j) % CLAUSES.length]);
        }
        return b.toString();
    }

    float density;

    int dp(float v) {
        return Math.round(v * density);
    }

    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        density = getResources().getDisplayMetrics().density;
        getWindow().setDecorFitsSystemWindows(false);
        getWindow().setStatusBarColor(Color.TRANSPARENT);
        getWindow().setNavigationBarColor(Color.TRANSPARENT);
        getWindow().setNavigationBarContrastEnforced(false);

        RecyclerView list = new RecyclerView(this);
        list.setBackgroundColor(0xfff8fafc);
        list.setPadding(dp(16), dp(12), dp(16), dp(12));
        list.setClipToPadding(false);
        list.setLayoutManager(new LinearLayoutManager(this));
        list.addItemDecoration(new RecyclerView.ItemDecoration() {
            @Override
            public void getItemOffsets(Rect out, View view, RecyclerView parent, RecyclerView.State s) {
                if (parent.getChildAdapterPosition(view) > 0) out.top = dp(8);
            }
        });
        list.setAdapter(new Adapter());
        setContentView(list);
    }

    final class Holder extends RecyclerView.ViewHolder {
        final TextView title, count, body;

        Holder(LinearLayout row, TextView title, TextView count, TextView body) {
            super(row);
            this.title = title;
            this.count = count;
            this.body = body;
        }
    }

    TextView text(float size, int color) {
        TextView t = new TextView(MainActivity.this);
        t.setTextSize(TypedValue.COMPLEX_UNIT_DIP, size);
        t.setTextColor(color);
        t.setIncludeFontPadding(false);
        return t;
    }

    final class Adapter extends RecyclerView.Adapter<Holder> {
        @Override
        public int getItemCount() {
            return ROWS;
        }

        @Override
        public Holder onCreateViewHolder(ViewGroup parent, int type) {
            GradientDrawable card = new GradientDrawable();
            card.setColor(Color.WHITE);
            card.setCornerRadius(dp(10));
            card.setStroke(dp(1), 0xffe2e8f0);

            LinearLayout row = new LinearLayout(MainActivity.this);
            row.setOrientation(LinearLayout.VERTICAL);
            row.setPadding(dp(12), dp(12), dp(12), dp(12));
            row.setBackground(card);
            row.setLayoutParams(new RecyclerView.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

            LinearLayout header = new LinearLayout(MainActivity.this);
            header.setOrientation(LinearLayout.HORIZONTAL);
            TextView title = text(15, 0xff0f172a);
            title.setTypeface(Typeface.create(Typeface.DEFAULT, 600, false));
            header.addView(title, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
            TextView count = text(12, 0xff64748b);
            header.addView(count, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT));
            row.addView(header, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

            TextView body = text(14, 0xff334155);
            body.setLineHeight(dp(20));
            LinearLayout.LayoutParams bodyParams = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
            bodyParams.topMargin = dp(4);
            row.addView(body, bodyParams);
            return new Holder(row, title, count, body);
        }

        @Override
        public void onBindViewHolder(Holder h, int i) {
            h.title.setText("Row " + i);
            h.count.setText((i % CLAUSES.length + 1) + " clauses");
            h.body.setText(body(i));
        }
    }
}
