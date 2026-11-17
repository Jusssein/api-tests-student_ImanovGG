package assertions

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// ErrorResponse проверяет, что в теле ответа с ошибкой заданы ожидаемые поля error и message
func ErrorResponse(t *testing.T, body, expectedCode, expectedMessage string) {
	t.Helper()
	require.Equal(t, expectedCode, gjson.Get(body, "error").String(), "Некорректное значение error, тело ответа: %s", body)
	require.Equal(t, expectedMessage, gjson.Get(body, "message").String(), "Некорректное значение message, тело ответа: %s", body)
}

// ErrorResponseContains проверяет код ошибки и наличие в message всех переданных фрагментов
func ErrorResponseContains(t *testing.T, body, expectedCode string, messageParts ...string) {
	t.Helper()
	require.Equal(t, expectedCode, gjson.Get(body, "error").String(), "Некорректное значение error, тело ответа: %s", body)
	message := gjson.Get(body, "message").String()
	for _, part := range messageParts {
		require.Contains(t, message, part, "В message нет ожидаемого фрагмента")
	}
}
