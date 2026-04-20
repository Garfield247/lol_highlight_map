// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package admin

import (
	"context"

	"api/internal/model"
	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PlayerUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPlayerUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PlayerUpdateLogic {
	return &PlayerUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PlayerUpdateLogic) PlayerUpdate(req *types.PlayerUpdateReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	var p model.Player
	if err = db.Where("id = ? AND is_deleted = 0", req.Id).First(&p).Error; err != nil {
		return &types.BaseResponse{Code: 404, Msg: "选手不存在"}, nil
	}

	updates := map[string]interface{}{}
	if req.Game_name != "" {
		updates["game_name"] = req.Game_name
	}
	if req.Real_name != "" {
		updates["real_name"] = req.Real_name
	}
	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}
	if req.Funny_avatar != "" {
		updates["funny_avatar"] = req.Funny_avatar
	}
	if req.Number != "" {
		updates["number"] = req.Number
	}
	if req.Debut_at != "" {
		updates["debut_at"] = req.Debut_at
	}
	if req.Retire_at != "" {
		updates["retire_at"] = req.Retire_at
	}

	if len(updates) == 0 {
		return &types.BaseResponse{Code: 0, Msg: "ok"}, nil
	}

	if err = db.Model(&model.Player{}).Where("id = ?", req.Id).Updates(updates).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "更新选手失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
