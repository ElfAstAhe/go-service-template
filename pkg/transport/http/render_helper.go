package http

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/ElfAstAhe/go-service-template/pkg/utils"
)

// RenderError осуществляет сериализацию и отправку ошибок клиенту с автоматической маскировкой 5xx статусов.
//
// Если переданный errorMapper равен nil, используется маппер по умолчанию [MapToHTTPStatus].
// Если ошибка транслируется в статус >= 500, выполняется безопасный пустой ответ через [RenderEmpty],
// исключающий утечку внутренних деталей сервера клиенту.
func RenderError(rw http.ResponseWriter, err error, errorMapper MapToHTTPStatusFunc) {
	if utils.IsNil(errorMapper) {
		errorMapper = MapToHTTPStatus
	}

	status := errorMapper(err)

	if status >= http.StatusInternalServerError {
		RenderEmpty(rw, status)
	} else {
		RenderString(rw, status, fmt.Sprintf("error code %v error message %v", status, err))
	}
}

// RenderString отправляет текстовый ответ клиенту с заголовком Content-Type: text/plain; charset=utf-8
// и указанным HTTP-статусом.
func RenderString(rw http.ResponseWriter, status int, content string) {
	rw.Header().Set(HeaderContentType, MediaTypeTextPlain+"; charset=utf-8")
	rw.WriteHeader(status)
	_, _ = rw.Write([]byte(content))
}

// RenderErrorDefault выполняет сериализацию ошибки с использованием маппера по умолчанию [MapToHTTPStatus].
func RenderErrorDefault(rw http.ResponseWriter, err error) {
	RenderError(rw, err, MapToHTTPStatus)
}

// RenderJSON выполняет маршалинг произвольных структур (DTO или доменных моделей) в формат JSON
// и отправляет их клиенту с установкой заголовка Content-Type и указанного HTTP-статуса.
//
// В случае ошибки сериализации автоматически делегирует обработку в [RenderError].
func RenderJSON(rw http.ResponseWriter, status int, data any, errorMapper MapToHTTPStatusFunc) {
	js, err := json.Marshal(data)
	if err != nil {
		RenderError(rw, err, errorMapper)
		return
	}

	rw.Header().Set(HeaderContentType, MediaTypeApplicationJSON+"; charset=utf-8")
	rw.WriteHeader(status)
	_, _ = rw.Write(js)
}

// RenderJSONDefault выполняет стандартную JSON-сериализацию данных с использованием маппера по умолчанию [MapToHTTPStatus].
func RenderJSONDefault(rw http.ResponseWriter, status int, data any) {
	RenderJSON(rw, status, data, MapToHTTPStatus)
}

// RenderEmpty выполняет отправку пустого тела ответа, фиксируя только переданный HTTP-статус.
func RenderEmpty(rw http.ResponseWriter, status int) {
	rw.WriteHeader(status)
}
