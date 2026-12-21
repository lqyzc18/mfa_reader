package qrscan

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"
	"testing"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
)

// encodeQR 生成一张二维码 PNG，用于验证解码链路。
func encodeQR(t *testing.T, content string, size int) []byte {
	t.Helper()
	code, err := qr.Encode(content, qr.M, qr.Auto)
	if err != nil {
		t.Fatalf("encode qr: %v", err)
	}
	scaled, err := barcode.Scale(code, size, size)
	if err != nil {
		t.Fatalf("scale qr: %v", err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, scaled); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestFromReaderDecodesQR(t *testing.T) {
	const content = "otpauth://totp/Test:user?secret=JBSWY3DPEHPK3PXP&issuer=Test"
	if got, err := FromReader(bytes.NewReader(encodeQR(t, content, 256))); err != nil || got != content {
		t.Fatalf("FromReader = %q, %v; want %q", got, err, content)
	}
}

// 小尺寸二维码（每个模块仅几像素）同样要能识别。
func TestFromImageDecodesSmallQR(t *testing.T) {
	const content = "JBSWY3DPEHPK3PXP"
	img, _, err := image.Decode(bytes.NewReader(encodeQR(t, content, 64)))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := FromImage(img); err != nil || got != content {
		t.Fatalf("FromImage = %q, %v; want %q", got, err, content)
	}
}

func TestFromReaderRejectsNonImage(t *testing.T) {
	if _, err := FromReader(strings.NewReader("not an image")); err == nil {
		t.Fatal("非图片内容应返回错误")
	}
}

func TestFitLongEdge(t *testing.T) {
	small := image.NewRGBA(image.Rect(0, 0, 100, 80))
	if got := fitLongEdge(small, decodeMaxEdge); got != small {
		t.Fatal("小图应原样返回")
	}

	// 副屏截图的 Bounds 不一定从原点开始。
	large := image.NewRGBA(image.Rect(1920, 0, 1920+2560, 1440))
	got := fitLongEdge(large, 1280)
	b := got.Bounds()
	if b.Dx() != 1280 || b.Dy() != 720 {
		t.Fatalf("缩放尺寸 = %v，期望 1280x720", b)
	}
}

func TestFromImageDecodesQROnLargeCanvas(t *testing.T) {
	const content = "otpauth://totp/Test:user?secret=JBSWY3DPEHPK3PXP&issuer=Test"
	qrImg, _, err := image.Decode(bytes.NewReader(encodeQR(t, content, 256)))
	if err != nil {
		t.Fatal(err)
	}
	canvas := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	qb := qrImg.Bounds()
	draw.Draw(canvas, qb.Add(image.Pt(80, 80)), qrImg, qb.Min, draw.Over)

	scaled := fitLongEdge(canvas, decodeMaxEdge)
	if scaled == canvas {
		t.Fatal("大图应先缩小")
	}
	if text, err := decode(scaled); err != nil || text != content {
		t.Fatalf("缩小后应能识别，got %q, %v", text, err)
	}
	if got, err := FromImage(canvas); err != nil || got != content {
		t.Fatalf("FromImage = %q, %v; want %q", got, err, content)
	}
	if got, err := FromScreenshot(canvas); err != nil || got != content {
		t.Fatalf("FromScreenshot = %q, %v; want %q", got, err, content)
	}
}

func TestUpscaleBounds(t *testing.T) {
	if got := upscale(image.NewRGBA(image.Rect(0, 0, 4000, 4000))); got != nil {
		t.Fatal("放大后规模过大时应跳过")
	}
	got := upscale(image.NewRGBA(image.Rect(0, 0, 100, 80)))
	if got == nil || got.Bounds().Dx() != 200 || got.Bounds().Dy() != 160 {
		t.Fatalf("小图应放大一倍，实际 %v", got.Bounds())
	}
}
