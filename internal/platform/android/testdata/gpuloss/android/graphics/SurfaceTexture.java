package android.graphics;

public final class SurfaceTexture {
    public boolean released;
    public int bufferWidth, bufferHeight;
    /** The size of the buffer shown last, and of the viewport drawn into it. */
    public int shownWidth, shownHeight, drawnWidth, drawnHeight;
    public void release() { released = true; }
    public void setDefaultBufferSize(int width, int height) { bufferWidth = width; bufferHeight = height; }
}
