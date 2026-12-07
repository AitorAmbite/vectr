package importer

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"vectr/internal/models"
)

const defaultTimeoutMs = 15000

// ParseCollections parses either a VECTR export (vectr.collections/v1) or a Postman Collection v2.1 JSON.
func ParseCollections(raw []byte) ([]models.Collection, error) {
	if len(raw) == 0 {
		return nil, errors.New("empty import file")
	}

	var probe struct {
		Schema      string              `json:"schema"`
		Collections []models.Collection `json:"collections"`
		OpenAPI     string              `json:"openapi"`
		Swagger     string              `json:"swagger"`
		Info        *postmanInfo        `json:"info"`
		Item        []postmanItem       `json:"item"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	// 1. OpenAPI 3.x / Swagger 2.0 JSON
	if probe.OpenAPI != "" || probe.Swagger != "" {
		col, err := parseOpenAPI(raw)
		if err != nil {
			return nil, err
		}
		return []models.Collection{col}, nil
	}

	// 2. VECTR native format
	if probe.Schema == "vectr.collections/v1" || len(probe.Collections) > 0 {
		if len(probe.Collections) == 0 {
			return nil, errors.New("no collections found in VECTR export")
		}
		return sanitizeVectrCollections(probe.Collections), nil
	}

	// 3. Postman Collection v2.0 / v2.1 format
	if probe.Info != nil {
		col := convertPostmanCollection(probe.Info, probe.Item)
		return []models.Collection{col}, nil
	}

	return nil, errors.New("unrecognized format (expected VECTR JSON, Postman v2.1, or OpenAPI 3.x JSON)")
}

func sanitizeVectrCollections(cols []models.Collection) []models.Collection {
	ts := time.Now().UnixNano()
	out := make([]models.Collection, 0, len(cols))
	for ci, col := range cols {
		colID := fmt.Sprintf("col-imp-%d-%d", ts, ci)
		name := strings.TrimSpace(col.Name)
		if name == "" {
			name = "IMPORTED"
		}
		reqs := make([]models.RequestSpec, 0, len(col.Requests))
		for ri, req := range col.Requests {
			req.ID = fmt.Sprintf("req-imp-%d-%d-%d", ts, ci, ri)
			req.CollectionID = colID
			if req.Params == nil {
				req.Params = []models.KeyValue{}
			}
			if req.Headers == nil {
				req.Headers = []models.KeyValue{}
			}
			if req.Body.FormParams == nil {
				req.Body.FormParams = []models.KeyValue{}
			}
			if req.Body.Multipart == nil {
				req.Body.Multipart = []models.MultipartPart{}
			}
			if req.TimeoutMs <= 0 {
				req.TimeoutMs = defaultTimeoutMs
			}
			reqs = append(reqs, req)
		}
		out = append(out, models.Collection{
			ID:       colID,
			Name:     name,
			Requests: reqs,
		})
	}
	return out
}

// --- Postman Collection v2.1 structures ---

type postmanInfo struct {
	Name string `json:"name"`
}

type postmanItem struct {
	Name    string          `json:"name"`
	Item    []postmanItem   `json:"item"` // nested folder
	Request *postmanRequest `json:"request"`
}

type postmanRequest struct {
	Method string          `json:"method"`
	Header []postmanKV     `json:"header"`
	URL    json.RawMessage `json:"url"`
	Auth   *postmanAuth    `json:"auth"`
	Body   *postmanBody    `json:"body"`
}

type postmanKV struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Src      string `json:"src"`
	Type     string `json:"type"`
	Disabled bool   `json:"disabled"`
}

type postmanAuth struct {
	Type   string      `json:"type"`
	Bearer []postmanKV `json:"bearer"`
	Basic  []postmanKV `json:"basic"`
	APIKey []postmanKV `json:"apikey"`
}

type postmanBody struct {
	Mode       string      `json:"mode"`
	Raw        string      `json:"raw"`
	URLEncoded []postmanKV `json:"urlencoded"`
	FormData   []postmanKV `json:"formdata"`
	Options    *struct {
		Raw *struct {
			Language string `json:"language"`
		} `json:"raw"`
	} `json:"options"`
}

type postmanURLObj struct {
	Raw   string      `json:"raw"`
	Query []postmanKV `json:"query"`
}

func convertPostmanCollection(info *postmanInfo, items []postmanItem) models.Collection {
	ts := time.Now().UnixNano()
	colID := fmt.Sprintf("col-pm-%d", ts)
	name := strings.TrimSpace(info.Name)
	if name == "" {
		name = "POSTMAN IMPORT"
	}

	var reqs []models.RequestSpec
	flattenPostmanItems(items, "", colID, ts, &reqs)

	return models.Collection{
		ID:       colID,
		Name:     strings.ToUpper(name),
		Requests: reqs,
	}
}

func flattenPostmanItems(items []postmanItem, folder, colID string, ts int64, out *[]models.RequestSpec) {
	for _, it := range items {
		name := strings.TrimSpace(it.Name)
		if len(it.Item) > 0 {
			nextFolder := name
			if folder != "" && name != "" {
				nextFolder = folder + " / " + name
			} else if folder != "" {
				nextFolder = folder
			}
			flattenPostmanItems(it.Item, nextFolder, colID, ts, out)
		}
		if it.Request != nil {
			*out = append(*out, convertPostmanRequest(name, strings.ToUpper(folder), it.Request, colID, ts, len(*out)))
		}
	}
}

func convertPostmanRequest(name, folder string, pm *postmanRequest, colID string, ts int64, idx int) models.RequestSpec {
	method := strings.ToUpper(strings.TrimSpace(pm.Method))
	if method == "" {
		method = "GET"
	}
	if name == "" {
		name = method + " Request"
	}

	rawURL, params := parsePostmanURL(pm.URL)
	headers := make([]models.KeyValue, 0, len(pm.Header))
	for i, h := range pm.Header {
		if strings.TrimSpace(h.Key) == "" {
			continue
		}
		headers = append(headers, models.KeyValue{
			ID:      fmt.Sprintf("h-%d-%d", idx, i),
			Key:     h.Key,
			Value:   h.Value,
			Enabled: !h.Disabled,
		})
	}

	return models.RequestSpec{
		ID:              fmt.Sprintf("req-pm-%d-%d", ts, idx),
		CollectionID:    colID,
		Folder:          folder,
		Name:            name,
		Method:          method,
		URL:             rawURL,
		Params:          params,
		Headers:         headers,
		Auth:            convertPostmanAuth(pm.Auth),
		Body:            convertPostmanBody(pm.Body, idx),
		TimeoutMs:       defaultTimeoutMs,
		FollowRedirects: true,
	}
}

func parsePostmanURL(raw json.RawMessage) (string, []models.KeyValue) {
	params := []models.KeyValue{}
	if len(raw) == 0 {
		return "", params
	}

	var asStr string
	if err := json.Unmarshal(raw, &asStr); err == nil {
		return stripQueryIntoParams(asStr, params)
	}

	var obj postmanURLObj
	if err := json.Unmarshal(raw, &obj); err == nil {
		baseURL := obj.Raw
		if len(obj.Query) > 0 {
			for i, q := range obj.Query {
				params = append(params, models.KeyValue{
					ID:      fmt.Sprintf("q-%d", i),
					Key:     q.Key,
					Value:   q.Value,
					Enabled: !q.Disabled,
				})
			}
			if idx := strings.Index(baseURL, "?"); idx >= 0 {
				baseURL = baseURL[:idx]
			}
			return baseURL, params
		}
		return stripQueryIntoParams(baseURL, params)
	}

	return "", params
}

func stripQueryIntoParams(rawURL string, params []models.KeyValue) (string, []models.KeyValue) {
	if u, err := url.Parse(rawURL); err == nil && u.RawQuery != "" {
		i := 0
		for k, vals := range u.Query() {
			for _, v := range vals {
				params = append(params, models.KeyValue{
					ID:      fmt.Sprintf("q-%d", i),
					Key:     k,
					Value:   v,
					Enabled: true,
				})
				i++
			}
		}
		u.RawQuery = ""
		return u.String(), params
	}
	return rawURL, params
}

func pmLookup(list []postmanKV, key string) string {
	for _, kv := range list {
		if kv.Key == key {
			return kv.Value
		}
	}
	return ""
}

func convertPostmanAuth(a *postmanAuth) models.AuthConfig {
	cfg := models.AuthConfig{Type: "none", APIKeyIn: "header"}
	if a == nil {
		return cfg
	}
	switch strings.ToLower(a.Type) {
	case "bearer":
		cfg.Type = "bearer"
		cfg.Token = pmLookup(a.Bearer, "token")
	case "basic":
		cfg.Type = "basic"
		cfg.Username = pmLookup(a.Basic, "username")
		cfg.Password = pmLookup(a.Basic, "password")
	case "apikey":
		cfg.Type = "apikey"
		cfg.APIKeyName = pmLookup(a.APIKey, "key")
		cfg.APIKeyValue = pmLookup(a.APIKey, "value")
		if loc := pmLookup(a.APIKey, "in"); loc == "query" {
			cfg.APIKeyIn = "query"
		}
	}
	return cfg
}

func convertPostmanBody(b *postmanBody, reqIdx int) models.BodyConfig {
	cfg := models.BodyConfig{
		Type:       "none",
		FormParams: []models.KeyValue{},
		Multipart:  []models.MultipartPart{},
	}
	if b == nil {
		return cfg
	}
	switch strings.ToLower(b.Mode) {
	case "raw":
		lang := ""
		if b.Options != nil && b.Options.Raw != nil {
			lang = strings.ToLower(b.Options.Raw.Language)
		}
		trimmed := strings.TrimSpace(b.Raw)
		if lang == "json" || strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			cfg.Type = "json"
		} else {
			cfg.Type = "raw"
		}
		cfg.Content = b.Raw
	case "urlencoded":
		cfg.Type = "urlencoded"
		for i, kv := range b.URLEncoded {
			cfg.FormParams = append(cfg.FormParams, models.KeyValue{
				ID:      fmt.Sprintf("f-%d-%d", reqIdx, i),
				Key:     kv.Key,
				Value:   kv.Value,
				Enabled: !kv.Disabled,
			})
		}
	case "formdata":
		cfg.Type = "multipart"
		for i, kv := range b.FormData {
			partType := "text"
			val := kv.Value
			if strings.EqualFold(kv.Type, "file") {
				partType = "file"
				val = kv.Src
			}
			cfg.Multipart = append(cfg.Multipart, models.MultipartPart{
				ID:      fmt.Sprintf("mp-%d-%d", reqIdx, i),
				Key:     kv.Key,
				Value:   val,
				Type:    partType,
				Enabled: !kv.Disabled,
			})
		}
	}
	return cfg
}
