package models

import advModels "api-tests-template/internal/managers/advertisements/models"

// AddFavoriteRequest тело запроса POST /favorites
type AddFavoriteRequest struct {
	AdvertisementID string `json:"advertisement_id,omitempty"`
}

// FavoriteItem элемент избранного: ответ POST /favorites и элемент списка GET /favorites
type FavoriteItem struct {
	FavoriteID    string                  `json:"favorite_id"`
	AddedAt       string                  `json:"added_at"`
	Advertisement advModels.Advertisement `json:"advertisement"`
}

// FavoritesList ответ GET /favorites
type FavoritesList struct {
	Items      []FavoriteItem `json:"items"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	Total      int            `json:"total"`
	TotalPages int            `json:"total_pages"`
}
