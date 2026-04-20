// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package admin

import (
	"fmt"
	"net/http"

	"api/internal/logic/admin"
	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func ImageUploadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 解析 multipart form
		if err := r.ParseMultipartForm(10 << 20); err != nil { // 10MB
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		var req types.ImageUploadReq
		req.Image_type = r.FormValue("image_type")
		if cropX := r.FormValue("crop_x"); cropX != "" {
			if _, err := fmt.Sscanf(cropX, "%f", &req.Crop_x); err != nil {
				req.Crop_x = 0
			}
		}
		if cropY := r.FormValue("crop_y"); cropY != "" {
			if _, err := fmt.Sscanf(cropY, "%f", &req.Crop_y); err != nil {
				req.Crop_y = 0
			}
		}
		if cropWidth := r.FormValue("crop_width"); cropWidth != "" {
			if _, err := fmt.Sscanf(cropWidth, "%f", &req.Crop_width); err != nil {
				req.Crop_width = 1.0
			}
		}
		if cropHeight := r.FormValue("crop_height"); cropHeight != "" {
			if _, err := fmt.Sscanf(cropHeight, "%f", &req.Crop_height); err != nil {
				req.Crop_height = 1.0
			}
		}

		// 获取上传的文件
		file, header, err := r.FormFile("file")
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		defer file.Close()

		l := admin.NewImageUploadLogic(r.Context(), svcCtx)
		resp, err := l.ImageUpload(&req, file, header.Filename)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
