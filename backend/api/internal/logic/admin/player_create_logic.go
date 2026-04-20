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

type PlayerCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPlayerCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PlayerCreateLogic {
	return &PlayerCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PlayerCreateLogic) PlayerCreate(req *types.PlayerCreateReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	p := &model.Player{
		GameName:    req.Game_name,
		RealName:    req.Real_name,
		Avatar:      req.Avatar,
		FunnyAvatar: req.Funny_avatar,
		Number:      req.Number,
	}

	if err = db.Create(p).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "创建选手失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
