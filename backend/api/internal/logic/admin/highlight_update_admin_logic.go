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

type HighlightUpdateAdminLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHighlightUpdateAdminLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HighlightUpdateAdminLogic {
	return &HighlightUpdateAdminLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HighlightUpdateAdminLogic) HighlightUpdateAdmin(req *types.HighlightUpdateReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	var h model.Highlight
	if err = db.Where("id = ? AND is_deleted = 0", req.Id).First(&h).Error; err != nil {
		return &types.BaseResponse{Code: 404, Msg: "名/冥场面不存在"}, nil
	}

	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Scene_type != 0 {
		updates["scene_type"] = req.Scene_type
	}
	if req.Event_id != 0 {
		updates["event_id"] = req.Event_id
	}
	if req.Match_id != 0 {
		updates["match_id"] = req.Match_id
	}
	if req.Player_id != 0 {
		updates["player_id"] = req.Player_id
	}
	if req.Map_x != 0 {
		updates["map_x"] = req.Map_x
	}
	if req.Map_y != 0 {
		updates["map_y"] = req.Map_y
	}
	if req.Start_second != 0 {
		updates["start_second"] = req.Start_second
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Video_platform != "" {
		updates["video_platform"] = req.Video_platform
	}
	if req.Video_embed != "" {
		updates["video_embed"] = req.Video_embed
	}
	if req.Visible != 0 {
		updates["visible"] = req.Visible
	}

	if len(updates) == 0 {
		return &types.BaseResponse{Code: 0, Msg: "ok"}, nil
	}

	if err = db.Model(&model.Highlight{}).Where("id = ?", req.Id).Updates(updates).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "更新名/冥场面失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
