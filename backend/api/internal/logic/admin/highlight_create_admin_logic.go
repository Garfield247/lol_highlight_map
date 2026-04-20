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

type HighlightCreateAdminLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHighlightCreateAdminLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HighlightCreateAdminLogic {
	return &HighlightCreateAdminLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HighlightCreateAdminLogic) HighlightCreateAdmin(req *types.HighlightCreateReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	h := &model.Highlight{
		Name:          req.Name,
		MapX:          req.Map_x,
		MapY:          req.Map_y,
		StartSecond:   req.Start_second,
		EventID:       req.Event_id,
		MatchID:       req.Match_id,
		PlayerID:      req.Player_id,
		SceneType:     int8(req.Scene_type),
		Description:   req.Description,
		VideoPlatform: req.Video_platform,
		VideoEmbed:    req.Video_embed,
	}

	if err = db.Create(h).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "创建名/冥场面失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
