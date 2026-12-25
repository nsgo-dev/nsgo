package android.webkit;

import android.view.View;

public class WebChromeClient {
    public interface CustomViewCallback {
        void onCustomViewHidden();
    }

    public void onPermissionRequest(PermissionRequest request) {}

    public void onPermissionRequestCanceled(PermissionRequest request) {}

    public void onShowCustomView(View view, CustomViewCallback callback) {}

    public void onHideCustomView() {}
}
