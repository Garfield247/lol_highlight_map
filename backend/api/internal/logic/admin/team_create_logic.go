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

type TeamCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTeamCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TeamCreateLogic {
	return &TeamCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TeamCreateLogic) TeamCreate(req *types.TeamCreateReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	t := &model.Team{
		Abbr:        req.Abbr,
		Name:        req.Name,
		Logo:        req.Logo,
		Intro:       req.Intro,
		RegionID:    req.Region_id,
	}

	if err = db.Create(t).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "创建战队失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
