package android.opengl;

import android.graphics.SurfaceTexture;

public final class EGLSurface {
    public final int id;
    public final EGLDisplay display;
    public boolean destroyed;
    /** The window the surface draws for, and the buffer dequeued from it at the size the window had then. */
    SurfaceTexture window;
    int width, height;

    public EGLSurface(int id, EGLDisplay display) {
        this.id = id;
        this.display = display;
    }

    void dequeue() {
        if (window == null) return;
        width = window.bufferWidth;
        height = window.bufferHeight;
    }

    /** Shows the buffer with the viewport drawn into it, then dequeues the next one, as drivers that dequeue in eglSwapBuffers do. */
    void present(int viewportWidth, int viewportHeight) {
        if (window == null) return;
        window.shownWidth = width;
        window.shownHeight = height;
        window.drawnWidth = viewportWidth;
        window.drawnHeight = viewportHeight;
        dequeue();
    }
}
