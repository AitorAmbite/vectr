package models

// KeyValue represents an editable key-value pair used in query params,
// headers, form bodies, and environment variables.
type KeyValue struct {
	ID      string `json:"id"`
	Key     string `json:"key"`
	Value   string `json:"value"`
	Enabled bool   `json:"enabled"`
}

// AuthConfig configures request authentication.
type AuthConfig struct {
	Type        string `json:"type"` // none | bearer | basic | apikey
	Token       string `json:"token"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	APIKeyName  string `json:"apiKeyName"`
	APIKeyValue string `json:"apiKeyValue"`
	APIKeyIn    string `json:"apiKeyIn"` // header | query
}

// MultipartPart represents a text field or file attachment in a multipart/form-data body.
type MultipartPart struct {
	ID      string `json:"id"`
	Key     string `json:"key"`
	Value   string `json:"value"` // text value or local file path when Type == "file"
	Type    string `json:"type"`  // text | file
	Enabled bool   `json:"enabled"`
}

// BodyConfig configures the HTTP request payload.
type BodyConfig struct {
	Type       string          `json:"type"` // none | json | raw | urlencoded | multipart
	Content    string          `json:"content"`
	FormParams []KeyValue      `json:"formParams"`
	Multipart  []MultipartPart `json:"multipart"`
}

// RequestSpec defines a complete HTTP request.
type RequestSpec struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	CollectionID    string          `json:"collectionId"`
	Folder          string          `json:"folder,omitempty"`
	Method          string          `json:"method"`
	URL             string     `json:"url"`
	Params          []KeyValue `json:"params"`
	Headers         []KeyValue `json:"headers"`
	Auth            AuthConfig `json:"auth"`
	Body            BodyConfig `json:"body"`
	TimeoutMs       int        `json:"timeoutMs"`
	InsecureTLS     bool       `json:"insecureTls"`
	FollowRedirects bool       `json:"followRedirects"`
}

// TimingBreakdown captures real net/http/httptrace phase durations in milliseconds.
type TimingBreakdown struct {
	DNSMs      int64 `json:"dnsMs"`
	ConnectMs  int64 `json:"connectMs"`
	TLSMs      int64 `json:"tlsMs"`
	TTFBMs     int64 `json:"ttfbMs"`
	DownloadMs int64 `json:"downloadMs"`
	TotalMs    int64 `json:"totalMs"`
	ReusedConn bool  `json:"reusedConn"`
}

// ResponseResult is returned by the Go HTTP engine after executing a request.
type ResponseResult struct {
	StatusCode  int             `json:"statusCode"`
	StatusText  string          `json:"statusText"`
	Proto       string          `json:"proto"`
	Body        string          `json:"body"`
	ContentType string          `json:"contentType"`
	Headers     []KeyValue      `json:"headers"`
	DurationMs  int64           `json:"durationMs"`
	Timing      TimingBreakdown `json:"timing"`
	SizeBytes   int64           `json:"sizeBytes"`
	Truncated   bool            `json:"truncated"`
	Error       string          `json:"error"`
	ResolvedURL string          `json:"resolvedUrl"`
	Timestamp   int64           `json:"timestamp"`
}

// BenchmarkConfig configures an in-process HTTP load test.
type BenchmarkConfig struct {
	Requests    int `json:"requests"`    // 1..5000
	Concurrency int `json:"concurrency"` // 1..100
}

// BenchmarkResult summarizes a completed load test run.
type BenchmarkResult struct {
	TotalRequests int            `json:"totalRequests"`
	Succeeded     int            `json:"succeeded"`
	Failed        int            `json:"failed"`
	DurationMs    int64          `json:"durationMs"`
	RPS           float64        `json:"rps"`
	MinMs         float64        `json:"minMs"`
	AvgMs         float64        `json:"avgMs"`
	P50Ms         float64        `json:"p50Ms"`
	P95Ms         float64        `json:"p95Ms"`
	P99Ms         float64        `json:"p99Ms"`
	MaxMs         float64        `json:"maxMs"`
	StatusCounts  map[string]int `json:"statusCounts"`
	ResolvedURL   string         `json:"resolvedUrl"`
	Error         string         `json:"error"`
}

// Collection groups saved requests.
type Collection struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Requests []RequestSpec `json:"requests"`
}

// Environment stores reusable {{variable}} values.
type Environment struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Variables []KeyValue `json:"variables"`
}

// HistoryEntry records a previously executed request.
type HistoryEntry struct {
	ID         string      `json:"id"`
	Timestamp  int64       `json:"timestamp"`
	Method     string      `json:"method"`
	URL        string      `json:"url"`
	StatusCode int         `json:"statusCode"`
	DurationMs int64       `json:"durationMs"`
	SizeBytes  int64       `json:"sizeBytes"`
	Request    RequestSpec `json:"request"`
}

// WorkspaceData is the persisted top-level workspace state.
type WorkspaceData struct {
	Collections  []Collection   `json:"collections"`
	Environments []Environment  `json:"environments"`
	ActiveEnvID  string         `json:"activeEnvId"`
	History      []HistoryEntry `json:"history"`
}
