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

type AdminLoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminLoginLogic {
	return &AdminLoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AdminLoginLogic) AdminLogin(req *types.AdminLoginReq) (resp *types.BaseResponse, err error) {
	db := l.svcCtx.DB

	var user model.User
	if err = db.Where("username = ? AND is_deleted = 0", req.Username).First(&user).Error; err != nil {
		// 这里直接返回统一的登录失败，避免暴露具体信息
		return &types.BaseResponse{Code: 401, Msg: "用户名或密码错误"}, nil
	}

	if user.Disabled != 0 {
		return &types.BaseResponse{Code: 403, Msg: "账号已被禁用"}, nil
	}
	if user.Identity != 1 && user.Identity != 2 {
		return &types.BaseResponse{Code: 403, Msg: "无管理员权限"}, nil
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return &types.BaseResponse{Code: 401, Msg: "用户名或密码错误"}, nil
	}

	// 这里简单返回一个占位 token，可以后续接入 JWT 或 go-zero 自带 auth
	token := "dummy-token-" + user.Username

	data := types.AdminLoginResp{Token: token}
	return &types.BaseResponse{
		Code: 0,
		Msg:  "ok",
		Data: data,
	}, nil
}
