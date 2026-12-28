package translate

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func lnxRequestBody(t *testing.T, query string, aligner *int) map[string]any {
	r := httptest.NewRequest("POST", "/translate_a/t?"+query, strings.NewReader("q=hello"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req, _, err := ToLingvanexRequest(r, "http://lnx/api/translate", aligner)
	assert.Equal(t, nil, err)
	raw, err := io.ReadAll(req.Body)
	assert.Equal(t, nil, err)
	var body map[string]any
	assert.Equal(t, nil, json.Unmarshal(raw, &body))
	return body
}

func TestToLingvanexRequestAligner(t *testing.T) {
	aligner := 2

	body := lnxRequestBody(t, "sl=en&tl=es", &aligner)
	assert.Equal(t, "en", body["source"])
	assert.Equal(t, float64(2), body["aligner"])

	body = lnxRequestBody(t, "sl=auto&tl=en", &aligner)
	assert.NotContains(t, body, "source")
	assert.NotContains(t, body, "aligner")

	body = lnxRequestBody(t, "sl=en&tl=es", nil)
	assert.NotContains(t, body, "aligner")
}

func TestGetLanguageParamsNormalizesModernCodes(t *testing.T) {
	r := httptest.NewRequest("POST", "/translate_a/t?sl=he&tl=en", nil)
	from, to, err := GetLanguageParams(r)
	assert.Equal(t, nil, err)
	assert.Equal(t, "iw", from)
	assert.Equal(t, "en", to)

	r = httptest.NewRequest("POST", "/translate_a/t?sl=en&tl=fil", nil)
	from, to, err = GetLanguageParams(r)
	assert.Equal(t, nil, err)
	assert.Equal(t, "en", from)
	assert.Equal(t, "tl", to)
}
