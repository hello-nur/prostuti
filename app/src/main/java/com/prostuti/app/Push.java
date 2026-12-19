package com.prostuti.app;

import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.content.Context;
import android.content.SharedPreferences;
import android.os.Build;

import com.google.firebase.FirebaseApp;
import com.google.firebase.FirebaseOptions;

import org.json.JSONObject;

/**
 * Firebase settings come from the Prostuti server (Admin → Notifications), not from a google-services.json file,
 * so one APK works with whichever Firebase project the admin sets up. They are kept on the phone so messages that
 * arrive while the app is closed still find Firebase ready.
 */
final class Push {
    static final String CHANNEL = "prostuti";
    private static final String PREFS = "push";

    private Push() {
    }

    /** Makes the notification channel and starts Firebase with the saved settings, if there are any. */
    static void start(Context ctx) {
        if (Build.VERSION.SDK_INT >= 26) {
            NotificationManager nm = ctx.getSystemService(NotificationManager.class);
            if (nm != null && nm.getNotificationChannel(CHANNEL) == null) {
                NotificationChannel ch = new NotificationChannel(CHANNEL, "Prostuti", NotificationManager.IMPORTANCE_DEFAULT);
                ch.setDescription("Reminders, news and messages from friends and teachers");
                nm.createNotificationChannel(ch);
            }
        }
        String saved = ctx.getSharedPreferences(PREFS, Context.MODE_PRIVATE).getString("config", null);
        if (saved != null) {
            try {
                init(ctx, new JSONObject(saved));
            } catch (Exception ignored) {
                // Broken settings only mean no push until the app fetches them again.
            }
        }
    }

    /** Saves the server's Firebase settings and starts Firebase. Returns false if they are incomplete. */
    static boolean configure(Context ctx, String json) {
        try {
            JSONObject cfg = new JSONObject(json);
            if (!cfg.optBoolean("enabled")) return false;
            init(ctx, cfg);
            SharedPreferences.Editor e = ctx.getSharedPreferences(PREFS, Context.MODE_PRIVATE).edit();
            e.putString("config", cfg.toString()).apply();
            return true;
        } catch (Exception e) {
            return false;
        }
    }

    private static void init(Context ctx, JSONObject cfg) {
        if (!FirebaseApp.getApps(ctx).isEmpty()) return;
        FirebaseOptions options = new FirebaseOptions.Builder()
                .setApplicationId(cfg.optString("app_id"))
                .setApiKey(cfg.optString("api_key"))
                .setProjectId(cfg.optString("project_id"))
                .setGcmSenderId(cfg.optString("sender_id"))
                .build();
        FirebaseApp.initializeApp(ctx, options);
    }
}
