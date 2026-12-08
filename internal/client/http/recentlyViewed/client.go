package recentlyViewed

import (
	"net/http"
	"testing"

	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
)

func HttpGetRecentlyViewed(t *testing.T, token string) *http.Response {
	t.Helper()

	return apiRunner.GetRunner().Auth(token).Create().
		Get(path.RecentlyViewedPath).
		Expect(t).
		End().Response
}

func HttpRecordView(t *testing.T, token, advertisementID string) *http.Response {
	t.Helper()

	request := struct {
		AdvertisementID string `json:"advertisement_id"`
	}{AdvertisementID: advertisementID}

	return apiRunner.GetRunner().Auth(token).Create().
		Post(path.RecentlyViewedPath).
		ContentType("application/json").
		JSON(request).
		Expect(t).
		End().Response
}

func HttpClearRecentlyViewed(t *testing.T, token string) *http.Response {
	t.Helper()

	return apiRunner.GetRunner().Auth(token).Create().
		Delete(path.RecentlyViewedPath).
		Expect(t).
		End().Response
}
