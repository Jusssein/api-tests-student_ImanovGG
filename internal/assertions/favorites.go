package assertions

import (
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/managers/favorites/models"
)

// FavoritesContainAdvertisement проверяет, что объявление с advertisementID есть в списке избранного
func FavoritesContainAdvertisement(t *testing.T, list models.FavoritesList, advertisementID string) {
	t.Helper()
	require.Truef(t, hasAdvertisement(list, advertisementID),
		"Объявление %s не найдено в избранном, id в избранном: %v", advertisementID, favoriteIDs(list))
}

// FavoritesNotContainAdvertisement проверяет, что объявления с advertisementID нет в списке избранного
func FavoritesNotContainAdvertisement(t *testing.T, list models.FavoritesList, advertisementID string) {
	t.Helper()
	require.Falsef(t, hasAdvertisement(list, advertisementID),
		"Объявление %s осталось в избранном", advertisementID)
}

// hasAdvertisement ищет объявление в списке избранного по id
func hasAdvertisement(list models.FavoritesList, advertisementID string) bool {
	for _, item := range list.Items {
		if item.Advertisement.Id == advertisementID {
			return true
		}
	}
	return false
}

// favoriteIDs возвращает id объявлений из избранного для сообщения об ошибке
func favoriteIDs(list models.FavoritesList) []string {
	ids := make([]string, 0, len(list.Items))
	for _, item := range list.Items {
		ids = append(ids, item.Advertisement.Id)
	}
	return ids
}
