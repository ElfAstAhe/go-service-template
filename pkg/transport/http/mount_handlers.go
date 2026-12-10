package http

import (
	"net/http"

	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// LivezHandler возвращает [http.Handler] для проверки жизнеспособности процесса (Liveness Probe).
//
// Если функция probe не задана (nil), обработчик считает процесс живым (раз HTTP-сервер принял запрос)
// и возвращает 200 OK. При заданной функции probe возвращает 200 OK для true и 503 Service Unavailable для false.
func LivezHandler(probe LivezFunc) http.Handler {
	return probeHTTPHandler(probe, true)
}

// ReadyzHandler возвращает [http.Handler] для проверки готовности сервиса к приёму трафика (Readiness Probe).
//
// Работает по принципу Fail-Closed: если функция probe не задана (nil) или возвращает false,
// отдаёт 503 Service Unavailable. При возврате true отдаёт 200 OK.
func ReadyzHandler(probe ReadyzFunc) http.Handler {
	return probeHTTPHandler(probe, false)
}

// StartupzHandler возвращает [http.Handler] для проверки завершения инициализации сервиса (Startup Probe).
//
// Работает по принципу Fail-Closed: если функция probe не задана (nil) или возвращает false,
// отдаёт 503 Service Unavailable. При возврате true отдаёт 200 OK.
func StartupzHandler(probe StartupzFunc) http.Handler {
	return probeHTTPHandler(probe, false)
}

func probeHTTPHandler(probe func() bool, defaultIfNil bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set(HeaderAllow, http.MethodGet+", "+http.MethodHead)
			w.WriteHeader(http.StatusMethodNotAllowed)

			return
		}

		w.Header().Set(HeaderContentType, MediaTypeTextPlain+"; charset=utf-8")
		w.Header().Set(HeaderCacheControl, "no-store")

		ok := defaultIfNil
		if !utils.IsNil(probe) {
			ok = probe()
		}

		status := http.StatusOK
		if !ok {
			status = http.StatusServiceUnavailable
		}

		w.WriteHeader(status)
		if r.Method != http.MethodHead {
			_, _ = w.Write([]byte(http.StatusText(status)))
		}
	})
}
