package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPrintOutput_JSON(t *testing.T) {
	data := []byte(`{"rules":[],"limit":20,"offset":0}`)
	if err := printOutput(data, "json"); err != nil {
		t.Fatalf("printOutput(json) failed: %v", err)
	}
}

func TestPrintOutput_Table(t *testing.T) {
	data := []byte(`{"rules":[{"name":"test-rule","node_count":3,"edge_count":2,"version":"1"}],"limit":20,"offset":0}`)
	// printOutput writes to stdout via fmt, just verify it doesn't panic
	if err := printOutput(data, "table"); err != nil {
		t.Fatalf("printOutput(table) failed: %v", err)
	}
}

func TestPrintOutput_YAML(t *testing.T) {
	data := []byte(`{"rules":[],"limit":20}`)
	if err := printOutput(data, "yaml"); err != nil {
		t.Fatalf("printOutput(yaml) failed: %v", err)
	}
}

func TestAPIKey(t *testing.T) {
	// Test default API key
	key := apiKey()
	if key != "dev-api-key" {
		t.Errorf("expected default api key 'dev-api-key', got %q", key)
	}
}

func TestHealthCheckServer(t *testing.T) {
	// Create a test server that responds to /health
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer server.Close()

	body, err := doGet(server.URL + "/health")
	if err != nil {
		t.Fatalf("doGet failed: %v", err)
	}
	var resp map[string]string
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("json decode failed: %v", err)
	}
	if resp["status"] != "ok" {
		t.Errorf("expected status 'ok', got %q", resp["status"])
	}
}

func TestRulesExplainRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/rules/explain" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("X-API-Key") == "" {
			t.Error("X-API-Key header should be set")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"readable_text": "test"})
	}))
	defer server.Close()

	req := map[string]any{
		"drug_code":      "A01",
		"diagnosis_code": "B01",
		"patient_age":    65,
		"patient_gender": "male",
	}
	data, _ := json.Marshal(req)
	body, err := doPost(server.URL+"/api/v1/rules/explain", data)
	if err != nil {
		t.Fatalf("doPost failed: %v", err)
	}
	var resp map[string]string
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("json decode failed: %v", err)
	}
	if resp["readable_text"] != "test" {
		t.Errorf("unexpected response: %v", resp)
	}
}

