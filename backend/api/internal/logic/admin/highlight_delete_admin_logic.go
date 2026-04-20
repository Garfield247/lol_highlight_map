// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package admin

import (
	"context"
	"strconv"

	"api/internal/model"
	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type HighlightDeleteAdminLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHighlightDeleteAdminLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HighlightDeleteAdminLogic {
	return &HighlightDeleteAdminLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HighlightDeleteAdminLogic) HighlightDeleteAdmin(req *types.IdPathReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	if req == nil || req.Id == "" {
		return &types.BaseResponse{Code: 400, Msg: "缺少高光 ID"}, nil
	}

	id, convErr := strconv.ParseInt(req.Id, 10, 64)
	if convErr != nil {
		return &types.BaseResponse{Code: 400, Msg: "非法的高光 ID"}, nil
	}

	if err = db.Model(&model.Highlight{}).
		Where("id = ? AND is_deleted = 0", id).
		Updates(map[string]interface{}{
			"is_deleted": 1,
			"visible":    0,
		}).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "删除名/冥场面失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
