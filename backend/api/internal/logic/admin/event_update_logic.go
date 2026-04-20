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

type EventUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewEventUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EventUpdateLogic {
	return &EventUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EventUpdateLogic) EventUpdate(req *types.EventUpdateReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	var e model.Event
	if err = db.Where("id = ? AND is_deleted = 0", req.Id).First(&e).Error; err != nil {
		return &types.BaseResponse{Code: 404, Msg: "赛事不存在"}, nil
	}

	updates := map[string]interface{}{}
	if req.Year != 0 {
		updates["year"] = req.Year
	}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Event_type != "" {
		updates["event_type"] = req.Event_type
	}
	if req.Stage != "" {
		updates["stage"] = req.Stage
	}
	if req.Intro != "" {
		updates["intro"] = req.Intro
	}
	if req.Start_at != "" {
		updates["start_at"] = req.Start_at
	}
	if req.End_at != "" {
		updates["end_at"] = req.End_at
	}

	if len(updates) == 0 {
		return &types.BaseResponse{Code: 0, Msg: "ok"}, nil
	}

	if err = db.Model(&model.Event{}).Where("id = ?", req.Id).Updates(updates).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "更新赛事失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
