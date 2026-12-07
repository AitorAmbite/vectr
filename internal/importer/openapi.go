package importer

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"vectr/internal/models"
)

type openAPIDoc struct {
	OpenAPI  string `json:"openapi"`
	Swagger  string `json:"swagger"`
	Host     string `json:"host"`
	BasePath string `json:"basePath"`
	Schemes  []string `json:"schemes"`
	Info     struct {
		Title string `json:"title"`
	} `json:"info"`
	Servers []struct {
		URL string `json:"url"`
	} `json:"servers"`
	Paths      map[string]map[string]json.RawMessage `json:"paths"`
	Components *struct {
		Schemas map[string]*oaSchema `json:"schemas"`
	} `json:"components"`
	Definitions map[string]*oaSchema `json:"definitions"` // Swagger 2.0
}

type oaOperation struct {
	Summary     string        `json:"summary"`
	OperationID string        `json:"operationId"`
	Tags        []string      `json:"tags"`
	Parameters  []oaParameter `json:"parameters"`
	RequestBody *oaReqBody    `json:"requestBody"`
}

type oaParameter struct {
	Name    string    `json:"name"`
	In      string    `json:"in"` // query | header | path | body
	Example any       `json:"example"`
	Schema  *oaSchema `json:"schema"`
}

type oaReqBody struct {
	Content map[string]struct {
		Example any       `json:"example"`
		Schema  *oaSchema `json:"schema"`
	} `json:"content"`
}

// oaType handles both OpenAPI 3.0 ("string") and OpenAPI 3.1 (["string", "null"]) type fields.
type oaType string

func (t *oaType) UnmarshalJSON(data []byte) error {
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		*t = oaType(single)
		return nil
	}
	var list []string
	if err := json.Unmarshal(data, &list); err == nil {
		for _, item := range list {
			if item != "" && item != "null" {
				*t = oaType(item)
				return nil
			}
		}
		if len(list) > 0 {
			*t = oaType(list[0])
		}
		return nil
	}
	return nil
}

type oaSchema struct {
	Ref        string               `json:"$ref"`
	Type       oaType               `json:"type"`
	Example    any                  `json:"example"`
	Default    any                  `json:"default"`
	Enum       []any                `json:"enum"`
	Properties map[string]*oaSchema `json:"properties"`
	Items      json.RawMessage      `json:"items"`
	OneOf      []*oaSchema          `json:"oneOf"`
	AnyOf      []*oaSchema          `json:"anyOf"`
}

var oaMethodOrder = []string{"get", "post", "put", "patch", "delete", "head", "options"}

func parseOpenAPI(raw []byte) (models.Collection, error) {
	var doc openAPIDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return models.Collection{}, fmt.Errorf("invalid OpenAPI JSON: %w", err)
	}
	if doc.OpenAPI == "" && doc.Swagger == "" {
		return models.Collection{}, fmt.Errorf("not an OpenAPI/Swagger document")
	}

	ts := time.Now().UnixNano()
	colID := fmt.Sprintf("col-oa-%d", ts)
	title := strings.TrimSpace(doc.Info.Title)
	if title == "" {
		title = "OPENAPI IMPORT"
	}

	baseURL := resolveOpenAPIBaseURL(&doc)
	schemas := doc.Definitions
	if doc.Components != nil && len(doc.Components.Schemas) > 0 {
		schemas = doc.Components.Schemas
	}

	paths := make([]string, 0, len(doc.Paths))
	for p := range doc.Paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	reqs := make([]models.RequestSpec, 0)
	for _, pathStr := range paths {
		pathItem := doc.Paths[pathStr]
		for _, m := range oaMethodOrder {
			opRaw, ok := pathItem[m]
			if !ok {
				continue
			}
			var op oaOperation
			if err := json.Unmarshal(opRaw, &op); err != nil {
				continue
			}

			method := strings.ToUpper(m)
			name := strings.TrimSpace(op.Summary)
			if name == "" {
				name = strings.TrimSpace(op.OperationID)
			}
			if name == "" {
				name = method + " " + pathStr
			}

			params := []models.KeyValue{}
			headers := []models.KeyValue{
				{ID: fmt.Sprintf("h-%d-accept", len(reqs)), Key: "Accept", Value: "application/json", Enabled: true},
			}
			body := models.BodyConfig{
				Type:       "none",
				FormParams: []models.KeyValue{},
				Multipart:  []models.MultipartPart{},
			}

			for pi, p := range op.Parameters {
				val := sampleParamValue(p)
				switch strings.ToLower(p.In) {
				case "query":
					params = append(params, models.KeyValue{
						ID:      fmt.Sprintf("q-%d-%d", len(reqs), pi),
						Key:     p.Name,
						Value:   val,
						Enabled: true,
					})
				case "header":
					headers = append(headers, models.KeyValue{
						ID:      fmt.Sprintf("h-%d-%d", len(reqs), pi),
						Key:     p.Name,
						Value:   val,
						Enabled: true,
					})
				case "body":
					// Swagger 2.0 body parameter
					if p.Schema != nil {
						if sample := synthesizeSchema(p.Schema, schemas, 0); sample != nil {
							if enc, err := json.MarshalIndent(sample, "", "  "); err == nil {
								body.Type = "json"
								body.Content = string(enc)
							}
						}
					}
				}
			}

			if op.RequestBody != nil {
				if mt, ok := op.RequestBody.Content["application/json"]; ok {
					var sample any
					if mt.Example != nil {
						sample = mt.Example
					} else if mt.Schema != nil {
						sample = synthesizeSchema(mt.Schema, schemas, 0)
					}
					if sample != nil {
						if enc, err := json.MarshalIndent(sample, "", "  "); err == nil {
							body.Type = "json"
							body.Content = string(enc)
						}
					}
				}
			}

			fullURL := strings.TrimRight(baseURL, "/") + "/" + strings.TrimLeft(pathStr, "/")
			folder := deriveOpenAPIFolder(op.Tags, pathStr)
			reqs = append(reqs, models.RequestSpec{
				ID:              fmt.Sprintf("req-oa-%d-%d", ts, len(reqs)),
				CollectionID:    colID,
				Folder:          folder,
				Name:            name,
				Method:          method,
				URL:             fullURL,
				Params:          params,
				Headers:         headers,
				Auth:            models.AuthConfig{Type: "none", APIKeyIn: "header"},
				Body:            body,
				TimeoutMs:       defaultTimeoutMs,
				FollowRedirects: true,
			})
		}
	}

	sort.Slice(reqs, func(i, j int) bool {
		if reqs[i].Folder != reqs[j].Folder {
			return reqs[i].Folder < reqs[j].Folder
		}
		if reqs[i].Name != reqs[j].Name {
			return reqs[i].Name < reqs[j].Name
		}
		return reqs[i].Method < reqs[j].Method
	})

	return models.Collection{
		ID:       colID,
		Name:     strings.ToUpper(title),
		Requests: reqs,
	}, nil
}

func deriveOpenAPIFolder(tags []string, pathStr string) string {
	for _, t := range tags {
		if clean := strings.TrimSpace(t); clean != "" {
			return strings.ToUpper(clean)
		}
	}
	for _, seg := range strings.Split(strings.Trim(pathStr, "/"), "/") {
		seg = strings.TrimSpace(seg)
		if seg != "" && !strings.HasPrefix(seg, "{") {
			return strings.ToUpper(seg)
		}
	}
	return "GENERAL"
}

func resolveOpenAPIBaseURL(doc *openAPIDoc) string {
	if len(doc.Servers) > 0 && strings.TrimSpace(doc.Servers[0].URL) != "" {
		u := strings.TrimSpace(doc.Servers[0].URL)
		if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
			return u
		}
		return "{{base_url}}" + u
	}
	if doc.Host != "" {
		scheme := "https"
		if len(doc.Schemes) > 0 && doc.Schemes[0] != "" {
			scheme = doc.Schemes[0]
		}
		return scheme + "://" + doc.Host + doc.BasePath
	}
	return "{{base_url}}"
}

func sampleParamValue(p oaParameter) string {
	if p.Example != nil {
		return fmt.Sprint(p.Example)
	}
	if p.Schema != nil {
		if p.Schema.Example != nil {
			return fmt.Sprint(p.Schema.Example)
		}
		if p.Schema.Default != nil {
			return fmt.Sprint(p.Schema.Default)
		}
		if len(p.Schema.Enum) > 0 {
			return fmt.Sprint(p.Schema.Enum[0])
		}
	}
	return ""
}

func synthesizeSchema(s *oaSchema, defs map[string]*oaSchema, depth int) any {
	if s == nil || depth > 4 {
		return nil
	}
	if s.Ref != "" {
		parts := strings.Split(s.Ref, "/")
		refName := parts[len(parts)-1]
		if target, ok := defs[refName]; ok {
			return synthesizeSchema(target, defs, depth+1)
		}
		return map[string]any{}
	}
	if s.Example != nil {
		return s.Example
	}
	if s.Default != nil {
		return s.Default
	}
	if len(s.Enum) > 0 {
		return s.Enum[0]
	}

	if len(s.OneOf) > 0 {
		return synthesizeSchema(s.OneOf[0], defs, depth+1)
	}
	if len(s.AnyOf) > 0 {
		return synthesizeSchema(s.AnyOf[0], defs, depth+1)
	}

	t := string(s.Type)
	if t == "" && len(s.Properties) > 0 {
		t = "object"
	}
	switch t {
	case "object":
		obj := make(map[string]any, len(s.Properties))
		keys := make([]string, 0, len(s.Properties))
		for k := range s.Properties {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			obj[k] = synthesizeSchema(s.Properties[k], defs, depth+1)
		}
		return obj
	case "array":
		if len(s.Items) > 0 {
			var itemSchema oaSchema
			if err := json.Unmarshal(s.Items, &itemSchema); err == nil {
				return []any{synthesizeSchema(&itemSchema, defs, depth+1)}
			}
		}
		return []any{}
	case "integer", "number":
		return 0
	case "boolean":
		return true
	case "null":
		return nil
	default:
		return "string"
	}
}
