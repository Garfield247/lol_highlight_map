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

type TeamDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTeamDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TeamDeleteLogic {
	return &TeamDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TeamDeleteLogic) TeamDelete(req *types.IdPathReq) (resp *types.BaseResponse, err error) {
	if req == nil || req.Id == "" {
		return &types.BaseResponse{Code: 400, Msg: "缺少战队 ID"}, nil
	}

	id, convErr := strconv.ParseInt(req.Id, 10, 64)
	if convErr != nil {
		return &types.BaseResponse{Code: 400, Msg: "非法的战队 ID"}, nil
	}

	db := l.svcCtx.DB
	if err = db.Model(&model.Team{}).
		Where("id = ? AND is_deleted = 0", id).
		Update("is_deleted", 1).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "删除战队失败"}, err
	}

	return &types.BaseResponse{Code: 0, Msg: "ok"}, nil
}
