// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package web

import (
	"context"

	"api/internal/model"
	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetWebFiltersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetWebFiltersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetWebFiltersLogic {
	return &GetWebFiltersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetWebFiltersLogic) GetWebFilters() (resp *types.BaseResponse, err error) {
	// 从数据库加载选手 / 赛事 / 年份列表，供前端筛选使用
	db := l.svcCtx.DB

	var players []types.WebPlayerItem
	if err = db.Model(&model.Player{}).
		Where("is_deleted = ?", 0).
		Select("id, game_name").
		Scan(&players).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "加载选手列表失败"}, err
	}

	var events []types.WebEventItem
	if err = db.Model(&model.Event{}).
		Where("is_deleted = ?", 0).
		Select("id, name, year").
		Order("year desc").
		Scan(&events).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "加载赛事列表失败"}, err
	}

	// 从赛事表中提取年份去重
	yearSet := make(map[int64]struct{})
	for _, e := range events {
		yearSet[e.Year] = struct{}{}
	}
	var years []int64
	for y := range yearSet {
		years = append(years, y)
	}

	data := types.WebFilterData{
		Players: players,
		Events:  events,
		Years:   years,
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
		Data: data,
	}, nil

}
