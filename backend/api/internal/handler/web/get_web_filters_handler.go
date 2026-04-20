// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package web

import (
	"net/http"

	"api/internal/logic/web"
	"api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetWebFiltersHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := web.NewGetWebFiltersLogic(r.Context(), svcCtx)
		resp, err := l.GetWebFilters()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
