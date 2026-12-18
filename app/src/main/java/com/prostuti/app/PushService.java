package com.prostuti.app;

import android.app.Notification;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.os.Build;

import com.google.firebase.messaging.FirebaseMessagingService;
import com.google.firebase.messaging.RemoteMessage;

/**
 * Receives push messages. While the app is closed Android shows them itself; while it is open this shows them, so
 * the student still sees a reminder or a friend's challenge.
 */
public class PushService extends FirebaseMessagingService {

    @Override
    public void onNewToken(String token) {
        // The app sends the new token to the server the next time it opens.
        getSharedPreferences("push", Context.MODE_PRIVATE).edit().putString("token", token).apply();
    }

    @SuppressWarnings("deprecation")
    @Override
    public void onMessageReceived(RemoteMessage message) {
        RemoteMessage.Notification n = message.getNotification();
        if (n == null) return;
        Intent open = new Intent(this, MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_CLEAR_TOP | Intent.FLAG_ACTIVITY_SINGLE_TOP);
        String url = message.getData().get("url");
        if (url != null) open.putExtra("url", url);
        PendingIntent tap = PendingIntent.getActivity(this, 0, open, PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        Notification.Builder b = Build.VERSION.SDK_INT >= 26 ? new Notification.Builder(this, Push.CHANNEL) : new Notification.Builder(this);
        b.setSmallIcon(R.mipmap.ic_launcher)
                .setContentTitle(n.getTitle())
                .setContentText(n.getBody())
                .setStyle(new Notification.BigTextStyle().bigText(n.getBody()))
                .setAutoCancel(true)
                .setContentIntent(tap);
        NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        if (nm != null) nm.notify((int) (System.currentTimeMillis() & 0x7fffffff), b.build());
    }
}
