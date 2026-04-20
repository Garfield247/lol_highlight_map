// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package web

import (
	"context"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetWebHighlightsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetWebHighlightsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetWebHighlightsLogic {
	return &GetWebHighlightsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetWebHighlightsLogic) GetWebHighlights(req *types.HighlightListReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	// 基础查询：名/冥场面 + 赛事 + 选手
	q := db.Table("highlights h").
		Select(`h.id, h.name, p.game_name AS player_name, e.year, e.name AS event_name,
		        h.scene_type, h.map_x, h.map_y`).
		Joins("LEFT JOIN players p ON p.id = h.player_id AND p.is_deleted = 0").
		Joins("LEFT JOIN events e ON e.id = h.event_id AND e.is_deleted = 0").
		Where("h.is_deleted = ?", 0).
		Where("h.visible = ?", 1)

	if req.PlayerName != nil && *req.PlayerName != "" {
		q = q.Where("p.game_name = ?", *req.PlayerName)
	}
	if req.Year != nil {
		q = q.Where("e.year = ?", *req.Year)
	}
	if req.EventId != nil {
		q = q.Where("h.event_id = ?", *req.EventId)
	}
	if req.Scene_type != nil {
		q = q.Where("h.scene_type = ?", *req.Scene_type)
	}

	var list []types.HighlightListItem
	if err = q.Order("e.year desc, h.id desc").Scan(&list).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "加载名/冥场面列表失败"}, err
	}

	data := types.HighlightListData{
		Items: list,
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
		Data: data,
	}, nil

}
