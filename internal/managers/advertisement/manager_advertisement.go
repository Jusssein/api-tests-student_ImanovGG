package advertisement

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/advertisement"
	"api-tests-template/internal/helpers/response"
	advModels "api-tests-template/internal/managers/advertisement/models"
	listModels "api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/utils"
)

// CreateAdvertisement создаёт объявление, проверяет статус-код и возвращает тело ответа
func CreateAdvertisement(t *testing.T, token string, request advModels.CreateAdvertisementRequest, expectedStatusCode int) string {
	t.Helper()
	fields := map[string]string{
		"title":       request.Title,
		"description": request.Description,
	}
	if request.Price != "" {
		fields["price"] = request.Price
	}
	if request.Quantity != "" {
		fields["quantity"] = request.Quantity
	}
	photoPaths := utils.CreateTestPhotos(t, request.PhotosCount)

	rawResponse := advertisement.HttpPostAdvertisement(t, token, fields, photoPaths)
	return response.ReadBodyWithStatus(t, rawResponse, expectedStatusCode)
}

// CreateAdvertisementOk создаёт объявление, ожидает 201 и возвращает созданное объявление
func CreateAdvertisementOk(t *testing.T, token string, request advModels.CreateAdvertisementRequest) listModels.Advertisement {
	t.Helper()
	body := CreateAdvertisement(t, token, request, http.StatusCreated)
	return unmarshalAdvertisement(t, body)
}

// GetAdvertisement получает объявление по id, проверяет статус-код и возвращает тело ответа
func GetAdvertisement(t *testing.T, id string, expectedStatusCode int) string {
	t.Helper()
	rawResponse := advertisement.HttpGetAdvertisement(t, id)
	return response.ReadBodyWithStatus(t, rawResponse, expectedStatusCode)
}

// GetAdvertisementOk получает объявление по id, ожидает 200 и возвращает объявление
func GetAdvertisementOk(t *testing.T, id string) listModels.Advertisement {
	t.Helper()
	body := GetAdvertisement(t, id, http.StatusOK)
	return unmarshalAdvertisement(t, body)
}

// DeleteAdvertisement удаляет объявление по id, проверяет статус-код и возвращает тело ответа
func DeleteAdvertisement(t *testing.T, token, id string, expectedStatusCode int) string {
	t.Helper()
	rawResponse := advertisement.HttpDeleteAdvertisement(t, token, id)
	return response.ReadBodyWithStatus(t, rawResponse, expectedStatusCode)
}

// GetAdvertisementPhotosOk получает фотографии объявления, ожидает 200 и возвращает список фото
func GetAdvertisementPhotosOk(t *testing.T, token, id string) []listModels.Photo {
	t.Helper()
	rawResponse := advertisement.HttpGetAdvertisementPhotos(t, token, id)
	body := response.ReadBodyWithStatus(t, rawResponse, http.StatusOK)

	var photos []listModels.Photo
	require.NoError(t, json.Unmarshal([]byte(body), &photos), "Не удалось разобрать список фотографий: %s", body)
	return photos
}

// unmarshalAdvertisement разбирает тело ответа в модель объявления
func unmarshalAdvertisement(t *testing.T, body string) listModels.Advertisement {
	t.Helper()
	result := listModels.Advertisement{}
	require.NoError(t, json.Unmarshal([]byte(body), &result), "Не удалось разобрать объявление: %s", body)
	return result
}
