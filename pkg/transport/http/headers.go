package http

// General & Content headers (RFC 9110)
const (
	HeaderAccept             string = "Accept"
	HeaderAcceptCharset      string = "Accept-Charset"
	HeaderAcceptEncoding     string = "Accept-Encoding"
	HeaderAcceptLanguage     string = "Accept-Language"
	HeaderAcceptRanges       string = "Accept-Ranges"
	HeaderAllow              string = "Allow"
	HeaderConnection         string = "Connection"
	HeaderContentDisposition string = "Content-Disposition"
	HeaderContentEncoding    string = "Content-Encoding"
	HeaderContentLanguage    string = "Content-Language"
	HeaderContentLength      string = "Content-Length"
	HeaderContentLocation    string = "Content-Location"
	HeaderContentRange       string = "Content-Range"
	HeaderContentType        string = "Content-Type"
	HeaderDate               string = "Date"
	HeaderExpect             string = "Expect"
	HeaderHost               string = "Host"
	HeaderKeepAlive          string = "Keep-Alive"
	HeaderLocation           string = "Location"
	HeaderMaxForwards        string = "Max-Forwards"
	HeaderOrigin             string = "Origin"
	HeaderRange              string = "Range"
	HeaderReferer            string = "Referer"
	HeaderRetryAfter         string = "Retry-After"
	HeaderServer             string = "Server"
	HeaderTE                 string = "TE"
	HeaderTrailer            string = "Trailer"
	HeaderTransferEncoding   string = "Transfer-Encoding"
	HeaderUpgrade            string = "Upgrade"
	HeaderUserAgent          string = "User-Agent"
	HeaderVary               string = "Vary"
	HeaderVia                string = "Via"
)

// Caching & Conditional headers (RFC 9111 / RFC 9110)
const (
	HeaderAge               string = "Age"
	HeaderCacheControl      string = "Cache-Control"
	HeaderETag              string = "ETag"
	HeaderExpires           string = "Expires"
	HeaderIfMatch           string = "If-Match"
	HeaderIfModifiedSince   string = "If-Modified-Since"
	HeaderIfNoneMatch       string = "If-None-Match"
	HeaderIfRange           string = "If-Range"
	HeaderIfUnmodifiedSince string = "If-Unmodified-Since"
	HeaderLastModified      string = "Last-Modified"
	HeaderPragma            string = "Pragma"
)

// Authentication, Session & Security headers (RFC 7235 / RFC 6265 / OWASP)
//
//nolint:gosec // G101 : заголовки
const (
	HeaderAuthorization           string = "Authorization"
	HeaderCookie                  string = "Cookie"
	HeaderProxyAuthenticate       string = "Proxy-Authenticate"
	HeaderProxyAuthorization      string = "Proxy-Authorization"
	HeaderSetCookie               string = "Set-Cookie"
	HeaderStrictTransportSecurity string = "Strict-Transport-Security"
	HeaderWWWAuthenticate         string = "WWW-Authenticate"
	HeaderXContentTypeOptions     string = "X-Content-Type-Options"
	HeaderXCSRFToken              string = "X-CSRF-Token"
	HeaderXFrameOptions           string = "X-Frame-Options"
	HeaderXXSSProtection          string = "X-XSS-Protection"
	HeaderContentSecurityPolicy   string = "Content-Security-Policy"
	HeaderReferrerPolicy          string = "Referrer-Policy"
	HeaderPermissionsPolicy       string = "Permissions-Policy"
)

// CORS headers (Fetch Standard)
const (
	HeaderAccessControlAllowCredentials string = "Access-Control-Allow-Credentials"
	HeaderAccessControlAllowHeaders     string = "Access-Control-Allow-Headers"
	HeaderAccessControlAllowMethods     string = "Access-Control-Allow-Methods"
	HeaderAccessControlAllowOrigin      string = "Access-Control-Allow-Origin"
	HeaderAccessControlExposeHeaders    string = "Access-Control-Expose-Headers"
	HeaderAccessControlMaxAge           string = "Access-Control-Max-Age"
	HeaderAccessControlRequestHeaders   string = "Access-Control-Request-Headers"
	HeaderAccessControlRequestMethod    string = "Access-Control-Request-Method"
)

// Proxy, Tracing & Custom Infrastructure headers
//
//nolint:gosec // G101 : заголовки
const (
	HeaderForwarded       string = "Forwarded"
	HeaderTraceparent     string = "traceparent"
	HeaderTracestate      string = "tracestate"
	HeaderXAPIKey         string = "X-API-Key"
	HeaderXCorrelationID  string = "X-Correlation-ID"
	HeaderXForwardedFor   string = "X-Forwarded-For"
	HeaderXForwardedHost  string = "X-Forwarded-Host"
	HeaderXForwardedPort  string = "X-Forwarded-Port"
	HeaderXForwardedProto string = "X-Forwarded-Proto"
	HeaderXRealIP         string = "X-Real-IP"
	HeaderXRequestID      string = "X-Request-ID"
	HeaderXRequestedWith  string = "X-Requested-With"
	HeaderXTraceID        string = "X-Trace-ID"
)
