// Package art is deliberately separate from mod installation. Its only output
// is a small re-encoded PNG. No package can supply a network endpoint.
package art

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

var invalid = errors.New("Choose a PNG, JPEG or WebP up to 4 MiB. Existing artwork was kept.")

func read(r io.Reader, limit int64) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(r, limit+1))
	if e != nil || int64(len(b)) > limit {
		return nil, invalid
	}
	return b, nil
}
func raster(b []byte, kind string, cache bool) (image.Image, error) {
	cfg, format, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 || cfg.Width*cfg.Height > 8_000_000 || "image/"+format != kind {
		return nil, invalid
	}
	if cache && (cfg.Width > 512 || cfg.Height > 288 || format != "png") {
		return nil, invalid
	}
	src, actual, e := image.Decode(bytes.NewReader(b))
	if e != nil || actual != format || src.Bounds().Dx() != cfg.Width || src.Bounds().Dy() != cfg.Height {
		return nil, invalid
	}
	return src, nil
}
func cleanImage(b []byte, kind string) ([]byte, error) {
	src, e := raster(b, kind, false)
	if e != nil {
		return nil, e
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if w > 512 {
		h = max(1, h*512/w)
		w = 512
	}
	if h > 288 {
		w = max(1, w*288/h)
		h = 288
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	var out bytes.Buffer
	if png.Encode(&out, dst) != nil {
		return nil, invalid
	}
	return out.Bytes(), nil
}

// ImportFile only receives a path chosen in the native file picker.
func ImportFile(id, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4<<20 {
		return invalid
	}
	b, err := read(f, 4<<20)
	if err != nil {
		return err
	}
	_, format, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || (format != "png" && format != "jpeg" && format != "webp") {
		return invalid
	}
	data, err := cleanImage(b, "image/"+format)
	if err != nil {
		return err
	}
	return Save(id, data)
}

func filename(id string) string {
	return fmt.Sprintf("%x.png", sha256.Sum256([]byte("graveyardkeeper/"+id)))
}
func cache(create bool) (*os.Root, error) {
	base, e := os.UserCacheDir()
	if e != nil {
		return nil, e
	}
	dir := filepath.Join(base, "KeeperLoader", "thumbnails")
	if create {
		if e = os.MkdirAll(dir, 0700); e != nil {
			return nil, e
		}
	}
	return os.OpenRoot(dir)
}
func Cached(id string) string {
	root, e := cache(false)
	if e != nil {
		return ""
	}
	defer root.Close()
	f, e := root.Open(filename(id))
	if e != nil {
		return ""
	}
	defer f.Close()
	b, e := read(f, 768<<10)
	if e != nil {
		return ""
	}
	if _, e = raster(b, "image/png", true); e != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b)
}
func Clear(id string) error {
	root, e := cache(false)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	defer root.Close()
	e = root.Remove(filename(id))
	if os.IsNotExist(e) {
		return nil
	}
	return e
}
func Save(id string, b []byte) error {
	if _, e := raster(b, "image/png", true); e != nil {
		return e
	}
	root, e := cache(true)
	if e != nil {
		return e
	}
	defer root.Close()
	tmp := fmt.Sprintf("%s.%d.tmp", filename(id), time.Now().UnixNano())
	f, e := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer root.Remove(tmp)
	_, e = f.Write(b)
	ec := f.Close()
	if e != nil {
		return e
	}
	if ec != nil {
		return ec
	}
	return root.Rename(tmp, filename(id))
}
