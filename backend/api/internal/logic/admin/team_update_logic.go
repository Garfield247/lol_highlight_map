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

type TeamUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTeamUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TeamUpdateLogic {
	return &TeamUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TeamUpdateLogic) TeamUpdate(req *types.TeamUpdateReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	var t model.Team
	if err = db.Where("id = ? AND is_deleted = 0", req.Id).First(&t).Error; err != nil {
		return &types.BaseResponse{Code: 404, Msg: "战队不存在"}, nil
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
	if req.Intro != "" {
		updates["intro"] = req.Intro
	}
	if req.Region_id != 0 {
		updates["region_id"] = req.Region_id
	}
	if req.Founded_at != "" {
		updates["founded_at"] = req.Founded_at
	}
	if req.Disbanded_at != "" {
		updates["disbanded_at"] = req.Disbanded_at
	}
	if req.Prev_team_id != 0 {
		updates["prev_team_id"] = req.Prev_team_id
	}

	if len(updates) == 0 {
		return &types.BaseResponse{Code: 0, Msg: "ok"}, nil
	}

	if err = db.Model(&model.Team{}).Where("id = ?", req.Id).Updates(updates).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "更新战队失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
