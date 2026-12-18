package chi

import (
	"net/http"

	"github.com/ElfAstAhe/go-service-template/internal/example/transport"
	pkghttp "github.com/ElfAstAhe/go-service-template/pkg/transport/http"
	"github.com/go-chi/chi/v5/middleware"

	_ "github.com/ElfAstAhe/go-service-template/internal/example/facade/dto"
	_ "github.com/ElfAstAhe/go-service-template/internal/example/transport"
)

// getAPITestList обработчик пути GET /api/test
//
// @Summary      Получить
// @Description  Удаляет запись по её ID (Soft Delete)
// @Tags         test
// @Produce      json
// @Param        limit   query   int  false  "limit row count, max 1000" format(int)
// @Param        offset  query   int  false  "offset, min 0, max n" format(int)
// @Success      200  {array}  Test "Набор тестовых данных"
// @Failure      400  {object} ErrorDTO
// @Failure      500  "Внутренняя ошибка сервера (пустое тело)"
// @Router       /api/test [get]
func (ar *Router) getAPITestList(rw http.ResponseWriter, r *http.Request) {
	ar.log.Debugf("getAPITestList start, requestID [%s]", middleware.GetReqID(r.Context()))
	defer ar.log.Debugf("getAPITestList finish, requestID [%s]", middleware.GetReqID(r.Context()))

	limit := pkghttp.GetQueryIntDefault(r, "limit", transport.DefaultListLimit)
	offset := pkghttp.GetQueryIntDefault(r, "offset", transport.DefaultListOffset)

	res, err := ar.opts.TestFacade.List(r.Context(), limit, offset)
	if err != nil {
		pkghttp.RenderErrorDefault(rw, err)

		return
	}

	pkghttp.RenderJSONDefault(rw, http.StatusOK, res)
}
