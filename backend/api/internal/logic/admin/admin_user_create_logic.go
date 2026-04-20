// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package admin

import (
	"context"

	"api/internal/model"
	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type AdminUserCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminUserCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminUserCreateLogic {
	return &AdminUserCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminUserCreateLogic) AdminUserCreate(req *types.AdminUserCreateReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return &types.BaseResponse{Code: 500, Msg: "密码加密失败"}, err
	}

	u := &model.User{
		Username: req.Username,
		UserID:   req.Username,
		Password: string(hashed),
		Identity: int8(req.Identity),
		Avatar:   req.Avatar,
		Phone:    req.Phone,
		Email:    req.Email,
	}

	if err = db.Create(u).Error; err != nil {
		return &types.BaseResponse{Code: 500, Msg: "创建用户失败"}, err
	}

	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
	}, nil

}
