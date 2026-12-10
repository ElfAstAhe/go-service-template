package gorilla

import (
	"net/http"
	"net/http/pprof"
)

// DebugHandler возвращает изолированный [http.Handler] со стандартными маршрутами профилировщика Go ([pprof]).
//
// Обработчик ожидает пути с уже отрезанным префиксом (например, "/pprof/", "/pprof/heap", "/pprof/profile"),
// поэтому при монтировании в gorilla/mux должен оборачиваться в [http.StripPrefix].
func DebugHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/pprof/", pprof.Index)
	mux.HandleFunc("/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/pprof/profile", pprof.Profile)
	mux.HandleFunc("/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/pprof/trace", pprof.Trace)

	return mux
}
