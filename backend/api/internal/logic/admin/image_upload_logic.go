// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package admin

import (
	"context"
	"crypto/md5"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"api/internal/svc"
	"api/internal/types"
	"api/internal/utils"

	"github.com/zeromicro/go-zero/core/logx"
)

type ImageUploadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewImageUploadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ImageUploadLogic {
	return &ImageUploadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ImageUploadLogic) ImageUpload(req *types.ImageUploadReq, file multipart.File, filename string) (resp *types.BaseResponse, err error) {
	// 验证图片类型
	if req.Image_type != "avatar" && req.Image_type != "logo" {
		return &types.BaseResponse{Code: 400, Msg: "图片类型必须是 avatar 或 logo"}, nil
	}

	// 读取文件内容
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return &types.BaseResponse{Code: 500, Msg: "读取文件失败"}, err
	}

	// 计算 MD5
	hash := md5.Sum(fileBytes)
	md5Str := fmt.Sprintf("%x", hash)

	// 确定文件扩展名和保存路径
	var ext string
	if req.Image_type == "avatar" {
		// 头像：支持 JPEG 和 PNG
		ext = strings.ToLower(filepath.Ext(filename))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			return &types.BaseResponse{Code: 400, Msg: "头像仅支持 JPEG 和 PNG 格式"}, nil
		}
		if ext == ".jpg" {
			ext = ".jpeg"
		}
	} else {
		// Logo：仅支持 PNG
		ext = ".png"
	}

	// 创建 data/image 目录
	imageDir := "data/image"
	if err := os.MkdirAll(imageDir, 0755); err != nil {
		return &types.BaseResponse{Code: 500, Msg: "创建目录失败"}, err
	}

	// 临时保存原始文件
	tempPath := filepath.Join(imageDir, fmt.Sprintf("temp_%s%s", md5Str, ext))
	if err := os.WriteFile(tempPath, fileBytes, 0644); err != nil {
		return &types.BaseResponse{Code: 500, Msg: "保存临时文件失败"}, err
	}
	defer os.Remove(tempPath) // 处理完成后删除临时文件

	// 处理图片
	finalPath := filepath.Join(imageDir, fmt.Sprintf("%s%s", md5Str, ext))
	if req.Image_type == "avatar" {
		// 头像：裁切并缩放
		cropX := req.Crop_x
		cropY := req.Crop_y
		cropWidth := req.Crop_width
		cropHeight := req.Crop_height

		// 如果没有提供裁切参数，使用默认值（全图）
		if cropWidth == 0 {
			cropWidth = 1.0
		}
		if cropHeight == 0 {
			cropHeight = 1.0
		}

		if err := utils.ProcessAvatar(tempPath, cropX, cropY, cropWidth, cropHeight, finalPath); err != nil {
			return &types.BaseResponse{Code: 500, Msg: fmt.Sprintf("处理头像失败: %v", err)}, err
		}
	} else {
		// Logo：仅缩放
		if err := utils.ProcessLogo(tempPath, finalPath); err != nil {
			return &types.BaseResponse{Code: 500, Msg: fmt.Sprintf("处理 logo 失败: %v", err)}, err
		}
	}

	// 返回图片访问路径
	imageUrl := fmt.Sprintf("/api/image/%s%s", md5Str, ext)
	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
		Data: map[string]string{"url": imageUrl},
	}, nil
}
