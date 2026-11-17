package response

import (
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// ReadBodyWithStatus проверяет статус-код ответа и возвращает тело как строку.
// При несовпадении статуса тело ответа выводится в сообщении об ошибке, чтобы была видна причина
func ReadBodyWithStatus(t *testing.T, rawResponse *http.Response, expectedStatusCode int) string {
	t.Helper()
	defer rawResponse.Body.Close()

	body, err := io.ReadAll(rawResponse.Body)
	require.NoError(t, err, "Не удалось прочитать тело ответа")

	require.Equalf(t, expectedStatusCode, rawResponse.StatusCode,
		"HTTP status code должен быть %d, тело ответа: %s", expectedStatusCode, string(body))

	return string(body)
}
