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

type RegionCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegionCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegionCreateLogic {
	return &RegionCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegionCreateLogic) RegionCreate(req *types.RegionCreateReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	r := &model.Region{
		Abbr:  req.Abbr,
		Name:  req.Name,
		Logo:  req.Logo,
		Intro: req.Intro,
	}

	if err = db.Create(r).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "创建赛区失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
