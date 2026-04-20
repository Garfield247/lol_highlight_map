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

type AdminUserDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminUserDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminUserDeleteLogic {
	return &AdminUserDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminUserDeleteLogic) AdminUserDelete(req *types.IdPathReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	if req == nil || req.Id == "" {
		return &types.BaseResponse{Code: 400, Msg: "缺少用户 ID"}, nil
	}

	id, convErr := strconv.ParseInt(req.Id, 10, 64)
	if convErr != nil {
		return &types.BaseResponse{Code: 400, Msg: "非法的用户 ID"}, nil
	}

	if err = db.Model(&model.User{}).
		Where("id = ? AND is_deleted = 0", id).
		Updates(map[string]interface{}{
			"is_deleted": 1,
			"disabled":   1,
		}).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "删除用户失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
