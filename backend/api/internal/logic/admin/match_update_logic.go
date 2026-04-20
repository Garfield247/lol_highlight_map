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

type MatchUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMatchUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MatchUpdateLogic {
	return &MatchUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MatchUpdateLogic) MatchUpdate(req *types.MatchUpdateReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	var m model.Match
	if err = db.Where("id = ? AND is_deleted = 0", req.Id).First(&m).Error; err != nil {
		return &types.BaseResponse{Code: 404, Msg: "对局不存在"}, nil
	}

	updates := map[string]interface{}{}
	if req.Event_id != 0 {
		updates["event_id"] = req.Event_id
	}
	if req.Stage != "" {
		updates["stage"] = req.Stage
	}
	if req.Bo != 0 {
		updates["bo"] = req.Bo
	}
	if req.Game_index != 0 {
		updates["game_index"] = req.Game_index
	}
	if req.Red_team_id != 0 {
		updates["red_team_id"] = req.Red_team_id
	}
	if req.Blue_team_id != 0 {
		updates["blue_team_id"] = req.Blue_team_id
	}
	if req.Red_score != 0 {
		updates["red_score"] = req.Red_score
	}
	if req.Blue_score != 0 {
		updates["blue_score"] = req.Blue_score
	}
	if req.Start_at != "" {
		updates["start_at"] = req.Start_at
	}

	if len(updates) == 0 {
		return &types.BaseResponse{Code: 0, Msg: "ok"}, nil
	}

	if err = db.Model(&model.Match{}).Where("id = ?", req.Id).Updates(updates).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "更新对局失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
