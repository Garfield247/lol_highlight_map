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

type AdminUserListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminUserListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminUserListLogic {
	return &AdminUserListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminUserListLogic) AdminUserList(req *types.PageReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	page := req.Page
	if page <= 0 {
		page = 1
	}
	size := req.Size
	if size <= 0 || size > 100 {
		size = 20
	}

	var total int64
	if err = db.Model(&model.User{}).Where("is_deleted = 0").Count(&total).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "统计用户数量失败"}, err
	}

	var items []types.AdminUserItem
	if err = db.Model(&model.User{}).
		Where("is_deleted = 0").
		Order("id desc").
		Offset(int((page - 1) * size)).
		Limit(int(size)).
		Scan(&items).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "加载用户列表失败"}, err
	}

	data := types.AdminUserListData{
		Items: items,
		PageResult: types.PageResult{
			Total: total,
		},
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
		Data: data,
	}, nil

}
