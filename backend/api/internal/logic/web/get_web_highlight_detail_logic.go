// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package web

import (
	"context"
	"strconv"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetWebHighlightDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetWebHighlightDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetWebHighlightDetailLogic {
	return &GetWebHighlightDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetWebHighlightDetailLogic) GetWebHighlightDetail(req *types.IdPathReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	if req == nil || req.Id == "" {
		return &types.BaseResponse{Code: 400, Msg: "缺少高光 ID"}, nil
	}

	id, convErr := strconv.ParseInt(req.Id, 10, 64)
	if convErr != nil {
		return &types.BaseResponse{Code: 400, Msg: "非法的高光 ID"}, nil
	}

	var detail types.HighlightDetail
	err = db.Table("highlights h").
		Select(`h.id, h.name, p.game_name AS player_name, e.year, e.name AS event_name,
		        h.scene_type, h.map_x, h.map_y, h.start_second,
		        h.event_id, h.match_id, h.description, h.video_platform, h.video_embed,
		        h.player_id,
		        p.avatar AS player_avatar,
		        m.stage AS match_stage, m.bo AS match_bo, m.game_index AS match_game_index,
		        rt.name AS red_team_name, bt.name AS blue_team_name,
		        rt.logo AS red_team_logo, bt.logo AS blue_team_logo,
		        m.red_score, m.blue_score,
		        DATE_FORMAT(m.start_at, '%Y-%m-%d %H:%i:%s') AS match_start_at`).
		Joins("LEFT JOIN players p ON p.id = h.player_id AND p.is_deleted = 0").
		Joins("LEFT JOIN events e ON e.id = h.event_id AND e.is_deleted = 0").
		Joins("LEFT JOIN matches m ON m.id = h.match_id AND m.is_deleted = 0").
		Joins("LEFT JOIN teams rt ON rt.id = m.red_team_id AND rt.is_deleted = 0").
		Joins("LEFT JOIN teams bt ON bt.id = m.blue_team_id AND bt.is_deleted = 0").
		Where("h.is_deleted = ?", 0).
		Where("h.visible = ?", 1).
		Where("h.id = ?", id).
		Scan(&detail).Error
	if err != nil {
		return &types.BaseResponse{Code: 500, Msg: "加载名/冥场面详情失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
		Data: detail,
	}, nil

}
