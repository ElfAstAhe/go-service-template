package gorilla

// RoutePatternExtractor извлекает шаблон маршрута (например, "/api/v1/users/{id}")
// из текущего маршрута [mux] для использования в [middleware.MetricsMiddleware].
//func RoutePatternExtractor(r *http.Request) string {
//    if r == nil {
//        return ""
//    }
//    route := mux.CurrentRoute(r)
//    if route == nil {
//        return ""
//    }
//    tpl, err := route.GetPathTemplate()
//    if err != nil {
//        return ""
//    }
//    return tpl
//}
