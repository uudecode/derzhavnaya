package handlers

import (
	"Derzhavnaya/internal/config"
	"Derzhavnaya/internal/db"
	"Derzhavnaya/internal/web/render"
	"Derzhavnaya/internal/web/translator"
	"Derzhavnaya/internal/web/viewmodel"
	"net/http"

	"github.com/justinas/nosurf"
)

type BaseHandler struct {
	DB         *db.Queries
	Renderer   *render.Engine
	Cfg        *config.Config
	Translator *translator.Translator
}

func (h *BaseHandler) RenderPage(w http.ResponseWriter, r *http.Request, templateName string, pageVM any) {
	h.RenderPageStatus(w, r, templateName, pageVM, http.StatusOK)
}
func (h *BaseHandler) RenderPageStatus(w http.ResponseWriter, r *http.Request, templateName string, pageVM any, status int) {
	user, _ := GetUserFromContext(r)
	menu, _ := GetMenuFromContext(r)
	lang := GetLangFromCtx(r)

	base := viewmodel.NewBaseData(
		nosurf.Token(r),
		viewmodel.NewUserView(user),
		viewmodel.NewMenuItemView(menu),
		lang.String(),
		r.URL.Path,
	)

	if navigation, ok := pageVM.(interface{ ActiveMenuURL() string }); ok {
		base.ActiveMenuURL = navigation.ActiveMenuURL()
	}

	data := viewmodel.PageContainer{
		Base: base,
		Page: pageVM,
	}

	h.Renderer.RenderStatus(w, templateName, data, status)
}

func (h *BaseHandler) T(r *http.Request, key string) string {
	lang := GetLangFromCtx(r)
	return h.Translator.T(r.Context(), key, lang)
}
