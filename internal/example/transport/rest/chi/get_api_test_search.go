package chi

import (
	"net/http"

	pkgtr "github.com/ElfAstAhe/go-service-template/pkg/transport"
	pkghttp "github.com/ElfAstAhe/go-service-template/pkg/transport/http"

	_ "github.com/ElfAstAhe/go-service-template/internal/example/facade/dto"
	_ "github.com/ElfAstAhe/go-service-template/internal/example/transport"
)

// getAPITestSearch обработчик GET /api/test/search?code=...
//
// @Summary      Получить
// @Description  Удаляет запись по её ID (Soft Delete)
// @Tags         test
// @Produce      json
// @Param        code   query      string  true  "code записи" format(string)
// @Success      200  {object}  Test "Тестовые данные"
// @Failure      404  {object}  ErrorDTO "Запись не найдена"
// @Failure      500  "Внутренняя ошибка сервера (пустое тело)"
// @Router       /api/test/search [get]
func (ar *Router) getAPITestSearch(rw http.ResponseWriter, r *http.Request) {
	ar.log.Debugf("getAPITestSearch start, requestID [%s]", pkgtr.RequestID(r.Context()))
	defer ar.log.Debugf("getAPITestSearch finish, requestID [%s]", pkgtr.RequestID(r.Context()))

	code, err := pkghttp.GetQueryString(r, "code")
	if err != nil {
		pkghttp.RenderError(rw, err, pkghttp.MapToHTTPStatus)

		return
	}

	res, err := ar.opts.TestFacade.GetByCode(r.Context(), code)
	if err != nil {
		pkghttp.RenderErrorDefault(rw, err)

		return
	}

	pkghttp.RenderJSONDefault(rw, http.StatusOK, res)
}
