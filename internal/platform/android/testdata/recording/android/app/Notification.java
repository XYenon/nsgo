package android.app;
import android.content.Context;
public class Notification {
    public static final String CATEGORY_SERVICE = "service";
    public static final String CATEGORY_CALL = "call";
    public static final int VISIBILITY_PUBLIC = 1;
    public static final int FOREGROUND_SERVICE_IMMEDIATE = 1;
    public static class Action {
        public static final class Builder {
            public Builder(int icon, CharSequence title, PendingIntent intent) {}
            public Action build() { return new Action(); }
        }
    }
    public static final class Builder {
        public Builder(Context c, String channel) {}
        public Builder setSmallIcon(int icon) { return this; }
        public Builder setContentTitle(CharSequence s) { return this; }
        public Builder setContentText(CharSequence s) { return this; }
        public Builder setCategory(String s) { return this; }
        public Builder setOngoing(boolean b) { return this; }
        public Builder setOnlyAlertOnce(boolean b) { return this; }
        public Builder setVisibility(int v) { return this; }
        public Builder setContentIntent(PendingIntent p) { return this; }
        public Builder addAction(Action a) { return this; }
        public Builder setForegroundServiceBehavior(int b) { return this; }
        public Notification build() { return new Notification(); }
    }
}
