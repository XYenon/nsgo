//go:build android || nsgoandroidhost

package android

import (
	"context"
	"encoding/binary"
	"errors"
	"image"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// The canvas player reads one snapshot, independent of mounted views and
// their asynchronous image caches. Load before ask takes the pipe lock.
func (s *surface) renderDrawing(ctx context.Context, req *driver.RenderDrawingRequest) (*image.RGBA, error) {
	d := req.Drawing
	width, height, err := driver.RenderPixelSize(d, req.Size, req.Scale)
	if err != nil {
		return nil, err
	}
	var body writer
	body.u32(uint32(width))
	body.u32(uint32(height))
	body.points(req.Size.Width)
	body.points(req.Size.Height)
	body.float(float32(req.Scale))
	if err := s.writeRenderImages(ctx, &body, d); err != nil {
		return nil, err
	}
	writeDrawing(&body, d, s.canvasTextLanguageCap.Load())
	reply, err := imageDecodes.ask(ctx, featRenderDrawing, extRenderDrawing, func(w *writer) { w.buf = append(w.buf, body.buf...) })
	if err != nil {
		return nil, err
	}
	if reply.err != "" {
		return nil, errors.New(reply.err)
	}
	if reply.w != width || reply.h != height {
		return nil, errors.New("android: wrong rendered bitmap size")
	}
	return reply.rgba()
}

func (s *surface) writeRenderImages(ctx context.Context, w *writer, d *driver.Drawing) error {
	count := len(w.buf)
	w.u32(0)
	seen := make(map[string]bool)
	for i := range d.Ops {
		op := &d.Ops[i]
		img := d.Image(op)
		if img == nil {
			continue
		}
		src := *img
		src.ColorSpace = d.ImageColorSpace(op)
		key := src.Key()
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		w.str(key)
		if px := src.Pixels; px != nil {
			w.float(1)
			w.flags(true)
			w.u32(uint32(8 + len(px.Pix) + 1))
			w.u32(uint32(px.Rect.Dx()))
			w.u32(uint32(px.Rect.Dy()))
			w.buf = append(w.buf, px.Pix...)
			w.byte(byte(src.ColorSpace))
		} else {
			var decoded decodedImage
			var err error
			if src.Compressed != nil {
				decoded.data, err = decodeCompressedToPNG(src.Compressed)
				decoded.scale = 1
			} else {
				data, loadErr := imageload.Load(ctx, src, nil)
				if loadErr != nil {
					return loadErr
				}
				decoded, err = s.prepareImage(ctx, data, src.URI, driver.Size{})
			}
			if err != nil {
				return err
			}
			w.float(decoded.scale)
			w.flags(false)
			w.u32(uint32(len(decoded.data)))
			w.buf = append(w.buf, decoded.data...)
		}
		if err := checkMessage(msgExtended, len(w.buf)); err != nil {
			return err
		}
	}
	binary.BigEndian.PutUint32(w.buf[count:], uint32(len(seen)))
	return nil
}
