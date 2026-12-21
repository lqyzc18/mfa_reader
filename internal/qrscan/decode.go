package qrscan

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"

	"github.com/kbinani/screenshot"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
)

// 放大重试的规模上限（放大后的像素数）：超过则跳过，避免内存激增。
const upscaleMaxPixels = 16 << 20

// decodeMaxEdge 是大图首次尝试的长边上限。整屏截图经常是 2K/4K，
// TRY_HARDER 的耗时随像素数上升；先缩到这个尺度通常仍能认出屏幕上的二维码。
const decodeMaxEdge = 1280

// FromFile 从图片文件解码二维码文本。
func FromFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return FromReader(f)
}

// FromReader 从图片流解码二维码文本。
func FromReader(r io.Reader) (string, error) {
	img, _, err := image.Decode(r)
	if err != nil {
		return "", fmt.Errorf("无法解码图片: %w", err)
	}
	return FromImage(img)
}

// FromImage 从内存图像解码二维码，供用户手动选择的图片使用。
// 大图先缩小再认：屏幕截图的像素数会让 TRY_HARDER 慢到数秒。
// 缩小后仍失败就回退原图；小图识别失败时再放大一倍。
func FromImage(img image.Image) (string, error) {
	if scaled := fitLongEdge(img, decodeMaxEdge); scaled != img {
		if text, err := decode(scaled); err == nil {
			return text, nil
		}
	}
	if text, err := decode(img); err == nil {
		return text, nil
	}
	if enlarged := upscale(img); enlarged != nil {
		if text, err := decode(enlarged); err == nil {
			return text, nil
		}
	}
	return "", fmt.Errorf("未识别到二维码")
}

// fitLongEdge 把长边收到 maxEdge 以内。未超出时返回原图，调用方用指针比较判断是否缩过。
// 截图的 Bounds 可能不从原点开始（副屏），这里按宽高换算，不假设 Min 是 (0,0)。
func fitLongEdge(src image.Image, maxEdge int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	long := max(w, h)
	if long <= maxEdge || w <= 0 || h <= 0 {
		return src
	}
	scale := float64(maxEdge) / float64(long)
	nw := max(1, int(float64(w)*scale))
	nh := max(1, int(float64(h)*scale))
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}

// decode 单次解码尝试，开启 TRY_HARDER 提升容错。
func decode(img image.Image) (string, error) {
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", err
	}
	hints := map[gozxing.DecodeHintType]interface{}{
		gozxing.DecodeHintType_TRY_HARDER: true,
	}
	result, err := qrcode.NewQRCodeReader().Decode(bmp, hints)
	if err != nil {
		return "", err
	}
	return result.GetText(), nil
}

// upscale 把图像放大一倍；放大后规模过大时返回 nil 表示跳过。
func upscale(src image.Image) image.Image {
	b := src.Bounds()
	if b.Dx()*b.Dy()*4 > upscaleMaxPixels {
		return nil
	}
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx()*2, b.Dy()*2))
	draw.BiLinear.Scale(dst, dst.Bounds(), src, b, draw.Over, nil)
	return dst
}

// FromScreenshot 只解码缩小后的图像。
// 截图导入会连试多次、并覆盖全部显示器，原图回退和放大都会把一次失败拖到数秒。
// 用户手动选择的图片仍走 FromImage。
func FromScreenshot(img image.Image) (string, error) {
	return decode(fitLongEdge(img, decodeMaxEdge))
}

// FromDisplays 截取全部显示器并尝试解码二维码。
func FromDisplays() (string, error) {
	n := screenshot.NumActiveDisplays()
	if n <= 0 {
		return "", fmt.Errorf("没有可用的显示器")
	}
	var last error
	for i := 0; i < n; i++ {
		bounds := screenshot.GetDisplayBounds(i)
		img, err := screenshot.CaptureRect(bounds)
		if err != nil {
			last = err
			continue
		}
		text, err := FromScreenshot(img)
		if err == nil {
			return text, nil
		}
		last = err
	}
	if last == nil {
		last = fmt.Errorf("未识别到二维码")
	}
	return "", last
}
