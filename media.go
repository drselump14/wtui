package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	_ "golang.org/x/image/webp" // WhatsApp stickers are WebP
)

// Target size for the inline preview. Rendered into a handful of terminal
// cells, so there's no point shipping a multi-megapixel photo: re-encoding
// full-resolution JPEGs as lossless PNG made both the encode and the
// base64 transfer through the pty painfully slow.
const (
	previewMaxW = 480
	previewMaxH = 300
)

type mediaDownloadResult struct {
	Path string `json:"path"`
}

func (wacliBackend) DownloadMedia(chatJID, msgID string) (string, error) {
	var env envelope[mediaDownloadResult]
	// --retry-on-phone: if WhatsApp's server has already dropped the media
	// (HTTP 403/404/410, e.g. an old message, or one whose cached original
	// pruneWacliMedia deleted), ask the phone to re-upload it.
	if err := runWacli(&env, "media", "download", "--chat", chatJID, "--id", msgID, "--retry-on-phone"); err != nil {
		return "", err
	}
	if !env.Success {
		return "", fmt.Errorf("wacli: %s", deref(env.Error))
	}
	if env.Data.Path == "" {
		return "", fmt.Errorf("media download: empty path in response")
	}
	touchFile(env.Data.Path)
	return env.Data.Path, nil
}

// touchFile sets path's mtime to now, marking it as recently used so the
// age-based pruning (pruneWacliMedia, pruneThumbCache) keeps it.
func touchFile(path string) {
	now := time.Now()
	os.Chtimes(path, now, now)
}

// mediaMaxAge is how long a downloaded WhatsApp original can go unused
// (not opened or previewed in wtui; see touchFile) before pruneWacliMedia
// deletes it. Deleting is recoverable: wacli re-downloads a missing file,
// falling back to asking the phone (--retry-on-phone) once WhatsApp's
// server has expired it.
const mediaMaxAge = 90 * 24 * time.Hour

// wacliMediaDirs returns every wacli account's media store directory:
// $WACLI_STORE_DIR (or ~/.wacli)/accounts/*/media.
func wacliMediaDirs() []string {
	root := os.Getenv("WACLI_STORE_DIR")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil
		}
		root = filepath.Join(home, ".wacli")
	}
	dirs, _ := filepath.Glob(filepath.Join(root, "accounts", "*", "media"))
	return dirs
}

// pruneWacliMedia deletes downloaded WhatsApp media files not used in
// mediaMaxAge, then removes the per-message directories that leaves empty.
// Meant to run once per start, in the background, for the WhatsApp backend
// only (Apple Messages attachments are Messages.app's own files).
func pruneWacliMedia() {
	cutoff := time.Now().Add(-mediaMaxAge)
	for _, root := range wacliMediaDirs() {
		var dirs []string
		filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if path != root {
					dirs = append(dirs, path)
				}
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			if info, err := d.Info(); err == nil && info.ModTime().Before(cutoff) {
				os.Remove(path)
			}
			return nil
		})
		// Deepest first, so a parent empties out after its children go.
		// os.Remove refuses non-empty directories, so this only drops
		// the ones the pass above emptied (or that were already empty).
		for i := len(dirs) - 1; i >= 0; i-- {
			os.Remove(dirs[i])
		}
	}
}

// saveMediaToDownloads downloads msgID's media (via downloadMedia, which
// no-ops if it's already cached) and copies it into ~/Downloads so it
// ends up somewhere the user can find it outside wacli's internal media
// store. filename is the message's own Filename (set for document sends);
// when it's "" (images, videos, stickers), the name is msgID plus an
// extension picked from mimeType — not the cached file's own basename,
// which wacli names things like "message-<ID>.jfif" for a plain JPEG.
func saveMediaToDownloads(chatJID, msgID, filename, mimeType string) (string, error) {
	src, err := be.DownloadMedia(chatJID, msgID)
	if err != nil {
		return "", err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	name := filename
	if name == "" {
		ext := extFromMime(mimeType)
		if ext == "" {
			ext = filepath.Ext(src)
		}
		name = msgID + ext
	}
	dest := uniquePath(filepath.Join(home, "Downloads", name))

	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.Create(dest)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dest)
		return "", err
	}
	if err := out.Close(); err != nil {
		return "", err
	}
	return dest, nil
}

// extFromMime returns the conventional file extension for a WhatsApp
// media MIME type, or "" if mimeType is empty or unrecognized — wacli's
// own cached-file extension (e.g. ".jfif" for a plain JPEG) is a fallback
// the caller uses instead, not this function.
func extFromMime(mimeType string) string {
	mimeType, _, _ = strings.Cut(mimeType, ";") // drop any "; codecs=..." parameter
	switch strings.ToLower(strings.TrimSpace(mimeType)) {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case "video/mp4":
		return ".mp4"
	case "video/3gpp":
		return ".3gp"
	case "audio/ogg":
		return ".ogg"
	case "audio/mpeg":
		return ".mp3"
	case "audio/mp4", "audio/aac":
		return ".m4a"
	case "application/pdf":
		return ".pdf"
	}
	return ""
}

// uniquePath appends " (n)" before path's extension, trying n = 1, 2, …,
// until it names a file that doesn't exist yet, so saving the same media
// twice doesn't clobber the first copy.
func uniquePath(path string) string {
	if _, err := os.Stat(path); err != nil {
		return path
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for i := 1; ; i++ {
		candidate := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(candidate); err != nil {
			return candidate
		}
	}
}

// canExtractGifFrame reports whether ffmpeg is on PATH, needed to pull a
// still frame out of a "gif" message's underlying video file for the
// inline preview.
func canExtractGifFrame() bool {
	_, err := exec.LookPath("ffmpeg")
	return err == nil
}

// extractVideoFrame pulls the first frame of a video file (WhatsApp "gif"
// messages are really short looping videos) out to a temp PNG file via
// ffmpeg, for loadImagePNG to downscale and re-encode like any other
// image. The caller must remove the returned path.
func extractVideoFrame(path string) (string, error) {
	tmp, err := os.CreateTemp("", "wacli-frame-*.png")
	if err != nil {
		return "", err
	}
	tmp.Close()
	cmd := exec.Command("ffmpeg", "-y", "-i", path, "-frames:v", "1", tmp.Name())
	if out, err := cmd.CombinedOutput(); err != nil {
		os.Remove(tmp.Name())
		return "", fmt.Errorf("ffmpeg: %w: %s", err, out)
	}
	return tmp.Name(), nil
}

// readThumbCache returns the cached preview PNG for source media path, if
// one exists (see thumbCachePath).
// syncPreviewSuffix names the downscaled PNG `wacli sync --download-media
// --media-preview WxH` writes next to each image or sticker it downloads
// (wacli's app.MediaPreviewSuffix).
const syncPreviewSuffix = ".preview.png"

// readSyncPreview returns the sync-written preview for the media file at
// path, if there is one no bigger than wtui's own preview size (a larger
// one would just be slower to transmit; loadImagePNG makes a fitting one).
func readSyncPreview(path string) (data []byte, w, h int, ok bool) {
	p := path + syncPreviewSuffix
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, 0, 0, false
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > previewMaxW || cfg.Height > previewMaxH {
		return nil, 0, 0, false
	}
	// Keep it alongside its original through pruneWacliMedia's mtime check.
	touchFile(p)
	return data, cfg.Width, cfg.Height, true
}

func readThumbCache(path string) (data []byte, w, h int, ok bool) {
	cp := thumbCachePath(path)
	if cp == "" {
		return nil, 0, 0, false
	}
	data, err := os.ReadFile(cp)
	if err != nil {
		return nil, 0, 0, false
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, false
	}
	// Bump mtime on every hit so pruneThumbCache expires by last use,
	// not by creation: a thumbnail you keep scrolling past stays cached.
	touchFile(cp)
	return data, cfg.Width, cfg.Height, true
}

// thumbMaxAge is how long a cached preview can go unused before
// pruneThumbCache deletes it.
const thumbMaxAge = 30 * 24 * time.Hour

// thumbCacheDir is where preview PNGs are cached, or "" if the OS has no
// user cache dir.
func thumbCacheDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "wtui", "thumbs")
}

// pruneThumbCache deletes cached previews not used in thumbMaxAge (see
// readThumbCache's mtime bump), plus any .tmp file left behind by a write
// interrupted more than an hour ago. Meant to run once per start, in the
// background; a removed thumbnail is just re-rendered from the original
// media on its next view.
func pruneThumbCache() {
	dir := thumbCacheDir()
	if dir == "" {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	now := time.Now()
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		maxAge := thumbMaxAge
		if strings.HasSuffix(e.Name(), ".tmp") {
			maxAge = time.Hour
		}
		if now.Sub(info.ModTime()) > maxAge {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// writeThumbCache stores data as source media path's cached preview PNG,
// best-effort (a failed write just means the next load decodes again).
func writeThumbCache(path string, data []byte) {
	cp := thumbCachePath(path)
	if cp == "" || os.MkdirAll(filepath.Dir(cp), 0o755) != nil {
		return
	}
	tmp := cp + ".tmp"
	if os.WriteFile(tmp, data, 0o644) == nil {
		os.Rename(tmp, cp)
	}
}

// thumbCachePath names the on-disk cache file for path's downscaled preview
// PNG, keyed by path, size and preview size so a replaced source or a
// changed previewMaxW/H misses. Returns "" if path can't be stat'd or there's
// no user cache dir. A cached thumbnail's own dimensions stand in for the
// original's: fitImage only needs the aspect ratio, which downscale keeps.
func thumbCachePath(path string) string {
	fi, err := os.Stat(path)
	if err != nil {
		return ""
	}
	dir := thumbCacheDir()
	if dir == "" {
		return ""
	}
	// Not keyed on mtime: touchFile bumps the original's mtime on every use.
	sum := sha1.Sum(fmt.Appendf(nil, "%s|%d|%dx%d", path, fi.Size(), previewMaxW, previewMaxH))
	return filepath.Join(dir, hex.EncodeToString(sum[:])+".png")
}

// loadImagePNG reads an image file (jpeg, png, or webp — stickers are
// WebP — whatever Go's image package can decode by magic bytes) and
// re-encodes it as PNG, since the kitty graphics protocol's f=100 format
// only accepts PNG. It also returns the (pre-downscale) pixel dimensions,
// so the caller can size the terminal-cell box to match the image's
// actual aspect ratio. Animated WebP stickers decode as their first frame
// only; x/image/webp doesn't support animation.
func loadImagePNG(path string) (png_ []byte, w, h int, err error) {
	// Go can't decode HEIC (iPhone photos in Apple Messages) or TIFF;
	// macOS's sips converts them to a temporary PNG first.
	switch strings.ToLower(filepath.Ext(path)) {
	case ".heic", ".heif", ".tif", ".tiff":
		tmp, err := os.CreateTemp("", "wtui-preview-*.png")
		if err != nil {
			return nil, 0, 0, err
		}
		tmp.Close()
		defer os.Remove(tmp.Name())
		if out, err := exec.Command("sips", "-s", "format", "png", path, "--out", tmp.Name()).CombinedOutput(); err != nil {
			return nil, 0, 0, fmt.Errorf("sips: %w: %s", err, out)
		}
		path = tmp.Name()
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, 0, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, 0, 0, err
	}
	b := img.Bounds()
	w, h = b.Dx(), b.Dy()

	img = downscale(img, previewMaxW, previewMaxH)

	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, 0, 0, err
	}
	return buf.Bytes(), w, h, nil
}

// downscale does a cheap nearest-neighbor resize down to fit within
// maxW x maxH, preserving aspect ratio. Quality doesn't matter much at
// the target size (a handful of terminal cells); speed does.
func downscale(img image.Image, maxW, maxH int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= maxW && h <= maxH {
		return img
	}
	scale := min(float64(maxW)/float64(w), float64(maxH)/float64(h))
	dw, dh := int(float64(w)*scale), int(float64(h)*scale)
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		sy := b.Min.Y + y*h/dh
		for x := 0; x < dw; x++ {
			sx := b.Min.X + x*w/dw
			dst.Set(x, y, img.At(sx, sy))
		}
	}
	return dst
}
