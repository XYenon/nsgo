package dev.oneo.nsgo;

import android.app.Activity;
import android.app.PendingIntent;
import android.app.PictureInPictureParams;
import android.app.RemoteAction;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.ActivityInfo;
import android.content.pm.PackageManager;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.Rect;
import android.graphics.RectF;
import android.graphics.drawable.Icon;
import android.media.MediaMetadata;
import android.media.session.MediaSession;
import android.media.session.PlaybackState;
import android.os.Build;
import android.util.Rational;
import android.view.View;
import android.view.ViewGroup;
import android.widget.FrameLayout;
import java.util.ArrayList;
import java.util.IdentityHashMap;
import java.util.LinkedHashMap;
import java.util.List;
import org.json.JSONException;
import org.json.JSONObject;

/**
 * One Activity's Picture in Picture session host. Supports both native
 * {@link VideoNode} playback sessions (whose TextureView moves into a
 * full-window host while Android shows PiP) and detached custom NSGo view trees
 * ({@link CustomTarget}) with native {@link RemoteAction} controls.
 * All methods and MediaSession callbacks run on the UI thread.
 */
final class VideoPictureInPicture {
    static final String EVENT = "nsgo:picture-in-picture";
    private static final String EXTRA_NODE = "dev.oneo.nsgo.pip.node";
    private static final String EXTRA_ACTION = "dev.oneo.nsgo.pip.action";
    private static final int CMD_START = 1;
    private static final int CMD_STOP = 2;
    private static final int CMD_DISMISS = 4;

    static final class ActionSpec {
        final String id;
        final String title;
        final String icon;
        final boolean disabled;

        ActionSpec(String id, String title, String icon, boolean disabled) {
            this.id = id;
            this.title = title;
            this.icon = icon;
            this.disabled = disabled;
        }
    }

    private interface Target {
        boolean enabled();
        boolean ready();
        boolean automatic();
        boolean disposed();
        int contentWidthPx();
        int contentHeightPx();
        boolean fillSourceRect(Rect out);
        long generation();
        void sendState(String json);
    }

    private static final class VideoTarget implements Target {
        final VideoNode video;

        VideoTarget(VideoNode video) { this.video = video; }

        @Override public boolean enabled() { return video.pictureInPictureEnabled(); }
        @Override public boolean ready() { return video.pictureInPictureReady(); }
        @Override public boolean automatic() { return video.automaticPictureInPicture() && video.isPlaying(); }
        @Override public boolean disposed() { return video.disposed(); }
        @Override public int contentWidthPx() { return video.pictureWidth(); }
        @Override public int contentHeightPx() { return video.pictureHeight(); }
        @Override public boolean fillSourceRect(Rect out) { return video.getGlobalVisibleRect(out); }
        @Override public long generation() { return video.pictureInPictureGeneration(); }
        @Override public void sendState(String json) { video.pictureInPictureState(json); }
    }

    final class CustomTarget implements Target {
        final int nodeId;
        final View contentView;
        float widthPt, heightPt;
        float sourceX, sourceY, sourceW, sourceH;
        boolean paused, automatically, disposed;
        List<ActionSpec> actions = new ArrayList<>();
        long gen;

        CustomTarget(int nodeId, View contentView) {
            this.nodeId = nodeId;
            this.contentView = contentView;
        }

        void configure(float widthPt, float heightPt, float sx, float sy, float sw, float sh,
                boolean paused, boolean automatically, List<ActionSpec> actions) {
            this.widthPt = widthPt > 0 ? widthPt : 320f;
            this.heightPt = heightPt > 0 ? heightPt : 180f;
            this.sourceX = sx;
            this.sourceY = sy;
            this.sourceW = sw;
            this.sourceH = sh;
            this.paused = paused;
            this.automatically = automatically;
            this.actions = actions != null ? actions : new ArrayList<>();
            this.gen++;
        }

        @Override public boolean enabled() { return !disposed; }
        @Override public boolean ready() { return !disposed && widthPt > 0 && heightPt > 0; }
        @Override public boolean automatic() { return !disposed && automatically; }
        @Override public boolean disposed() { return disposed; }
        @Override public int contentWidthPx() { return Math.max(1, Math.round(widthPt * host.density())); }
        @Override public int contentHeightPx() { return Math.max(1, Math.round(heightPt * host.density())); }

        @Override public boolean fillSourceRect(Rect out) {
            if (sourceW <= 0 || sourceH <= 0) return false;
            int[] loc = new int[2];
            host.getLocationOnScreen(loc);
            float d = host.density();
            int left = loc[0] + Math.round(sourceX * d);
            int top = loc[1] + Math.round(sourceY * d);
            int right = loc[0] + Math.round((sourceX + sourceW) * d);
            int bottom = loc[1] + Math.round((sourceY + sourceH) * d);
            if (right <= left || bottom <= top) return false;
            out.set(left, top, right, bottom);
            return true;
        }

        @Override public long generation() { return gen; }

        @Override public void sendState(String json) {
            host.sendPictureInPictureState(nodeId, json);
        }
    }

    /** Full-window opaque black container that uniformly scales a detached NSGo PiP tree to fit the PiP bounds. */
    private static final class ScaleHostLayout extends FrameLayout {
        private final View content;
        private int sourceWidthPx;
        private int sourceHeightPx;

        ScaleHostLayout(Context context, View content, int widthPx, int heightPx) {
            super(context);
            this.content = content;
            this.sourceWidthPx = Math.max(1, widthPx);
            this.sourceHeightPx = Math.max(1, heightPx);
            setBackgroundColor(Color.BLACK);
            NsgoView.detach(content);
            addView(content, new LayoutParams(this.sourceWidthPx, this.sourceHeightPx));
        }

        void updateSourceSize(int widthPx, int heightPx) {
            int w = Math.max(1, widthPx);
            int h = Math.max(1, heightPx);
            if (w == sourceWidthPx && h == sourceHeightPx) return;
            sourceWidthPx = w;
            sourceHeightPx = h;
            requestLayout();
        }

        @Override
        protected void onMeasure(int widthMeasureSpec, int heightMeasureSpec) {
            int w = MeasureSpec.getSize(widthMeasureSpec);
            int h = MeasureSpec.getSize(heightMeasureSpec);
            setMeasuredDimension(w, h);
            content.measure(
                    MeasureSpec.makeMeasureSpec(sourceWidthPx, MeasureSpec.EXACTLY),
                    MeasureSpec.makeMeasureSpec(sourceHeightPx, MeasureSpec.EXACTLY));
        }

        @Override
        protected void onLayout(boolean changed, int left, int top, int right, int bottom) {
            int pw = right - left;
            int ph = bottom - top;
            int cw = Math.max(1, sourceWidthPx);
            int ch = Math.max(1, sourceHeightPx);
            int cx = (pw - cw) / 2;
            int cy = (ph - ch) / 2;
            content.layout(cx, cy, cx + cw, cy + ch);
            float scale = (pw > 0 && ph > 0) ? Math.min((float) pw / cw, (float) ph / ch) : 1f;
            content.setPivotX(cw / 2f);
            content.setPivotY(ch / 2f);
            content.setScaleX(scale);
            content.setScaleY(scale);
        }

        void releaseContent() {
            removeView(content);
            content.setScaleX(1f);
            content.setScaleY(1f);
            content.setPivotX(0f);
            content.setPivotY(0f);
        }
    }

    private static final class Failure {
        final long generation;
        final String message;

        Failure(Target target, String message) {
            this.generation = target.generation();
            this.message = message;
        }
    }

    private final NsgoView host;
    private final IdentityHashMap<VideoNode, VideoTarget> videoTargets = new IdentityHashMap<>();
    private final LinkedHashMap<Target, String> targets = new LinkedHashMap<>();
    private final IdentityHashMap<Target, Failure> failures = new IdentityHashMap<>();
    private Target owner;
    private boolean active, starting, stopping, dismissing, permissionPending, activityResumed;
    private Target pendingExitTarget;
    private boolean pendingExitWasDismissing;
    private Runnable pendingExitFallback;
    private FrameLayout presentation;
    private ScaleHostLayout scaleHost;
    private ViewGroup inline;
    private ViewGroup.LayoutParams inlineParams;
    private int inlineIndex;
    private Rect sourceRect;
    private MediaSession session;
    private BroadcastReceiver actionReceiver;

    VideoPictureInPicture(NsgoView host) { this.host = host; }

    private String actionIntentName() {
        return host.getContext().getPackageName() + ".nsgo.PIP_ACTION";
    }

    private void ensureActionReceiver() {
        if (actionReceiver != null) return;
        Context ctx = host.getContext().getApplicationContext();
        final String filterAction = actionIntentName();
        actionReceiver = new BroadcastReceiver() {
            @Override
            public void onReceive(Context context, Intent intent) {
                if (intent == null || !filterAction.equals(intent.getAction())) return;
                int nodeId = intent.getIntExtra(EXTRA_NODE, 0);
                String actionId = intent.getStringExtra(EXTRA_ACTION);
                if (nodeId == 0 || actionId == null || actionId.isEmpty()) return;
                host.post(() -> dispatchCustomAction(nodeId, actionId));
            }
        };
        IntentFilter filter = new IntentFilter(filterAction);
        if (Build.VERSION.SDK_INT >= 33) {
            ctx.registerReceiver(actionReceiver, filter, Context.RECEIVER_NOT_EXPORTED);
        } else {
            ctx.registerReceiver(actionReceiver, filter);
        }
    }

    private void unregisterActionReceiver() {
        if (actionReceiver == null) return;
        try {
            host.getContext().getApplicationContext().unregisterReceiver(actionReceiver);
        } catch (IllegalArgumentException ignored) {
        }
        actionReceiver = null;
    }

    private void dispatchCustomAction(int nodeId, String actionId) {
        if (!(owner instanceof CustomTarget)) return;
        CustomTarget custom = (CustomTarget) owner;
        if (custom.disposed || custom.nodeId != nodeId) return;
        try {
            custom.sendState(new JSONObject().put("action", "action").put("actionID", actionId).toString());
        } catch (JSONException impossible) {
            throw new AssertionError(impossible);
        }
    }

    void detach() {
        clearPendingExit();
        unregisterActionReceiver();
    }

    void activityResumed() {
        activityResumed = true;
        resolvePendingExit(true);
    }

    void activityPaused() {
        activityResumed = false;
    }

    void activityStopped() {
        activityResumed = false;
        resolvePendingExit(false);
    }

    void windowHidden() {
        resolvePendingExit(false);
    }

    private void clearPendingExit() {
        if (pendingExitFallback != null) {
            host.removeCallbacks(pendingExitFallback);
            pendingExitFallback = null;
        }
        pendingExitTarget = null;
        pendingExitWasDismissing = false;
    }

    private void resolvePendingExit(boolean restored) {
        Target target = pendingExitTarget;
        if (target == null) return;
        boolean wasDismissing = pendingExitWasDismissing;
        clearPendingExit();
        if (target.disposed()) return;
        if (restored) {
            target.sendState("{\"action\":\"restore\"}");
        } else if (!wasDismissing) {
            target.sendState("{\"action\":\"dismiss\"}");
        }
    }

    void setPermissionPending(boolean pending) {
        if (permissionPending == pending) return;
        permissionPending = pending;
        updateAutomatic();
    }

    private boolean supported() {
        Activity activity = host.activity();
        if (activity == null || activity.isFinishing() || activity.isDestroyed()
                || !activity.getPackageManager().hasSystemFeature(PackageManager.FEATURE_PICTURE_IN_PICTURE)) return false;
        try {
            ActivityInfo info = activity.getPackageManager().getActivityInfo(activity.getComponentName(), 0);
            return (info.flags & 0x400000 /* ActivityInfo's manifest PiP bit, retained in flags but hidden from the SDK. */) != 0;
        } catch (PackageManager.NameNotFoundException e) {
            return false;
        }
    }

    private boolean possible(Target target) {
        return supported() && target.enabled() && target.ready()
                && (owner == target || owner == null && host.isAttachedToWindow() && host.isShown()
                        && host.activity().hasWindowFocus() && !host.activity().isInPictureInPictureMode());
    }

    void changed(VideoNode video) {
        VideoTarget target = videoTargets.get(video);
        if (video.pictureInPictureEnabled()) {
            if (target == null) {
                target = new VideoTarget(video);
                videoTargets.put(video, target);
            }
            if (!targets.containsKey(target)) targets.put(target, "");
        } else if (target != null) {
            targets.remove(target);
            failures.remove(target);
            videoTargets.remove(video);
            if (owner == target) stop(target);
        }
        updateAutomatic();
        updateSession();
        if (target != null) publish(target, "");
    }

    CustomTarget configureCustom(CustomTarget existing, int nodeId, View contentView,
            float widthPt, float heightPt, float sx, float sy, float sw, float sh,
            boolean paused, boolean automatically, List<ActionSpec> actions) {
        CustomTarget target = existing != null ? existing : new CustomTarget(nodeId, contentView);
        target.configure(widthPt, heightPt, sx, sy, sw, sh, paused, automatically, actions);
        if (!targets.containsKey(target)) targets.put(target, "");
        if (actions != null && !actions.isEmpty()) ensureActionReceiver();
        if (owner == target && scaleHost != null) {
            scaleHost.updateSourceSize(target.contentWidthPx(), target.contentHeightPx());
        }
        updateAutomatic();
        publish(target, "");
        return target;
    }

    void removeCustom(CustomTarget target) {
        if (target == null) return;
        target.disposed = true;
        targets.remove(target);
        failures.remove(target);
        if (owner == target) {
            Activity activity = host.activity();
            if (activity != null && activity.isInPictureInPictureMode()) {
                dismiss(target);
            } else {
                finish(false, false);
            }
        } else {
            updateAutomatic();
            publishAll();
        }
        boolean anyCustom = false;
        for (Target t : targets.keySet()) {
            if (t instanceof CustomTarget) {
                anyCustom = true;
                break;
            }
        }
        if (!anyCustom && !(owner instanceof CustomTarget)) unregisterActionReceiver();
    }

    private Target automatic() {
        if (permissionPending || !supported()) return null;
        Target next = null;
        for (Target target : targets.keySet()) {
            if (target.automatic() && target.ready() && (owner == null || owner == target)) next = target;
        }
        return next;
    }

    private List<RemoteAction> buildRemoteActions(CustomTarget target) {
        ArrayList<RemoteAction> list = new ArrayList<>();
        if (target.actions.isEmpty()) return list;
        ensureActionReceiver();
        Context ctx = host.getContext();
        Activity activity = host.activity();
        int limit = activity != null ? Math.max(1, activity.getMaxNumPictureInPictureActions()) : 3;
        int count = Math.min(target.actions.size(), limit);
        String filterAction = actionIntentName();
        for (int i = 0; i < count; i++) {
            ActionSpec spec = target.actions.get(i);
            if (spec.id == null || spec.id.isEmpty() || spec.title == null || spec.title.isEmpty()) continue;
            Intent intent = new Intent(filterAction)
                    .setPackage(ctx.getPackageName())
                    .putExtra(EXTRA_NODE, target.nodeId)
                    .putExtra(EXTRA_ACTION, spec.id);
            int requestCode = (target.nodeId * 31 + i) & 0x7fffffff;
            PendingIntent pi = PendingIntent.getBroadcast(
                    ctx, requestCode, intent, PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
            RemoteAction ra = new RemoteAction(renderActionIcon(ctx, spec.icon), spec.title, spec.title, pi);
            ra.setEnabled(!spec.disabled);
            list.add(ra);
        }
        return list;
    }

    private PictureInPictureParams params(Target target, boolean automatic) {
        PictureInPictureParams.Builder builder = new PictureInPictureParams.Builder();
        if (target != null && target.contentWidthPx() > 0 && target.contentHeightPx() > 0) {
            double ratio = (double) target.contentWidthPx() / target.contentHeightPx();
            builder.setAspectRatio(new Rational((int) Math.round(Math.max(1 / 2.39, Math.min(2.39, ratio)) * 10000), 10000));
            Rect rect = owner == target && sourceRect != null ? sourceRect : new Rect();
            if (rect == sourceRect || target.fillSourceRect(rect)) builder.setSourceRectHint(rect);
        }
        if (target instanceof CustomTarget) {
            builder.setActions(buildRemoteActions((CustomTarget) target));
        } else {
            builder.setActions(new ArrayList<>());
        }
        if (Build.VERSION.SDK_INT >= 31) {
            builder.setAutoEnterEnabled(automatic && !permissionPending);
            builder.setSeamlessResizeEnabled(true);
        }
        return builder.build();
    }

    private void updateAutomatic() {
        if (!supported()) return;
        Target next = owner != null ? owner : automatic();
        try {
            host.activity().setPictureInPictureParams(params(next, !stopping && !dismissing && !permissionPending
                    && next != null && next.automatic()));
        } catch (IllegalArgumentException | IllegalStateException ignored) {
            // A state change while finishing cannot enter PiP. A requested
            // start has its own explicit error path below.
        }
    }

    void command(VideoNode video, Object value) {
        VideoTarget target = videoTargets.get(video);
        if (target != null) commandTarget(target, value);
    }

    void commandCustom(CustomTarget target, Object value) {
        if (target != null) commandTarget(target, value);
    }

    private void commandTarget(Target target, Object value) {
        if (!(value instanceof JSONObject)) return;
        int command = ((JSONObject) value).optInt("command");
        if (command == CMD_START) start(target);
        else if (command == CMD_STOP) stop(target);
        else if (command == CMD_DISMISS) dismiss(target);
        // Restoration acknowledgement has no native completion block on Android.
    }

    private void start(Target target) {
        if (owner == target && (active || starting)) return;
        failures.remove(target);
        if (!supported()) { publish(target, ""); return; }
        if (!possible(target)) {
            publish(target, owner != null ? "another session owns Picture in Picture" : "content is not ready for Picture in Picture");
            return;
        }
        prepare(target, false);
        try {
            if (!host.activity().enterPictureInPictureMode(params(target, target.automatic()))) {
                finish(false, false);
                publish(target, "Android refused to enter Picture in Picture");
            }
        } catch (IllegalArgumentException | IllegalStateException | SecurityException e) {
            finish(false, false);
            publish(target, "could not enter Picture in Picture: " + e.getMessage());
        }
    }

    private void prepare(Target target, boolean forActive) {
        if (owner != null) return;
        clearPendingExit();
        owner = target;
        starting = !forActive;
        Rect r = new Rect();
        sourceRect = target.fillSourceRect(r) ? r : null;
        if (target instanceof VideoTarget) {
            VideoNode video = ((VideoTarget) target).video;
            inline = (ViewGroup) video.getParent();
            inlineParams = video.getLayoutParams();
            inlineIndex = inline != null ? inline.indexOfChild(video) : -1;
            presentation = new FrameLayout(host.getContext());
            presentation.setBackgroundColor(Color.BLACK);
            host.addView(presentation, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
            video.hideControls();
            if (inline != null) inline.removeView(video);
            presentation.addView(video, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
            updateSession();
        } else if (target instanceof CustomTarget) {
            CustomTarget custom = (CustomTarget) target;
            scaleHost = new ScaleHostLayout(host.getContext(), custom.contentView, custom.contentWidthPx(), custom.contentHeightPx());
            presentation = scaleHost;
            host.addView(presentation, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        }
        if (!forActive) {
            publishAll();
            host.postDelayed(() -> {
                Activity activity = host.activity();
                if (owner == target && starting && (activity == null || !activity.isInPictureInPictureMode())) {
                    finish(false, false);
                    publish(target, "Android did not enter Picture in Picture");
                }
            }, 3000);
        }
    }

    private void stop(Target target) {
        if (owner != target || stopping) return;
        Activity activity = host.activity();
        if (activity == null || !activity.isInPictureInPictureMode()) { finish(false, false); return; }
        stopping = true;
        dismissing = false;
        updateAutomatic();
        // Android has no public exit-PiP method. Bringing the same Activity
        // to the front expands its existing task and preserves the session.
        try {
            activity.startActivity(new Intent(activity, activity.getClass())
                    .addFlags(Intent.FLAG_ACTIVITY_REORDER_TO_FRONT | Intent.FLAG_ACTIVITY_SINGLE_TOP));
            host.postDelayed(() -> {
                if (owner == target && stopping && activity.isInPictureInPictureMode()) {
                    stopping = false;
                    publish(target, "Android did not leave Picture in Picture");
                }
            }, 3000);
        } catch (RuntimeException e) {
            stopping = false;
            publish(target, "could not leave Picture in Picture: " + e.getMessage());
        }
    }

    private void dismiss(Target target) {
        if (owner != target || dismissing || stopping) return;
        Activity activity = host.activity();
        if (activity == null || !activity.isInPictureInPictureMode()) { finish(false, false); return; }
        dismissing = true;
        updateAutomatic();
        // Move the PiP task directly to the background without expanding the
        // Activity over whatever app the user is currently using.
        boolean moved = false;
        try {
            moved = activity.moveTaskToBack(false);
        } catch (RuntimeException ignored) {
        }
        if (!moved) {
            finish(false, true);
            return;
        }
        host.postDelayed(() -> {
            if (owner == target && dismissing) {
                finish(false, true);
            }
        }, 3000);
    }

    boolean isActive() { return active || starting; }

    void windowChanged() {
        updateAutomatic();
        publishAll();
    }

    void mounted() {
        if (presentation != null) presentation.bringToFront();
    }

    void userLeaving() {
        if (Build.VERSION.SDK_INT < 31 && owner == null) {
            Target target = automatic();
            if (target != null) start(target);
        }
    }

    void transitioning(boolean entering) {
        if (entering) {
            if (owner == null) {
                Target target = automatic();
                if (target != null) prepare(target, false);
            }
            return;
        }
        Activity activity = host.activity();
        if (owner != null && starting && !active && (activity == null || !activity.isInPictureInPictureMode())) {
            finish(false, false);
        }
    }

    void modeChanged(boolean nowActive) {
        if (nowActive) {
            if (owner == null) {
                Target target = automatic();
                if (target != null) prepare(target, true);
            }
            if (owner != null) failures.remove(owner);
            active = owner != null;
            starting = false;
            updateSession();
            updateAutomatic();
            publishAll();
        } else {
            finish(true, dismissing);
        }
    }

    private void finish(boolean fromSystemExit, boolean wasDismissing) {
        Target target = owner;
        owner = null;
        active = starting = stopping = dismissing = false;
        if (presentation != null) {
            if (target instanceof VideoTarget) {
                VideoNode video = ((VideoTarget) target).video;
                presentation.removeView(video);
                if (!video.disposed() && inline != null) {
                    inline.addView(video, Math.min(Math.max(0, inlineIndex), inline.getChildCount()), inlineParams);
                }
            } else if (scaleHost != null) {
                scaleHost.releaseContent();
            }
            host.removeView(presentation);
        }
        presentation = null;
        scaleHost = null;
        inline = null;
        inlineParams = null;
        sourceRect = null;
        if (session != null) { session.release(); session = null; }
        updateAutomatic();
        publishAll();
        if (target != null && !targets.containsKey(target) && !target.disposed()) publish(target, "");
        clearPendingExit();
        if (fromSystemExit && target != null && !target.disposed()) {
            if (activityResumed) {
                host.post(() -> {
                    if (!target.disposed()) target.sendState("{\"action\":\"restore\"}");
                });
            } else if (host.getWindowVisibility() != View.VISIBLE) {
                if (!wasDismissing) {
                    host.post(() -> {
                        if (!target.disposed()) target.sendState("{\"action\":\"dismiss\"}");
                    });
                }
            } else {
                // On Android, onPictureInPictureModeChanged(false) runs before
                // onResume (expand/restore) or onStop (close/dismiss). Wait for
                // the lifecycle transition, with a fallback for embedded hosts
                // that do not forward Activity resume/stop callbacks.
                pendingExitTarget = target;
                pendingExitWasDismissing = wasDismissing;
                pendingExitFallback = () -> {
                    Activity activity = host.activity();
                    boolean restored = activity != null && !activity.isFinishing()
                            && host.getWindowVisibility() == View.VISIBLE;
                    resolvePendingExit(restored);
                };
                host.postDelayed(pendingExitFallback, 250);
            }
        }
    }

    private void updateSession() {
        if (!(owner instanceof VideoTarget)) return;
        VideoNode video = ((VideoTarget) owner).video;
        if (session == null) {
            session = new MediaSession(host.getContext(), "NSGoVideo");
            session.setCallback(new MediaSession.Callback() {
                @Override public void onPlay() { if (owner instanceof VideoTarget) ((VideoTarget) owner).video.start(); }
                @Override public void onPause() { if (owner instanceof VideoTarget) ((VideoTarget) owner).video.pause(); }
                @Override public void onSeekTo(long position) { if (owner instanceof VideoTarget) ((VideoTarget) owner).video.seek(position); }
            });
            session.setActive(true);
        }
        session.setMetadata(new MediaMetadata.Builder().putLong(MediaMetadata.METADATA_KEY_DURATION, video.getDuration()).build());
        session.setPlaybackState(new PlaybackState.Builder()
                .setActions(PlaybackState.ACTION_PLAY | PlaybackState.ACTION_PAUSE | PlaybackState.ACTION_PLAY_PAUSE | PlaybackState.ACTION_SEEK_TO)
                .setState(video.isPlaying() ? PlaybackState.STATE_PLAYING : PlaybackState.STATE_PAUSED, video.getCurrentPosition(), 1).build());
    }

    private void publishAll() {
        for (Target target : targets.keySet()) publish(target, "");
    }

    private void publish(Target target, String error) {
        if (!error.isEmpty()) failures.put(target, new Failure(target, error));
        Failure failure = failures.get(target);
        if (failure != null && failure.generation != target.generation()) {
            failures.remove(target);
            failure = null;
        }
        error = failure == null ? "" : failure.message;
        try {
            JSONObject state = new JSONObject()
                    .put("supported", supported())
                    .put("possible", possible(target))
                    .put("transitioning", owner == target && starting && !active)
                    .put("active", owner == target && active)
                    .put("error", error);
            String json = new JSONObject().put("state", state).toString();
            if (json.equals(targets.get(target))) return;
            if (targets.containsKey(target)) targets.put(target, json);
            target.sendState(json);
        } catch (JSONException impossible) {
            throw new AssertionError(impossible);
        }
    }

    /** Renders a crisp monochrome 24dp vector icon for Android PiP RemoteActions. */
    private static Icon renderActionIcon(Context context, String name) {
        float d = Math.max(1f, context.getResources().getDisplayMetrics().density);
        int size = Math.max(24, Math.round(24f * d));
        Bitmap bmp = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888);
        Canvas c = new Canvas(bmp);
        float u = size / 24f;
        Paint stroke = new Paint(Paint.ANTI_ALIAS_FLAG);
        stroke.setColor(Color.WHITE);
        stroke.setStyle(Paint.Style.STROKE);
        stroke.setStrokeWidth(2f * u);
        stroke.setStrokeCap(Paint.Cap.ROUND);
        stroke.setStrokeJoin(Paint.Join.ROUND);

        Paint fill = new Paint(Paint.ANTI_ALIAS_FLAG);
        fill.setColor(Color.WHITE);
        fill.setStyle(Paint.Style.FILL);

        String key = name == null ? "" : name;
        switch (key) {
            case "mic":
            case "mic-off": {
                c.drawRoundRect(new RectF(9f * u, 3f * u, 15f * u, 13f * u), 3f * u, 3f * u, stroke);
                c.drawArc(new RectF(6f * u, 6f * u, 18f * u, 16f * u), 0f, 180f, false, stroke);
                c.drawLine(12f * u, 16f * u, 12f * u, 21f * u, stroke);
                c.drawLine(9f * u, 21f * u, 15f * u, 21f * u, stroke);
                if ("mic-off".equals(key)) {
                    c.drawLine(4f * u, 4f * u, 20f * u, 20f * u, stroke);
                }
                break;
            }
            case "camera":
            case "camera-off": {
                c.drawRoundRect(new RectF(3f * u, 6f * u, 15f * u, 18f * u), 2f * u, 2f * u, stroke);
                Path lens = new Path();
                lens.moveTo(15f * u, 10f * u);
                lens.lineTo(21f * u, 7f * u);
                lens.lineTo(21f * u, 17f * u);
                lens.lineTo(15f * u, 14f * u);
                lens.close();
                c.drawPath(lens, stroke);
                if ("camera-off".equals(key)) {
                    c.drawLine(4f * u, 4f * u, 20f * u, 20f * u, stroke);
                }
                break;
            }
            case "hangup": {
                Path handset = new Path();
                handset.moveTo(3f * u, 15f * u);
                handset.quadTo(12f * u, 8f * u, 21f * u, 15f * u);
                stroke.setStrokeWidth(2.6f * u);
                c.drawPath(handset, stroke);
                c.drawCircle(5.5f * u, 15.5f * u, 1.8f * u, fill);
                c.drawCircle(18.5f * u, 15.5f * u, 1.8f * u, fill);
                break;
            }
            case "play": {
                Path tri = new Path();
                tri.moveTo(7f * u, 5f * u);
                tri.lineTo(19f * u, 12f * u);
                tri.lineTo(7f * u, 19f * u);
                tri.close();
                c.drawPath(tri, fill);
                break;
            }
            case "pause": {
                c.drawRoundRect(new RectF(6f * u, 5f * u, 10f * u, 19f * u), 1f * u, 1f * u, fill);
                c.drawRoundRect(new RectF(14f * u, 5f * u, 18f * u, 19f * u), 1f * u, 1f * u, fill);
                break;
            }
            default:
                c.drawCircle(12f * u, 12f * u, 5f * u, stroke);
                break;
        }
        return Icon.createWithBitmap(bmp);
    }
}
