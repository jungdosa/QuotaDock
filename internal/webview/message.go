package webview

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jungdosa/QuotaDock/internal/security"
)

// IsAllowedNavigation gates where the sign-in window may go. It delegates to
// the security package so the allowlist has one home.
func IsAllowedNavigation(raw string) bool { return security.IsAllowedAuthWebNavigationURL(raw) }

// IsAllowedFetch gates the in-session request. It is deliberately narrower
// than navigation: this is the call that carries the session.
func IsAllowedFetch(raw string) bool { return security.IsAllowedAuthWebFetchURL(raw) }

type webMessage struct {
	Kind     string `json:"kind"`
	Value    string `json:"value"`
	Status   int    `json:"status"`
	CF       string `json:"cf"`
	Encoding string `json:"encoding"`
}

// FetchResult preserves HTTP metadata so callers can distinguish an expired
// session from a transient service failure without logging response bodies.
// Status zero denotes a legacy message with no HTTP metadata.
type FetchResult struct {
	Body   string
	Status int
	CF     string
}

// decodeURLMessage extracts a navigation report. Anything else is ignored:
// the page can post arbitrary messages, so nothing is trusted by shape alone.
func decodeURLMessage(raw string) (string, bool) {
	var message webMessage
	if err := json.Unmarshal([]byte(raw), &message); err != nil {
		return "", false
	}
	if message.Kind != "url" || message.Value == "" {
		return "", false
	}
	return message.Value, true
}

// decodeResultMessage extracts a fetch outcome.
func decodeResultMessage(raw string) (kind string, result FetchResult, ok bool) {
	var message webMessage
	if err := json.Unmarshal([]byte(raw), &message); err != nil {
		return "", FetchResult{}, false
	}
	switch message.Kind {
	case "body", "error":
		body := message.Value
		if message.Encoding == "base64" {
			decoded, err := base64.StdEncoding.DecodeString(body)
			if err != nil {
				return "", FetchResult{}, false
			}
			body = string(decoded)
		} else if message.Encoding != "" {
			return "", FetchResult{}, false
		}
		return message.Kind, FetchResult{Body: body, Status: message.Status, CF: message.CF}, true
	}
	return "", FetchResult{}, false
}

// originOf reduces a request address to its scheme and host, which is the page
// the hidden window loads before running a same-origin request.
func originOf(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return raw
	}
	return parsed.Scheme + "://" + parsed.Host + "/"
}

// A sign-in window that ends without reaching a signed-in page reports one of
// these, so the caller can tell a closed window from a blocked navigation.
var (
	ErrSignInCancelled = errors.New("sign-in was cancelled")
	ErrSignInBlocked   = errors.New("sign-in left the allowed sites")
)

// SignedInAt reports whether a URL looks like the signed-in application rather
// than the login flow. It is deliberately conservative: only a known
// application path counts, so a redirect that merely passes through the host
// does not end the sign-in window early.
func SignedInAt(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	path := strings.TrimSuffix(parsed.Path, "/")
	if host != "claude.ai" && host != "www.claude.ai" {
		return false
	}
	switch {
	case path == "", path == "/new", path == "/chats", path == "/recents":
		return true
	case strings.HasPrefix(path, "/chat/"), strings.HasPrefix(path, "/project"):
		return true
	}
	return false
}

func sleepShort() { time.Sleep(25 * time.Millisecond) }
func sleepLong()  { time.Sleep(400 * time.Millisecond) }

// postScript sends one body with the page's own cookies. It does not set
// Authorization: a bearer token is never copied out of the page. The response
// is base64 because a protobuf body is not text.
func postScript(requestURL, contentType string, body []byte) string {
	escapedURL := strings.ReplaceAll(requestURL, `"`, `\"`)
	escapedType := strings.ReplaceAll(contentType, `"`, `\"`)
	numbers := make([]string, len(body))
	for index, value := range body {
		numbers[index] = strconv.Itoa(int(value))
	}
	return `(function(){fetch("` + escapedURL + `",{method:"POST",credentials:"include",headers:{"Accept":"*/*","Content-Type":"` + escapedType + `","x-grpc-web":"1"},body:new Uint8Array([` + strings.Join(numbers, ",") + `])})` +
		`.then(function(r){return r.arrayBuffer().then(function(buf){var bytes=new Uint8Array(buf);var binary="";for(var i=0;i<bytes.length;i++){binary+=String.fromCharCode(bytes[i]);}window.chrome.webview.postMessage(JSON.stringify({kind:"body",encoding:"base64",status:r.status,cf:r.headers.get("cf-mitigated")||"",value:btoa(binary)}));});})` +
		`.catch(function(e){window.chrome.webview.postMessage(JSON.stringify({kind:"error",value:String(e)}));});})();`
}
