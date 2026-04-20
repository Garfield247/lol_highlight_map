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

type RegionUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegionUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegionUpdateLogic {
	return &RegionUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegionUpdateLogic) RegionUpdate(req *types.RegionUpdateReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	var r model.Region
	if err = db.Where("id = ? AND is_deleted = 0", req.Id).First(&r).Error; err != nil {
		return &types.BaseResponse{Code: 404, Msg: "赛区不存在"}, nil
	}

	updates := map[string]interface{}{}
	if req.Abbr != "" {
		updates["abbr"] = req.Abbr
	}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Logo != "" {
		updates["logo"] = req.Logo
	}
	if req.Founded_at != "" {
		updates["founded_at"] = req.Founded_at
	}
	if req.Intro != "" {
		updates["intro"] = req.Intro
	}

	if len(updates) == 0 {
		return &types.BaseResponse{Code: 0, Msg: "ok"}, nil
	}

	if err = db.Model(&model.Region{}).Where("id = ?", req.Id).Updates(updates).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "更新赛区失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
