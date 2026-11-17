package favorites

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/favorites"
	"api-tests-template/internal/helpers/response"
	"api-tests-template/internal/managers/favorites/models"
)

// favoritesPageSize размер страницы избранного (API принимает только 10, 20 или 50)
const favoritesPageSize = 50

// AddToFavorites добавляет объявление в избранное, проверяет статус-код и возвращает тело ответа
func AddToFavorites(t *testing.T, token, advertisementID string, expectedStatusCode int) string {
	t.Helper()
	rawResponse := favorites.HttpPostFavorite(t, token, models.AddFavoriteRequest{AdvertisementID: advertisementID})
	return response.ReadBodyWithStatus(t, rawResponse, expectedStatusCode)
}

// AddToFavoritesOk добавляет объявление в избранное, ожидает 201 и возвращает запись избранного
func AddToFavoritesOk(t *testing.T, token, advertisementID string) models.FavoriteItem {
	t.Helper()
	body := AddToFavorites(t, token, advertisementID, http.StatusCreated)

	result := models.FavoriteItem{}
	require.NoError(t, json.Unmarshal([]byte(body), &result), "Не удалось разобрать ответ: %s", body)
	return result
}

// GetFavorites получает список избранного, проверяет статус-код и возвращает тело ответа
func GetFavorites(t *testing.T, token string, expectedStatusCode int) string {
	t.Helper()
	rawResponse := favorites.HttpGetFavorites(t, token, favoritesPageSize)
	return response.ReadBodyWithStatus(t, rawResponse, expectedStatusCode)
}

// GetFavoritesOk получает список избранного, ожидает 200 и возвращает список
func GetFavoritesOk(t *testing.T, token string) models.FavoritesList {
	t.Helper()
	body := GetFavorites(t, token, http.StatusOK)

	result := models.FavoritesList{}
	require.NoError(t, json.Unmarshal([]byte(body), &result), "Не удалось разобрать список избранного: %s", body)
	return result
}

// RemoveFromFavorites удаляет объявление из избранного, проверяет статус-код и возвращает тело ответа
func RemoveFromFavorites(t *testing.T, token, advertisementID string, expectedStatusCode int) string {
	t.Helper()
	rawResponse := favorites.HttpDeleteFavorite(t, token, advertisementID)
	return response.ReadBodyWithStatus(t, rawResponse, expectedStatusCode)
}
