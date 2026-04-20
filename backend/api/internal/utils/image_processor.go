package utils

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
)

// ProcessAvatar 处理头像图片：裁切并缩放到 50x50
// 支持 JPEG 和 PNG 格式
func ProcessAvatar(srcPath string, cropX, cropY, cropWidth, cropHeight float64, outputPath string) error {
	// 打开源图片
	img, err := imaging.Open(srcPath)
	if err != nil {
		return fmt.Errorf("打开图片失败: %w", err)
	}

	// 获取图片尺寸
	bounds := img.Bounds()
	imgWidth := float64(bounds.Dx())
	imgHeight := float64(bounds.Dy())

	// 计算实际裁切坐标（从归一化坐标转换为像素坐标）
	actualX := int(cropX * imgWidth)
	actualY := int(cropY * imgHeight)
	actualWidth := int(cropWidth * imgWidth)
	actualHeight := int(cropHeight * imgHeight)

	// 确保裁切区域在图片范围内
	if actualX < 0 {
		actualX = 0
	}
	if actualY < 0 {
		actualY = 0
	}
	if actualX+actualWidth > bounds.Dx() {
		actualWidth = bounds.Dx() - actualX
	}
	if actualY+actualHeight > bounds.Dy() {
		actualHeight = bounds.Dy() - actualY
	}

	// 裁切图片
	cropped := imaging.Crop(img, image.Rect(actualX, actualY, actualX+actualWidth, actualY+actualHeight))

	// 缩放到 50x50
	resized := imaging.Resize(cropped, 50, 50, imaging.Lanczos)

	// 保存图片
	return saveImage(resized, outputPath)
}

// ProcessLogo 处理 logo 图片：缩放到 20x20
// 仅支持 PNG 格式
func ProcessLogo(srcPath string, outputPath string) error {
	// 打开源图片
	img, err := imaging.Open(srcPath)
	if err != nil {
		return fmt.Errorf("打开图片失败: %w", err)
	}

	// 缩放到 20x20
	resized := imaging.Resize(img, 20, 20, imaging.Lanczos)

	// 保存为 PNG
	return saveImageAsPNG(resized, outputPath)
}

// saveImage 保存图片，根据扩展名自动选择格式
func saveImage(img image.Image, outputPath string) error {
	ext := strings.ToLower(filepath.Ext(outputPath))
	switch ext {
	case ".jpg", ".jpeg":
		return saveImageAsJPEG(img, outputPath)
	case ".png":
		return saveImageAsPNG(img, outputPath)
	default:
		return fmt.Errorf("不支持的图片格式: %s", ext)
	}
}

// saveImageAsJPEG 保存为 JPEG 格式
func saveImageAsJPEG(img image.Image, outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	return jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
}

// saveImageAsPNG 保存为 PNG 格式
func saveImageAsPNG(img image.Image, outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer file.Close()

	return png.Encode(file, img)
}
