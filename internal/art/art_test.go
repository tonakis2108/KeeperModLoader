package art

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalThumbnail(t *testing.T) {
	dir := t.TempDir()
	for _, key := range []string{"LOCALAPPDATA", "XDG_CACHE_HOME", "HOME"} {
		t.Setenv(key, dir)
	}
	const id = "../../example"
	path := filepath.Join(dir, "cover")
	write := func(data []byte) {
		t.Helper()
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, format := range []string{"png", "jpeg"} {
		var b bytes.Buffer
		src := image.NewRGBA(image.Rect(0, 0, 1024, 576))
		var err error
		if format == "png" {
			err = png.Encode(&b, src)
		} else {
			err = jpeg.Encode(&b, src, nil)
		}
		if err != nil {
			t.Fatal(err)
		}
		write(append(b.Bytes(), []byte("discard-me")...))
		if err = ImportFile(id, path); err != nil {
			t.Fatal(err)
		}
		encoded, ok := strings.CutPrefix(Cached(id), "data:image/png;base64,")
		if !ok || Cached("unknown") != "" {
			t.Fatal("cache mismatch")
		}
		data, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil || bytes.Contains(data, []byte("discard-me")) {
			t.Fatal("unexpected output")
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width != 512 || cfg.Height != 288 {
			t.Fatal(cfg, err)
		}
	}
	previous := Cached(id)
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4097, 1))); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{[]byte("invalid"), b.Bytes(), make([]byte, (4<<20)+1)} {
		write(bad)
		if ImportFile(id, path) == nil || Cached(id) != previous {
			t.Fatal("bad replacement damaged thumbnail")
		}
	}
	if Save(id, []byte("invalid")) == nil {
		t.Fatal("accepted corrupt update")
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(cacheDir, "KeeperLoader", "thumbnails", filename(id)), []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if Cached(id) != "" {
		t.Fatal("corrupt cache read")
	}
	if Clear(id) != nil || Clear(id) != nil || Cached(id) != "" {
		t.Fatal("cache removal")
	}
}
