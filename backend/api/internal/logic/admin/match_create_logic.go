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

type MatchCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMatchCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MatchCreateLogic {
	return &MatchCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MatchCreateLogic) MatchCreate(req *types.MatchCreateReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	m := &model.Match{
		EventID:    req.Event_id,
		Stage:      req.Stage,
		Bo:         req.Bo,
		GameIndex:  req.Game_index,
		RedTeamID:  req.Red_team_id,
		BlueTeamID: req.Blue_team_id,
		RedScore:   req.Red_score,
		BlueScore:  req.Blue_score,
	}

	if err = db.Create(m).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "创建对局失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
