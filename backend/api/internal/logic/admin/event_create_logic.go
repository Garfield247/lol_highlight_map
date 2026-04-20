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

type EventCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewEventCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EventCreateLogic {
	return &EventCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EventCreateLogic) EventCreate(req *types.EventCreateReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	e := &model.Event{
		Year:      req.Year,
		Name:      req.Name,
		EventType: req.Event_type,
		Stage:     req.Stage,
		Intro:     req.Intro,
	}

	if err = db.Create(e).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "创建赛事失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
