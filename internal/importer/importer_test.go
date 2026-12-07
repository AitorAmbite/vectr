package importer

import (
	"testing"
)

func TestParseCollections_PostmanV21(t *testing.T) {
	pm := `{
		"info": { "name": "Payments API", "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json" },
		"item": [
			{
				"name": "Invoices",
				"item": [
					{
						"name": "Create Invoice",
						"request": {
							"method": "POST",
							"header": [{"key": "X-Env", "value": "prod"}],
							"auth": { "type": "bearer", "bearer": [{"key": "token", "value": "{{tok}}"}] },
							"url": { "raw": "https://api.example.com/invoices?currency=EUR", "query": [{"key": "currency", "value": "EUR"}] },
							"body": { "mode": "raw", "raw": "{\"amount\":42}", "options": {"raw": {"language": "json"}} }
						}
					}
				]
			}
		]
	}`

	cols, err := ParseCollections([]byte(pm))
	if err != nil {
		t.Fatalf("ParseCollections failed: %v", err)
	}
	if len(cols) != 1 || cols[0].Name != "PAYMENTS API" || len(cols[0].Requests) != 1 {
		t.Fatalf("unexpected parsed collections: %+v", cols)
	}
	req := cols[0].Requests[0]
	if req.Name != "Create Invoice" || req.Folder != "INVOICES" || req.Method != "POST" {
		t.Fatalf("unexpected request metadata: %+v", req)
	}
	if req.URL != "https://api.example.com/invoices" || len(req.Params) != 1 || req.Params[0].Key != "currency" {
		t.Fatalf("unexpected URL/params: url=%q params=%+v", req.URL, req.Params)
	}
	if req.Auth.Type != "bearer" || req.Auth.Token != "{{tok}}" {
		t.Fatalf("unexpected auth: %+v", req.Auth)
	}
	if req.Body.Type != "json" || req.Body.Content != `{"amount":42}` {
		t.Fatalf("unexpected body: %+v", req.Body)
	}
}

func TestParseCollections_VectrV1(t *testing.T) {
	raw := `{
		"schema": "vectr.collections/v1",
		"collections": [
			{
				"id": "old-id",
				"name": "CORE",
				"requests": [
					{ "id": "r1", "name": "Ping", "method": "GET", "url": "https://example.com/ping" }
				]
			}
		]
	}`

	cols, err := ParseCollections([]byte(raw))
	if err != nil {
		t.Fatalf("ParseCollections VECTR failed: %v", err)
	}
	if len(cols) != 1 || cols[0].Name != "CORE" || len(cols[0].Requests) != 1 {
		t.Fatalf("unexpected VECTR collections: %+v", cols)
	}
	if cols[0].ID == "old-id" {
		t.Fatalf("expected freshly generated collection ID to avoid collisions")
	}
}

func TestParseCollections_OpenAPI3(t *testing.T) {
	oa := `{
		"openapi": "3.0.3",
		"info": { "title": "Orders API" },
		"servers": [{ "url": "https://api.orders.test/v1" }],
		"paths": {
			"/orders": {
				"get": {
					"summary": "List Orders",
					"parameters": [{ "name": "status", "in": "query", "schema": { "type": "string", "enum": ["open", "closed"] } }]
				},
				"post": {
					"summary": "Create Order",
					"requestBody": {
						"content": {
							"application/json": {
								"schema": { "$ref": "#/components/schemas/NewOrder" }
							}
						}
					}
				}
			}
		},
		"components": {
			"schemas": {
				"NewOrder": {
					"type": "object",
					"properties": {
						"sku": { "type": ["string", "null"], "example": "BOLT-9" },
						"qty": { "type": "integer", "default": 2 }
					}
				}
			}
		}
	}`

	cols, err := ParseCollections([]byte(oa))
	if err != nil {
		t.Fatalf("ParseCollections OpenAPI failed: %v", err)
	}
	if len(cols) != 1 || cols[0].Name != "ORDERS API" || len(cols[0].Requests) != 2 {
		t.Fatalf("unexpected OpenAPI collections: %+v", cols)
	}
	getReq := cols[0].Requests[0]
	postReq := cols[0].Requests[1]
	// Sorted alphabetically by Name inside folder "ORDERS": Create Order, then List Orders
	if getReq.Name == "Create Order" {
		getReq, postReq = postReq, getReq
	}
	if getReq.Folder != "ORDERS" || getReq.Method != "GET" || getReq.URL != "https://api.orders.test/v1/orders" || len(getReq.Params) != 1 || getReq.Params[0].Value != "open" {
		t.Fatalf("unexpected GET request: %+v", getReq)
	}
	if postReq.Folder != "ORDERS" || postReq.Method != "POST" || postReq.Body.Type != "json" || postReq.Body.Content == "" {
		t.Fatalf("unexpected POST request: %+v", postReq)
	}
}
