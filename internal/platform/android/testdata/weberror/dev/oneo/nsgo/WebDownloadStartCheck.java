package dev.oneo.nsgo;

import android.content.Context;
import android.webkit.WebView;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.File;
import java.io.IOException;
import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.function.Consumer;

/**
 * Downloads http, data: and blob: URLs in a WebNode whose app decides where each goes: nothing is requested or written before the decision, an empty path drops the download, and one the view's end leaves undecided stays unwritten. Reads the directory to save in and the server's URL, and writes the requests and the downloads' events as the app gets them.
 */
public final class WebDownloadStartCheck {
    private static final List<String> requests = new ArrayList<>(), events = new ArrayList<>();
    private static File dir;
    private static String server;

    public static void main(String[] args) throws Exception {
        DataInputStream in = new DataInputStream(System.in);
        dir = new File(Protocol.readString(in));
        server = Protocol.readString(in);

        // Without a directory or a say in it, downloads are dropped, as before.
        WebNode plain = node(false);
        download(plain, server + "/ignored", "text/plain", 5);
        check(requests.isEmpty() && events.isEmpty(), "a view that saves nothing told of a download");

        WebNode node = node(true);
        download(node, server + "/file", "text/plain", 5);
        check(requests.size() == 1 && events.isEmpty(), "the app was not asked first: " + requests + events);
        File file = new File(dir, "chosen.txt");
        Files.write(file.toPath(), "older".getBytes(StandardCharsets.UTF_8));
        node.decideDownload(id(0), file.getPath());
        finished(2);
        saved(file, "hello");
        node.decideDownload(id(0), new File(dir, "twice.txt").getPath());

        download(node, server + "/dropped", "text/plain", 0);
        node.decideDownload(id(1), "");
        node.decideDownload(id(1), new File(dir, "dropped.txt").getPath());

        download(node, server + "/file", "text/plain", 5);
        node.decideDownload(id(2), new File(new File(dir, "missing"), "a.txt").getPath());
        finished(4);

        download(node, "data:text/plain;base64,ZGF0YQ==", "text/plain", 0);
        check(requests.size() == 3, "a data: download asked before the page named it");
        node.view.lastEvaluatedCallback.onReceiveValue("\"notes.txt\"");
        check(requests.size() == 4, "a data: download did not ask");
        node.decideDownload(id(3), new File(dir, "data.txt").getPath());
        finished(6);
        saved(new File(dir, "data.txt"), "data");

        download(node, "blob:https://app.example/1", "", 0);
        check(requests.size() == 4, "a blob: download asked before the page gave its bytes");
        answerBlob(node, "YmxvYnM=", "blob.bin", "application/octet-stream");
        check(requests.size() == 5, "a blob: download did not ask");
        // The page leaves while the app is still deciding.
        node.view.client.onPageStarted(node.view, "https://app.example/next", null);
        node.decideDownload(id(4), new File(dir, "blob.bin").getPath());
        finished(8);
        saved(new File(dir, "blob.bin"), "blobs");

        download(node, "ftp://app.example/a", "", 0);
        check(requests.size() == 5 && events.size() == 9, "a download no web view saves asked, or told nothing");

        download(node, server + "/late", "text/plain", 5);
        node.destroy();
        node.decideDownload(id(5), new File(dir, "late.txt").getPath());
        check(events.size() == 9, "a view that is gone went on with its download: " + events);

        String[] left = dir.list();
        Arrays.sort(left);
        check(Arrays.equals(left, new String[] {"blob.bin", "chosen.txt", "data.txt"}), "files left: " + Arrays.toString(left));

        DataOutputStream out = new DataOutputStream(System.out);
        for (List<String> list : Arrays.asList(requests, events)) {
            out.writeInt(list.size());
            for (String data : list) Protocol.writeString(out, data);
        }
        out.flush();
    }

    private static WebNode node(boolean downloadStart) throws IOException {
        WebNode node = new WebNode(new Context(), new WebNode.Reporter() {
            @Override
            public void report(int kind, String text, WebNode.Navigation navigation) {}

            @Override
            public void error(String text, WebNode.Navigation navigation, String domain, int code) {}

            @Override
            public void message(String data, String url) {}

            @Override
            public void download(String data) {
                synchronized (events) {
                    events.add(data);
                    events.notifyAll();
                }
            }

            @Override
            public void downloadStart(String data) {
                requests.add(data);
            }

            @Override
            public void askPermissions(String[] permissions, Consumer<Boolean> answer) {
                answer.accept(false);
            }
        });
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        DataOutputStream d = new DataOutputStream(bytes);
        Protocol.writeString(d, "https://app.example/");
        for (int i = 0; i < 6; i++) Protocol.writeString(d, ""); // html, baseURL, injected, injectedBefore, userAgent, userAgentSuffix
        d.writeByte(0);
        for (int i = 0; i < 3; i++) Protocol.writeString(d, ""); // hosts, schemes, downloadDir
        d.writeInt(0); // headerCount
        d.writeByte(downloadStart ? 1 << 2 : 0);
        node.configure(new DataInputStream(new ByteArrayInputStream(bytes.toByteArray())), true, null, 0, 0);
        return node;
    }

    private static void download(WebNode node, String url, String mimetype, long length) {
        WebView view = node.view;
        view.downloads.onDownloadStart(url, "Agent/1", "", mimetype, length);
    }

    private static void answerBlob(WebNode node, String base64, String name, String type) throws Exception {
        String script = node.view.lastEvaluatedScript;
        int end = script.lastIndexOf("\");"), start = script.lastIndexOf('"', end - 1) + 1;
        Object blobs = node.view.jsInterfaces.get("nsgoBlobs");
        Method answer = blobs.getClass().getMethod("answer", String.class, String.class, String.class, String.class, String.class);
        answer.setAccessible(true);
        answer.invoke(blobs, script.substring(start, end), base64, name, type, "");
    }

    private static String id(int request) {
        String data = requests.get(request), key = "\"id\":\"";
        int start = data.indexOf(key) + key.length();
        return data.substring(start, data.indexOf('"', start));
    }

    private static void finished(int count) throws InterruptedException {
        long deadline = System.nanoTime() + 30_000_000_000L;
        synchronized (events) {
            while (events.size() < count) {
                long left = (deadline - System.nanoTime()) / 1_000_000;
                if (left <= 0) throw new AssertionError("waited for " + count + " download events, got " + events);
                events.wait(left);
            }
        }
    }

    private static void saved(File file, String want) throws IOException {
        String got = Files.readString(file.toPath(), StandardCharsets.UTF_8);
        check(got.equals(want), file.getName() + " holds " + got + ", want " + want);
    }

    private static void check(boolean ok, String message) {
        if (!ok) throw new AssertionError(message);
    }
}
