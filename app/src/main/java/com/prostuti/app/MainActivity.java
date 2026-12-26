package com.prostuti.app;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.content.res.Configuration;
import android.graphics.Color;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.print.PrintAttributes;
import android.print.PrintManager;
import android.util.Base64;
import android.view.Gravity;
import android.view.View;
import android.view.Window;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import android.webkit.JavascriptInterface;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;

import com.google.firebase.messaging.FirebaseMessaging;

import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.io.PrintWriter;
import java.io.StringWriter;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

/**
 * Prostuti: hosts the offline web app (assets) in a WebView and gives it a
 * small native bridge for calling the Gemini and Groq APIs and the Prostuti server without browser CORS limits.
 */
public class MainActivity extends Activity {

    private static final String START_URL = "file:///android_asset/index.html";
    private static final String GEMINI_API = "https://generativelanguage.googleapis.com/";
    private static final String GROQ_API = "https://api.groq.com/";
    // The Prostuti website this build talks to (PROSTUTI_SERVER in app/build.gradle); only its /api/v1/ is reachable.
    private static final String SERVER = BuildConfig.SERVER_URL.replaceAll("/+$", "");
    private static final String SERVER_API = SERVER.startsWith("https://") ? SERVER + "/api/v1/" : "";

    private static final int REQ_SAVE = 41, REQ_OPEN = 42, REQ_PHONE = 43, REQ_NOTIFY = 44, REQ_IMAGE = 45, REQ_PDF = 46;
    private long pdfMost;               // the largest PDF the page asked for, in bytes
    private String pushUrl;              // the page a tapped notification asked to open
    private WebView web;
    private WebView printView;          // kept alive while Android prints it
    private String pendingSave;         // backup text waiting for the user to pick a file
    private FrameLayout root;
    private View statusView;
    private final ExecutorService pool = Executors.newFixedThreadPool(3);

    @SuppressLint({"SetJavaScriptEnabled", "AddJavascriptInterface"})
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        keepCrashes();
        pushUrl = getIntent() != null ? getIntent().getStringExtra("url") : null;

        boolean night = (getResources().getConfiguration().uiMode
                & Configuration.UI_MODE_NIGHT_MASK) == Configuration.UI_MODE_NIGHT_YES;
        int pageColor = night ? Color.parseColor("#0D1512") : Color.parseColor("#F6F4EE");

        root = new FrameLayout(this);
        root.setBackgroundColor(pageColor);
        web = new WebView(this);
        web.setBackgroundColor(pageColor);
        root.addView(web, new FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.MATCH_PARENT, FrameLayout.LayoutParams.MATCH_PARENT));
        statusView = new View(this);
        statusView.setBackgroundColor(pageColor);
        root.addView(statusView, new FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.MATCH_PARENT, 0, Gravity.TOP));
        setContentView(root);

        setupEdgeToEdge(night);

        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setDatabaseEnabled(true);
        s.setAllowFileAccess(false);
        s.setAllowContentAccess(false);
        s.setMediaPlaybackRequiresUserGesture(true);
        s.setTextZoom(100);

        web.addJavascriptInterface(new Bridge(), "AndroidBridge");
        web.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                String url = request.getUrl().toString();
                if (url.startsWith("file:///android_asset/")) return false;
                openExternal(url);
                return true;
            }
        });

        if (savedInstanceState != null) {
            web.restoreState(savedInstanceState);
        } else {
            web.loadUrl(START_URL);
        }
    }

    /** Draw behind the system bars and pad the content so nothing is hidden (works on Android 7–15+). */
    @SuppressWarnings("deprecation")
    private void setupEdgeToEdge(boolean night) {
        Window w = getWindow();
        w.setStatusBarColor(Color.TRANSPARENT);
        w.setNavigationBarColor(Color.TRANSPARENT);
        if (Build.VERSION.SDK_INT >= 30) {
            w.setDecorFitsSystemWindows(false);
            WindowInsetsController c = w.getInsetsController();
            if (c != null) {
                int light = WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS
                        | WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
                c.setSystemBarsAppearance(night ? 0 : light, light);
            }
        } else {
            int flags = View.SYSTEM_UI_FLAG_LAYOUT_STABLE
                    | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN
                    | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION;
            if (!night && Build.VERSION.SDK_INT >= 23) flags |= View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR;
            if (!night && Build.VERSION.SDK_INT >= 26) flags |= View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR;
            w.getDecorView().setSystemUiVisibility(flags);
        }
        root.setOnApplyWindowInsetsListener((v, insets) -> {
            int l, t, r, b;
            if (Build.VERSION.SDK_INT >= 30) {
                android.graphics.Insets bars = insets.getInsets(
                        WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout());
                android.graphics.Insets ime = insets.getInsets(WindowInsets.Type.ime());
                l = bars.left; t = bars.top; r = bars.right; b = Math.max(bars.bottom, ime.bottom);
            } else {
                l = insets.getSystemWindowInsetLeft();
                t = insets.getSystemWindowInsetTop();
                r = insets.getSystemWindowInsetRight();
                b = insets.getSystemWindowInsetBottom();
            }
            v.setPadding(l, 0, r, b);
            FrameLayout.LayoutParams sp = (FrameLayout.LayoutParams) statusView.getLayoutParams();
            FrameLayout.LayoutParams wp = (FrameLayout.LayoutParams) web.getLayoutParams();
            if (sp.height != t || wp.topMargin != t) {
                sp.height = t;
                wp.topMargin = t;
                statusView.setLayoutParams(sp);
                web.setLayoutParams(wp);
            }
            return insets;
        });
    }

    /** Status bar strip coloured by the page (matches the app bar). */
    @SuppressWarnings("deprecation")
    private void applyStatusBar(String color, boolean darkIcons) {
        try {
            statusView.setBackgroundColor(Color.parseColor(color));
        } catch (IllegalArgumentException ignored) {
            return;
        }
        Window w = getWindow();
        if (Build.VERSION.SDK_INT >= 30) {
            WindowInsetsController c = w.getInsetsController();
            if (c != null) {
                c.setSystemBarsAppearance(darkIcons ? WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS : 0,
                        WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS);
            }
        } else if (Build.VERSION.SDK_INT >= 23) {
            View d = w.getDecorView();
            int f = d.getSystemUiVisibility();
            f = darkIcons ? (f | View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR) : (f & ~View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR);
            d.setSystemUiVisibility(f);
        }
    }

    private void openExternal(String url) {
        if (url == null || !(url.startsWith("https://") || url.startsWith("http://"))) return;
        try {
            startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(url)));
        } catch (ActivityNotFoundException ignored) {
        }
    }

    @SuppressWarnings("deprecation")
    @Override
    public void onBackPressed() {
        web.evaluateJavascript("(window.appBack && window.appBack()) ? 'y' : 'n'", value -> {
            if (value == null || !value.contains("y")) finish();
        });
    }

    /** Render HTML off-screen and open Android's print screen, where the user can pick "Save as PDF". */
    private void printHtml(String title, String html) {
        printView = new WebView(this);
        printView.getSettings().setJavaScriptEnabled(false);
        printView.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                return true;
            }

            @Override
            public void onPageFinished(WebView view, String url) {
                PrintManager pm = (PrintManager) getSystemService(Context.PRINT_SERVICE);
                if (pm == null) return;
                String job = (title == null || title.isEmpty()) ? "Prostuti" : title;
                pm.print(job, view.createPrintDocumentAdapter(job),
                        new PrintAttributes.Builder().setMediaSize(PrintAttributes.MediaSize.ISO_A4).build());
            }
        });
        printView.loadDataWithBaseURL("file:///android_asset/", html, "text/html", "UTF-8", null);
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        String url = intent.getStringExtra("url");
        if (url != null) js("window.__pushOpen && window.__pushOpen(" + JSONObject.quote(url) + ")");
    }

    private String shrinkImage(Uri uri) throws Exception {
        android.graphics.BitmapFactory.Options bounds = new android.graphics.BitmapFactory.Options();
        bounds.inJustDecodeBounds = true;
        try (InputStream in = getContentResolver().openInputStream(uri)) {
            android.graphics.BitmapFactory.decodeStream(in, null, bounds);
        }
        int sample = 1;
        while (Math.max(bounds.outWidth, bounds.outHeight) / (sample * 2) >= 1600) sample *= 2;
        android.graphics.BitmapFactory.Options opts = new android.graphics.BitmapFactory.Options();
        opts.inSampleSize = sample;
        android.graphics.Bitmap bmp;
        try (InputStream in = getContentResolver().openInputStream(uri)) {
            bmp = android.graphics.BitmapFactory.decodeStream(in, null, opts);
        }
        if (bmp == null) return null;
        // Phones save an upright photo lying down with a note of how to turn it.
        int turn = 0;
        try (InputStream in = getContentResolver().openInputStream(uri)) {
            int way = new android.media.ExifInterface(in).getAttributeInt(android.media.ExifInterface.TAG_ORIENTATION, 1);
            turn = way == 6 ? 90 : way == 3 ? 180 : way == 8 ? 270 : 0;
        } catch (Exception ignored) {
        }
        if (turn != 0) {
            android.graphics.Matrix m = new android.graphics.Matrix();
            m.postRotate(turn);
            bmp = android.graphics.Bitmap.createBitmap(bmp, 0, 0, bmp.getWidth(), bmp.getHeight(), m, true);
        }
        int longest = Math.max(bmp.getWidth(), bmp.getHeight());
        if (longest > 1600) {
            float k = 1600f / longest;
            bmp = android.graphics.Bitmap.createScaledBitmap(bmp, Math.round(bmp.getWidth() * k), Math.round(bmp.getHeight() * k), true);
        }
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        bmp.compress(android.graphics.Bitmap.CompressFormat.JPEG, 82, out);
        return "data:image/jpeg;base64," + Base64.encodeToString(out.toByteArray(), Base64.NO_WRAP);
    }

    /** Gives the page the chosen PDF as a data URL, its name alone when it is too large, or null when none was chosen. */
    private void sendPdf(Uri uri) {
        String name = null, data = null;
        if (uri != null) {
            name = "file.pdf";
            try (android.database.Cursor c = getContentResolver().query(uri,
                    new String[]{android.provider.OpenableColumns.DISPLAY_NAME}, null, null, null)) {
                if (c != null && c.moveToFirst() && c.getString(0) != null) name = c.getString(0);
            } catch (Exception ignored) {
            }
            if (!name.toLowerCase(java.util.Locale.ROOT).endsWith(".pdf")) name += ".pdf";
            try (InputStream in = getContentResolver().openInputStream(uri)) {
                ByteArrayOutputStream out = new ByteArrayOutputStream();
                byte[] part = new byte[16384];
                int n;
                while (in != null && out.size() <= pdfMost && (n = in.read(part)) > 0) out.write(part, 0, n);
                if (out.size() > 0 && out.size() <= pdfMost) {
                    data = "data:application/pdf;base64," + Base64.encodeToString(out.toByteArray(), Base64.NO_WRAP);
                }
            } catch (Exception ignored) {
            }
        }
        js("window.__pdfPicked && window.__pdfPicked(" + (name == null ? "null" : JSONObject.quote(name)) + ","
                + (data == null ? "null" : JSONObject.quote(data)) + ")");
    }

    private void js(final String code) {
        runOnUiThread(() -> {
            if (web != null) web.evaluateJavascript(code, null);
        });
    }

    @SuppressWarnings("deprecation")
    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        final Uri uri = (resultCode == RESULT_OK && data != null) ? data.getData() : null;
        if (requestCode == REQ_IMAGE) {
            // A photo of a handwritten answer or a book question: shrunk to 1600 px and sent to the page as JPEG.
            final Uri picked = uri;
            pool.execute(() -> {
                String image = null;
                if (picked != null) {
                    try {
                        image = shrinkImage(picked);
                    } catch (Exception ignored) {
                    }
                }
                js("window.__imagePicked && window.__imagePicked(" + (image == null ? "null" : JSONObject.quote(image)) + ")");
            });
            return;
        }
        if (requestCode == REQ_PDF) {
            pool.execute(() -> sendPdf(uri));
            return;
        }
        if (requestCode == REQ_PHONE) {
            // The picker grants access to the one contact the student chose; the app never reads the whole address book.
            String number = null;
            if (uri != null) {
                try (android.database.Cursor c = getContentResolver().query(uri,
                        new String[]{android.provider.ContactsContract.CommonDataKinds.Phone.NUMBER}, null, null, null)) {
                    if (c != null && c.moveToFirst()) number = c.getString(0);
                } catch (Exception ignored) {
                }
            }
            js("window.__phonePicked && window.__phonePicked(" + (number == null ? "null" : JSONObject.quote(number)) + ")");
            return;
        }
        if (requestCode == REQ_SAVE) {
            final String text = pendingSave;
            pendingSave = null;
            if (uri == null || text == null) { js("window.__fileSaved && window.__fileSaved(false)"); return; }
            pool.execute(() -> {
                boolean ok = false;
                try (OutputStream os = getContentResolver().openOutputStream(uri, "wt")) {
                    if (os != null) { os.write(text.getBytes(StandardCharsets.UTF_8)); ok = true; }
                } catch (Exception ignored) {
                }
                js("window.__fileSaved && window.__fileSaved(" + ok + ")");
            });
        } else if (requestCode == REQ_OPEN) {
            if (uri == null) return;
            pool.execute(() -> {
                String b64 = "";
                try (InputStream is = getContentResolver().openInputStream(uri)) {
                    if (is != null) b64 = Base64.encodeToString(readAll(is).getBytes(StandardCharsets.UTF_8), Base64.NO_WRAP);
                } catch (Exception ignored) {
                }
                js("window.__fileOpened && window.__fileOpened('" + b64 + "')");
            });
        }
    }

    @Override
    protected void onSaveInstanceState(Bundle outState) {
        super.onSaveInstanceState(outState);
        web.saveState(outState);
    }

    @Override
    protected void onDestroy() {
        pool.shutdownNow();
        if (web != null) web.destroy();
        super.onDestroy();
    }

    /** Methods callable from JavaScript as window.AndroidBridge.* */
    /** Saves an uncaught crash so the page can report it on the next start, then lets Android close the app. */
    private void keepCrashes() {
        final Thread.UncaughtExceptionHandler previous = Thread.getDefaultUncaughtExceptionHandler();
        final SharedPreferences prefs = getSharedPreferences("prostuti", MODE_PRIVATE);
        Thread.setDefaultUncaughtExceptionHandler((thread, error) -> {
            try {
                StringWriter trace = new StringWriter();
                error.printStackTrace(new PrintWriter(trace));
                String text = trace.toString();
                prefs.edit().putString("crash", text.length() > 8000 ? text.substring(0, 8000) : text).commit();
            } catch (Throwable ignored) {
            }
            if (previous != null) previous.uncaughtException(thread, error);
        });
    }

    private class Bridge {

        @JavascriptInterface
        public void printHtml(final String title, final String html) {
            runOnUiThread(() -> MainActivity.this.printHtml(title, html));
        }

        /** The app's version code and name and the phone model, for update checks and error reports. */
        @JavascriptInterface
        public String appInfo() {
            try {
                JSONObject o = new JSONObject();
                o.put("code", BuildConfig.VERSION_CODE);
                o.put("name", BuildConfig.VERSION_NAME);
                o.put("device", Build.MANUFACTURER + " " + Build.MODEL + " · Android " + Build.VERSION.RELEASE);
                return o.toString();
            } catch (Exception e) {
                return "{}";
            }
        }

        /** Returns the last saved crash once, then forgets it. */
        @JavascriptInterface
        public String takeCrash() {
            SharedPreferences prefs = getSharedPreferences("prostuti", MODE_PRIVATE);
            String crash = prefs.getString("crash", "");
            if (!crash.isEmpty()) prefs.edit().remove("crash").apply();
            return crash;
        }

        @JavascriptInterface
        public String serverUrl() {
            return SERVER_API.isEmpty() ? "" : SERVER;
        }

        @JavascriptInterface
        public void copyText(final String text) {
            runOnUiThread(() -> {
                ClipboardManager cm = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
                if (cm != null) cm.setPrimaryClip(ClipData.newPlainText("Prostuti", text));
            });
        }

        @SuppressWarnings("deprecation")
        @JavascriptInterface
        public void saveFile(final String name, final String mime, final String content) {
            runOnUiThread(() -> {
                pendingSave = content;
                Intent i = new Intent(Intent.ACTION_CREATE_DOCUMENT);
                i.addCategory(Intent.CATEGORY_OPENABLE);
                i.setType(mime == null || mime.isEmpty() ? "application/json" : mime);
                i.putExtra(Intent.EXTRA_TITLE, name);
                try {
                    startActivityForResult(i, REQ_SAVE);
                } catch (ActivityNotFoundException e) {
                    pendingSave = null;
                    js("window.__fileSaved && window.__fileSaved(false)");
                }
            });
        }

        /** Starts push with the server's Firebase settings and hands the phone's token to window.__pushToken. */
        @JavascriptInterface
        public void pushRegister(final String config) {
            runOnUiThread(() -> {
                if (!Push.configure(MainActivity.this, config)) {
                    js("window.__pushToken && window.__pushToken(null)");
                    return;
                }
                if (Build.VERSION.SDK_INT >= 33
                        && checkSelfPermission("android.permission.POST_NOTIFICATIONS") != PackageManager.PERMISSION_GRANTED) {
                    requestPermissions(new String[]{"android.permission.POST_NOTIFICATIONS"}, REQ_NOTIFY);
                }
                try {
                    FirebaseMessaging.getInstance().getToken().addOnCompleteListener(task -> {
                        String token = task.isSuccessful() ? task.getResult() : null;
                        js("window.__pushToken && window.__pushToken(" + (token == null ? "null" : JSONObject.quote(token)) + ")");
                    });
                } catch (Exception e) {
                    js("window.__pushToken && window.__pushToken(null)");
                }
            });
        }

        /** The page a tapped notification opened the app with, once; empty otherwise. */
        @JavascriptInterface
        public String pushOpened() {
            String url = pushUrl;
            pushUrl = null;
            return url == null ? "" : url;
        }

        /** Opens the gallery or camera picker; the photo arrives at window.__imagePicked as a JPEG data URL, or null. */
        @SuppressWarnings("deprecation")
        @JavascriptInterface
        public void pickImage() {
            runOnUiThread(() -> {
                Intent pick = new Intent(Intent.ACTION_GET_CONTENT).setType("image/*").addCategory(Intent.CATEGORY_OPENABLE);
                try {
                    startActivityForResult(Intent.createChooser(pick, "Photo"), REQ_IMAGE);
                } catch (ActivityNotFoundException e) {
                    js("window.__imagePicked && window.__imagePicked(null)");
                }
            });
        }

        /** Opens the file picker for a PDF of at most mb megabytes; see sendPdf for what the page gets. */
        @SuppressWarnings("deprecation")
        @JavascriptInterface
        public void pickPdf(final int mb) {
            runOnUiThread(() -> {
                pdfMost = mb * 1024L * 1024L;
                Intent pick = new Intent(Intent.ACTION_GET_CONTENT).setType("application/pdf").addCategory(Intent.CATEGORY_OPENABLE);
                try {
                    startActivityForResult(pick, REQ_PDF);
                } catch (ActivityNotFoundException e) {
                    js("window.__pdfPicked && window.__pdfPicked(null)");
                }
            });
        }

        @SuppressWarnings("deprecation")
        @JavascriptInterface
        public void pickPhone() {
            runOnUiThread(() -> {
                Intent i = new Intent(Intent.ACTION_PICK, android.provider.ContactsContract.CommonDataKinds.Phone.CONTENT_URI);
                try {
                    startActivityForResult(i, REQ_PHONE);
                } catch (ActivityNotFoundException e) {
                    js("window.__phonePicked && window.__phonePicked(null)");
                }
            });
        }

        @JavascriptInterface
        public void openFile() {
            runOnUiThread(() -> {
                Intent i = new Intent(Intent.ACTION_OPEN_DOCUMENT);
                i.addCategory(Intent.CATEGORY_OPENABLE);
                i.setType("*/*");
                try {
                    startActivityForResult(i, REQ_OPEN);
                } catch (ActivityNotFoundException ignored) {
                }
            });
        }

        @JavascriptInterface
        public void setStatusBar(final String color, final boolean darkIcons) {
            runOnUiThread(() -> applyStatusBar(color, darkIcons));
        }

        @JavascriptInterface
        public void openUrl(String url) {
            runOnUiThread(() -> openExternal(url));
        }

        @JavascriptInterface
        public void request(final String id, final String method, final String url,
                            final String key, final String body) {
            pool.execute(() -> {
                int status = 0;
                String text;
                HttpURLConnection c = null;
                try {
                    boolean groq = url != null && url.startsWith(GROQ_API);
                    boolean prostuti = url != null && !SERVER_API.isEmpty() && url.startsWith(SERVER_API);
                    if (url == null || !(groq || prostuti || url.startsWith(GEMINI_API))) throw new SecurityException("blocked url");
                    String verb = "GET";
                    if ("POST".equals(method) || (prostuti && ("PUT".equals(method) || "DELETE".equals(method)))) verb = method;
                    boolean sends = "POST".equals(verb) || "PUT".equals(verb);
                    c = (HttpURLConnection) new URL(url).openConnection();
                    c.setRequestMethod(verb);
                    c.setConnectTimeout(20000);
                    c.setReadTimeout(80000);
                    c.setRequestProperty("Content-Type", "application/json; charset=utf-8");
                    c.setRequestProperty("Accept", "application/json");
                    if (key != null && !key.isEmpty()) {
                        if (groq || prostuti) c.setRequestProperty("Authorization", "Bearer " + key);
                        else c.setRequestProperty("x-goog-api-key", key);
                    }
                    if (sends) {
                        byte[] data = (body == null ? "" : body).getBytes(StandardCharsets.UTF_8);
                        c.setDoOutput(true);
                        c.setFixedLengthStreamingMode(data.length);
                        try (OutputStream os = c.getOutputStream()) {
                            os.write(data);
                        }
                    }
                    status = c.getResponseCode();
                    InputStream is = status >= 400 ? c.getErrorStream() : c.getInputStream();
                    text = is == null ? "" : readAll(is);
                } catch (Exception e) {
                    status = 0;
                    text = String.valueOf(e.getMessage());
                } finally {
                    if (c != null) c.disconnect();
                }
                final String b64 = Base64.encodeToString(text.getBytes(StandardCharsets.UTF_8), Base64.NO_WRAP);
                final String js = "window.__bridgeCb(" + JSONObject.quote(id) + "," + status + ",'" + b64 + "')";
                runOnUiThread(() -> {
                    if (web != null) web.evaluateJavascript(js, null);
                });
            });
        }
    }

    private static String readAll(InputStream is) throws java.io.IOException {
        try (InputStream in = is; ByteArrayOutputStream out = new ByteArrayOutputStream()) {
            byte[] buf = new byte[8192];
            int n;
            while ((n = in.read(buf)) != -1) out.write(buf, 0, n);
            return new String(out.toByteArray(), StandardCharsets.UTF_8);
        }
    }
}
