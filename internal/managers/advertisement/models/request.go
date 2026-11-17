package models

import (
	"strconv"

	"api-tests-template/internal/utils"
)

// CreateAdvertisementRequest данные для создания объявления.
// Поля передаются как строки, чтобы в негативных тестах можно было отправить некорректные значения.
// Price и Quantity не отправляются, если пустые; PhotosCount — сколько картинок приложить к запросу
type CreateAdvertisementRequest struct {
	Title       string
	Description string
	Price       string
	Quantity    string
	PhotosCount int
}

// Тестовые данные валидного объявления
const (
	TitlePrefix       = "autotest-"
	titleRandomLength = 12
	ValidDescription  = "Описание объявления, созданного автотестом"
	ValidPrice        = 1500.5
	ValidQuantity     = 3
	ValidPhotosCount  = 1
)

// NewValidCreateAdvertisementRequest возвращает корректные данные объявления со всеми параметрами
// и уникальным названием, чтобы повторные прогоны не пересекались по данным
func NewValidCreateAdvertisementRequest() CreateAdvertisementRequest {
	return CreateAdvertisementRequest{
		Title:       TitlePrefix + utils.RandomString(titleRandomLength),
		Description: ValidDescription,
		Price:       strconv.FormatFloat(ValidPrice, 'f', -1, 64),
		Quantity:    strconv.Itoa(ValidQuantity),
		PhotosCount: ValidPhotosCount,
	}
}
