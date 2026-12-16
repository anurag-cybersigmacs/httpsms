package docs

import (
	"encoding/json"
	"testing"
)

func TestReadDocIsValidJSON(t *testing.T) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(SwaggerInfo.ReadDoc()), &doc); err != nil {
		t.Fatalf("ReadDoc is not valid JSON: %v", err)
	}
	if _, ok := doc["paths"].(map[string]any)["/otp/send"]; !ok {
		t.Fatalf("missing /otp/send")
	}
}
