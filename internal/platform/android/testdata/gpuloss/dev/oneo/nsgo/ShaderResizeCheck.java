package dev.oneo.nsgo;

import android.content.Context;
import android.graphics.SurfaceTexture;
import android.opengl.EGL14;
import android.os.Handler;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;

/** Resizes a still ShaderNode over EGL surfaces that hold a buffer of the old size for the first frame after it. */
public final class ShaderResizeCheck {
    private static byte[] shader() throws IOException {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        DataOutputStream out = new DataOutputStream(bytes);
        out.writeInt(21);
        out.writeByte(ShaderNode.FILL);
        out.writeByte(0); // reads
        out.writeByte(0); // flags
        out.writeDouble(0); // margin
        out.writeDouble(1); // render scale
        out.writeByte(1); // has program
        Protocol.writeString(out, "void main() {}");
        out.writeInt(0); // offsets
        out.writeInt(16); // uniform block size
        out.writeInt(0); // images
        out.writeInt(0); // lanes
        out.writeInt(0); // bound nodes
        out.writeInt(0); // image sources
        return bytes.toByteArray();
    }

    private static void check(boolean ok, String message) {
        if (!ok) throw new AssertionError(message);
    }

    /** Resizes node as TextureView does, which sizes the texture's buffers before it tells its listener. */
    private static void resize(ShaderNode node, SurfaceTexture texture, int width, int height) {
        node.testWidth = width;
        node.testHeight = height;
        texture.setDefaultBufferSize(width, height);
        int before = EGL14.swapSuccessCount;
        node.onSurfaceTextureSizeChanged(texture, width, height);
        Handler.drain();
        String size = width + "x" + height;
        check(texture.shownWidth == width && texture.shownHeight == height,
                "after a resize to " + size + " the view shows a " + texture.shownWidth + "x" + texture.shownHeight + " buffer");
        check(texture.drawnWidth == width && texture.drawnHeight == height,
                "after a resize to " + size + " the frame covers " + texture.drawnWidth + "x" + texture.drawnHeight);
        check(EGL14.swapSuccessCount - before <= 2, "a resize drew " + (EGL14.swapSuccessCount - before) + " frames, want at most 2");
    }

    public static void main(String[] args) throws Exception {
        ShaderNode node = new ShaderNode(new Context(), new CanvasImages<>());
        SurfaceTexture texture = new SurfaceTexture();
        node.testWidth = 342;
        node.testHeight = 256;
        texture.setDefaultBufferSize(342, 256);
        node.set(new DataInputStream(new ByteArrayInputStream(shader())));
        node.onSurfaceTextureAvailable(texture, 342, 256);
        Handler.drain();

        resize(node, texture, 307, 230);
        resize(node, texture, 342, 256);

        int before = EGL14.swapSuccessCount;
        node.draw();
        Handler.drain();
        check(EGL14.swapSuccessCount == before + 1, "a frame with no resize drew " + (EGL14.swapSuccessCount - before) + " times, want 1");
    }
}
