package com.prostuti.app;

import android.app.Application;

/** Starts push messaging, when the server gave its Firebase settings, before any screen or message arrives. */
public class App extends Application {
    @Override
    public void onCreate() {
        super.onCreate();
        Push.start(this);
    }
}
