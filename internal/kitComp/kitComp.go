/*
 * kitComp.go Comp-difine
 * by:Leftyer
 * dt:2025-11-01
 */
package kitComp

import (
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/chai2010/webp"
	"github.com/gen2brain/go-fitz"
)

/* Comp-config-difine by:Leftyer dt:2025-11-01 */
type CompConfig struct {
	InputPath  string  /* 输入文件路径 */
	OutPutPath string  /* 输出文件路径 */
	FileType   int     /* 1:PNG 2:JPEG 3:WebP */
	Lossless   bool    /* WebP 是否无损 */
	Quality    float32 /* WebP 质量(0–100) */
	DPI        int     /* PDF 渲染 DPI（默认144，会被转为float64） */
	MaxWidth   int     /* 输出最大宽度（0 不限制） */
	MaxHeight  int     /* 输出最大高度（0 不限制） */
}

/*---------------  基础压缩接口 ---------------*/

/* Comp-Image by:Leftyer dt:2025-11-01 */
func CompImg(c CompConfig) error {
	f, err := os.Open(c.InputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return err
	}

	img = resizeImage(img, c.MaxWidth, c.MaxHeight)

	o, err := os.Create(c.OutPutPath)
	if err != nil {
		return err
	}
	defer o.Close()

	switch c.FileType {
	case 1: /* PNG */
		return (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(o, img)
	case 2: /* JPEG */
		return jpeg.Encode(o, img, &jpeg.Options{Quality: int(c.Quality)})
	case 3: /* WebP */
		return webp.Encode(o, img, &webp.Options{
			Lossless: c.Lossless,
			Quality:  c.Quality,
		})
	}
	return fmt.Errorf("unknown FileType %d", c.FileType)
}

/* Comp-Any2WebP by:Leftyer dt:2025-11-01 */
func CompWebpBr(c CompConfig) error {
	ext := strings.ToLower(filepath.Ext(c.InputPath))
	switch ext {
	case ".pdf":
		return pdf2WebP(c)
	case ".gif":
		return gif2WebP(c)
	case ".png", ".jpg", ".jpeg", ".tiff", ".bmp", ".tif":
		return staticImg2WebP(c)
	}
	return fmt.Errorf("unsupported input ext: %s", ext)
}

/*---------------  PDF 转 WebP ---------------*/

/* pdf2WebP by:Leftyer dt:2025-11-01 */
func pdf2WebP(c CompConfig) error {
	doc, err := fitz.New(c.InputPath)
	if err != nil {
		return err
	}
	defer doc.Close()

	if doc.NumPage() < 1 {
		return fmt.Errorf("empty pdf")
	}

	dpi := float64(144)
	if c.DPI > 0 {
		dpi = float64(c.DPI)
	}

	img, err := doc.ImageDPI(0, dpi)
	if err != nil {
		return err
	}

	rgba := imageToRGBA(img)
	rgba = resizeRGBA(rgba, c.MaxWidth, c.MaxHeight)

	return saveWebP(c.OutPutPath, rgba, c.Lossless, c.Quality)
}

/*---------------  其他格式转 WebP ---------------*/

/* gif2WebP by:Leftyer dt:2025-11-01 */
func gif2WebP(c CompConfig) error {
	f, err := os.Open(c.InputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	first, err := gif.Decode(f)
	if err != nil {
		return err
	}

	rgba := imageToRGBA(first)
	rgba = resizeRGBA(rgba, c.MaxWidth, c.MaxHeight)
	return saveWebP(c.OutPutPath, rgba, c.Lossless, c.Quality)
}

/* staticImg2WebP by:Leftyer dt:2025-11-01 */
func staticImg2WebP(c CompConfig) error {
	f, err := os.Open(c.InputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return err
	}

	rgba := imageToRGBA(img)
	rgba = resizeRGBA(rgba, c.MaxWidth, c.MaxHeight)
	return saveWebP(c.OutPutPath, rgba, c.Lossless, c.Quality)
}

/*---------------  工具函数 ---------------*/

/* saveWebP by:Leftyer dt:2025-11-01 */
func saveWebP(outPath string, img image.Image, lossless bool, quality float32) error {
	o, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer o.Close()

	return webp.Encode(o, img, &webp.Options{
		Lossless: lossless,
		Quality:  quality,
	})
}

/* imageToRGBA by:Leftyer dt:2025-11-01 */
/* 把所有图片格式统一转为 *image.RGBA */
func imageToRGBA(img image.Image) *image.RGBA {
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba
	}
	bounds := img.Bounds()
	rgba := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x, y, img.At(x, y))
		}
	}
	return rgba
}

/* resizeRGBA by:Leftyer dt:2025-11-01 */
/* *image.RGBA 的缩放，返回类型严格匹配 */
func resizeRGBA(img *image.RGBA, maxW, maxH int) *image.RGBA {
	if maxW <= 0 && maxH <= 0 {
		return img
	}

	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	scaleW, scaleH := 1.0, 1.0
	if maxW > 0 && w > maxW {
		scaleW = float64(maxW) / float64(w)
	}
	if maxH > 0 && h > maxH {
		scaleH = float64(maxH) / float64(h)
	}

	scale := math.Min(scaleW, scaleH)
	if scale >= 1 {
		return img
	}

	newW := int(float64(w) * scale)
	newH := int(float64(h) * scale)
	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))

	for y := range newH {
		for x := range newW {
			srcX := int(float64(x) / scale)
			srcY := int(float64(y) / scale)
			dst.Set(x, y, img.RGBAAt(srcX, srcY))
		}
	}
	return dst
}

/* resizeImage */
func resizeImage(img image.Image, maxW, maxH int) image.Image {
	return resizeRGBA(imageToRGBA(img), maxW, maxH)
}
