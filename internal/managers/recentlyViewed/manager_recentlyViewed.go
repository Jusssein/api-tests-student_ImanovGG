package recentlyViewed

import (
	"encoding/json"
	"net/http"
	"testing"

	client "api-tests-template/internal/client/http/recentlyViewed"
	"api-tests-template/internal/managers/advertisement/models"

	"github.com/stretchr/testify/require"
)

func GetRecentlyViewed(t *testing.T, token string) []models.Advertisement {
	t.Helper()

	raw := client.HttpGetRecentlyViewed(t, token)
	defer raw.Body.Close()
	require.Equal(t, http.StatusOK, raw.StatusCode, "GET /recently-viewed")

	var response struct {
		Items []models.Advertisement `json:"items"`
	}
	require.NoError(t, json.NewDecoder(raw.Body).Decode(&response))
	require.NotNil(t, response.Items, "GET /recently-viewed должен вернуть массив items")
	return response.Items
}

func RecordView(t *testing.T, token, advertisementID string) {
	t.Helper()

	raw := client.HttpRecordView(t, token, advertisementID)
	defer raw.Body.Close()
	require.Equal(t, http.StatusNoContent, raw.StatusCode, "POST /recently-viewed")
}

func ClearRecentlyViewed(t *testing.T, token string) {
	t.Helper()

	raw := client.HttpClearRecentlyViewed(t, token)
	defer raw.Body.Close()
	require.Equal(t, http.StatusNoContent, raw.StatusCode, "DELETE /recently-viewed")
}
