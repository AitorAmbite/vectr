package httpclient

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"vectr/internal/models"
)

// shellQuote safely quotes a string for POSIX shells using single quotes.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ExportCurl converts a RequestSpec into a safe, copy-ready cURL command.
func ExportCurl(req models.RequestSpec, env *models.Environment) string {
	vars := envMap(env)
	resolvedURL, err := buildURL(req, vars)
	if err != nil {
		resolvedURL = strings.TrimSpace(Interpolate(req.URL, vars))
	}

	parts := []string{"curl", "-X", normalizeMethod(req.Method), shellQuote(resolvedURL)}

	if req.InsecureTLS {
		parts = append(parts, "-k")
	}
	if req.FollowRedirects {
		parts = append(parts, "-L")
	}

	defaultCT := ""
	if req.Body.Type == "json" {
		defaultCT = "application/json"
	}
	if headers, hErr := resolveHeaders(req, vars, defaultCT, false); hErr == nil {
		for _, h := range headers {
			parts = append(parts, "-H", shellQuote(h.Key+": "+h.Value))
		}
	}

	switch req.Body.Type {
	case "json", "raw":
		if req.Body.Content != "" {
			parts = append(parts, "--data-raw", shellQuote(Interpolate(req.Body.Content, vars)))
		}
	case "urlencoded":
		form := url.Values{}
		for _, kv := range req.Body.FormParams {
			if kv.Enabled && strings.TrimSpace(kv.Key) != "" {
				form.Add(strings.TrimSpace(Interpolate(kv.Key, vars)), Interpolate(kv.Value, vars))
			}
		}
		if encoded := form.Encode(); encoded != "" {
			parts = append(parts, "--data-raw", shellQuote(encoded))
		}
	case "multipart":
		for _, mp := range req.Body.Multipart {
			if !mp.Enabled {
				continue
			}
			k := strings.TrimSpace(Interpolate(mp.Key, vars))
			if k == "" {
				continue
			}
			v := Interpolate(mp.Value, vars)
			if mp.Type == "file" {
				parts = append(parts, "-F", shellQuote(k+"=@"+v))
			} else {
				parts = append(parts, "-F", shellQuote(k+"="+v))
			}
		}
	}

	return strings.Join(parts, " \\\n  ")
}

// ImportCurl parses a cURL command string into a RequestSpec.
func ImportCurl(raw string) (models.RequestSpec, error) {
	cleaned := strings.ReplaceAll(strings.ReplaceAll(raw, "\\\r\n", " "), "\\\n", " ")
	tokens, err := tokenizeShell(cleaned)
	if err != nil {
		return models.RequestSpec{}, err
	}
	if len(tokens) == 0 {
		return models.RequestSpec{}, errors.New("empty cURL command")
	}

	idx := 0
	if strings.EqualFold(tokens[0], "curl") {
		idx = 1
	}

	spec := models.RequestSpec{
		Params:          []models.KeyValue{},
		Headers:         []models.KeyValue{},
		Auth:            models.AuthConfig{Type: "none", APIKeyIn: "header"},
		Body:            models.BodyConfig{Type: "none", FormParams: []models.KeyValue{}},
		TimeoutMs:       defaultTimeoutMs,
		FollowRedirects: true,
	}

	var dataParts []string

	for i := idx; i < len(tokens); i++ {
		tok := tokens[i]
		nextVal := func() (string, bool) {
			if i+1 < len(tokens) {
				i++
				return tokens[i], true
			}
			return "", false
		}

		switch tok {
		case "-X", "--request":
			if v, ok := nextVal(); ok {
				spec.Method = strings.ToUpper(strings.TrimSpace(v))
			}
		case "-H", "--header":
			if v, ok := nextVal(); ok {
				if parts := strings.SplitN(v, ":", 2); len(parts) == 2 {
					k, val := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
					if strings.EqualFold(k, "Authorization") && strings.HasPrefix(val, "Bearer ") {
						spec.Auth = models.AuthConfig{
							Type:     "bearer",
							Token:    strings.TrimSpace(strings.TrimPrefix(val, "Bearer ")),
							APIKeyIn: "header",
						}
					} else {
						spec.Headers = append(spec.Headers, models.KeyValue{
							ID:      fmt.Sprintf("hdr-%d", len(spec.Headers)+1),
							Key:     k,
							Value:   val,
							Enabled: true,
						})
					}
				}
			}
		case "-d", "--data", "--data-raw", "--data-binary", "--data-ascii":
			if v, ok := nextVal(); ok {
				dataParts = append(dataParts, v)
			}
		case "-u", "--user":
			if v, ok := nextVal(); ok {
				up := strings.SplitN(v, ":", 2)
				pass := ""
				if len(up) == 2 {
					pass = up[1]
				}
				spec.Auth = models.AuthConfig{
					Type:     "basic",
					Username: up[0],
					Password: pass,
					APIKeyIn: "header",
				}
			}
		case "-k", "--insecure":
			spec.InsecureTLS = true
		case "-L", "--location":
			spec.FollowRedirects = true
		case "--url":
			if v, ok := nextVal(); ok {
				spec.URL = v
			}
		default:
			if !strings.HasPrefix(tok, "-") && spec.URL == "" {
				spec.URL = tok
			}
		}
	}

	if spec.URL == "" {
		return models.RequestSpec{}, errors.New("no URL found in cURL command")
	}

	if parsed, err := url.Parse(spec.URL); err == nil && parsed.RawQuery != "" {
		for k, vals := range parsed.Query() {
			for _, v := range vals {
				spec.Params = append(spec.Params, models.KeyValue{
					ID:      fmt.Sprintf("prm-%d", len(spec.Params)+1),
					Key:     k,
					Value:   v,
					Enabled: true,
				})
			}
		}
		parsed.RawQuery = ""
		spec.URL = parsed.String()
	}

	if len(dataParts) > 0 {
		joined := strings.Join(dataParts, "&")
		trimmed := strings.TrimSpace(joined)
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			spec.Body.Type = "json"
		} else {
			spec.Body.Type = "raw"
		}
		spec.Body.Content = joined
		if spec.Method == "" {
			spec.Method = "POST"
		}
	}
	spec.Method = normalizeMethod(spec.Method)
	spec.Name = deriveRequestName(spec.Method, spec.URL)
	return spec, nil
}

func deriveRequestName(method, rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return method + " Request"
	}
	p := strings.TrimSpace(u.Path)
	if p == "" || p == "/" {
		return method + " " + u.Host
	}
	return method + " " + p
}

func tokenizeShell(input string) ([]string, error) {
	var tokens []string
	var cur strings.Builder
	inSingle, inDouble, escaped := false, false, false

	for i := 0; i < len(input); i++ {
		ch := input[i]
		if escaped {
			cur.WriteByte(ch)
			escaped = false
			continue
		}
		if ch == '\\' && !inSingle {
			escaped = true
			continue
		}
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if ch == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if !inSingle && !inDouble && (ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r') {
			if cur.Len() > 0 {
				tokens = append(tokens, cur.String())
				cur.Reset()
			}
			continue
		}
		cur.WriteByte(ch)
	}
	if inSingle || inDouble {
		return nil, errors.New("unclosed quote in cURL command")
	}
	if cur.Len() > 0 {
		tokens = append(tokens, cur.String())
	}
	return tokens, nil
}
