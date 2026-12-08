package recentlyViewed

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	adClient "api-tests-template/internal/client/http/advertisement"
	apiRunner "api-tests-template/internal/helpers/api-runner"
	"api-tests-template/internal/managers/advertisement"
	"api-tests-template/internal/managers/advertisement/models"
	"api-tests-template/internal/managers/auth"
	errorModels "api-tests-template/internal/managers/error/models"
	"api-tests-template/internal/utils"
	base "api-tests-template/tests"
)

const historyPath = "/recently-viewed"

func login(t *testing.T, prefix string) string {
	t.Helper()
	user := auth.Login(t, os.Getenv(prefix+"_LOGIN"), os.Getenv(prefix+"_PASSWORD"))
	require.NotEmpty(t, user.Token)
	return user.Token
}

func loginOwnerAndViewer(t *testing.T) (string, string) {
	t.Helper()
	require.NotEmpty(t, os.Getenv("TEST_LOGIN"), "Укажите TEST_LOGIN для владельца объявлений")
	require.NotEmpty(t, os.Getenv("TEST_RECENTLY_VIEWED_LOGIN"), "Укажите TEST_RECENTLY_VIEWED_LOGIN для просмотра объявлений")
	require.False(t, strings.EqualFold(os.Getenv("TEST_LOGIN"), os.Getenv("TEST_RECENTLY_VIEWED_LOGIN")), "Нужны два разных тестовых аккаунта")
	return login(t, "TEST"), login(t, "TEST_RECENTLY_VIEWED")
}

func postView(t *testing.T, token string, body map[string]string) *http.Response {
	t.Helper()
	return apiRunner.GetRunner().Auth(token).Create().Post(historyPath).
		ContentType("application/json").JSON(body).Expect(t).End().Response
}

func requireJSON(t *testing.T, resp *http.Response) {
	t.Helper()
	mediaType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	require.NoError(t, err)
	require.Equal(t, "application/json", mediaType)
}

func assertStatus(t *testing.T, resp *http.Response, status int) {
	t.Helper()
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equalf(t, status, resp.StatusCode, "Ответ API: %s", body)
	if status == http.StatusNoContent {
		require.Empty(t, body)
		return
	}
	if status >= http.StatusBadRequest {
		requireJSON(t, resp)
		var apiError *errorModels.ErrorResponse
		require.NoError(t, json.Unmarshal(body, &apiError))
		require.NotNil(t, apiError, "Ожидается объект ErrorResponse")
	}
}

func recordView(t *testing.T, token, id string) {
	t.Helper()
	assertStatus(t, postView(t, token, map[string]string{"advertisement_id": id}), http.StatusNoContent)
}

func historyIDs(t *testing.T, token string) []string {
	t.Helper()
	resp := apiRunner.GetRunner().Auth(token).Create().Get(historyPath).Expect(t).End().Response
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	requireJSON(t, resp)
	var list models.AdvertisementsList
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&list))
	require.NotNil(t, list.Items, "Ожидается массив items")
	ids := make([]string, 0, len(list.Items))
	for _, ad := range list.Items {
		require.NotEmpty(t, ad.Id)
		ids = append(ids, ad.Id)
	}
	return ids
}

func clearHistory(t *testing.T, token string) {
	t.Helper()
	resp := apiRunner.GetRunner().Auth(token).Create().Delete(historyPath).Expect(t).End().Response
	assertStatus(t, resp, http.StatusNoContent)
}

func createAd(t *testing.T, owner string) string {
	t.Helper()
	ad := advertisement.CreateAdvertisement(t, owner, models.CreateAdvertisementRequest{
		Title: utils.RandomString(16), Description: utils.RandomString(32), Price: 100, Quantity: 2,
		Photos: []models.PhotoFile{utils.RandomPhoto(utils.RandomString(12))},
	})
	require.NotEmpty(t, ad.Id)
	t.Cleanup(func() {
		resp := adClient.HttpDeleteAdvertisement(t, owner, ad.Id)
		// В сценарии удаления объявление уже может отсутствовать.
		if resp.StatusCode == http.StatusNotFound {
			resp.Body.Close()
			return
		}
		assertStatus(t, resp, http.StatusNoContent)
	})
	return ad.Id
}

func TestHistoryOrderAndLimit(t *testing.T) {
	base.SetupSuite()
	owner, viewer := loginOwnerAndViewer(t)
	clearHistory(t, viewer)
	require.Empty(t, historyIDs(t, viewer))

	var ids []string
	for range 6 {
		ids = append(ids, createAd(t, owner))
	}
	// Открываем карточки в порядке, обратном порядку создания.
	slices.Reverse(ids)
	for i, id := range ids {
		recordView(t, viewer, id)
		want := slices.Clone(ids[max(0, i-4) : i+1])
		slices.Reverse(want)
		require.Equal(t, want, historyIDs(t, viewer))
	}
	recordView(t, viewer, ids[2])
	require.Equal(t, []string{ids[2], ids[5], ids[4], ids[3], ids[1]}, historyIDs(t, viewer))
	clearHistory(t, viewer)
	require.Empty(t, historyIDs(t, viewer))
}

func TestHistoryExcludesDeletedAdvertisement(t *testing.T) {
	base.SetupSuite()
	owner, viewer := loginOwnerAndViewer(t)
	kept, deleted := createAd(t, owner), createAd(t, owner)
	recordView(t, viewer, kept)
	recordView(t, viewer, deleted)
	before := historyIDs(t, viewer)
	require.Contains(t, before, deleted)
	assertStatus(t, adClient.HttpDeleteAdvertisement(t, owner, deleted), http.StatusNoContent)
	after := historyIDs(t, viewer)
	require.NotContains(t, after, deleted)
	require.Contains(t, after, kept)
}

func TestHistoryIsPrivate(t *testing.T) {
	base.SetupSuite()
	owner, viewer := loginOwnerAndViewer(t)
	id := createAd(t, owner)
	otherID := createAd(t, viewer)
	recordView(t, owner, otherID)
	ownerHistory := historyIDs(t, owner)
	require.Contains(t, ownerHistory, otherID)
	recordView(t, viewer, id)
	require.Contains(t, historyIDs(t, viewer), id)
	require.NotContains(t, historyIDs(t, owner), id)
	clearHistory(t, viewer)
	require.Empty(t, historyIDs(t, viewer))
	require.Equal(t, ownerHistory, historyIDs(t, owner))
}

func TestInvalidView(t *testing.T) {
	base.SetupSuite()
	viewer := login(t, "TEST_RECENTLY_VIEWED")
	before := historyIDs(t, viewer)
	for _, tc := range []struct {
		name   string
		body   map[string]string
		status int
	}{
		{"missing_id", map[string]string{}, http.StatusBadRequest},
		{"invalid_uuid", map[string]string{"advertisement_id": "invalid"}, http.StatusBadRequest},
		{"unknown_id", map[string]string{"advertisement_id": uuid.NewString()}, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertStatus(t, postView(t, viewer, tc.body), tc.status)
			require.Equal(t, before, historyIDs(t, viewer))
		})
	}
}

func TestHistoryRequiresAuthorization(t *testing.T) {
	base.SetupSuite()
	for _, tc := range []struct{ name, token string }{{"guest", ""}, {"invalid_token", "invalid"}} {
		t.Run(tc.name, func(t *testing.T) {
			api := apiRunner.GetRunner().Auth(tc.token)
			t.Run("list", func(t *testing.T) {
				assertStatus(t, api.Create().Get(historyPath).Expect(t).End().Response, http.StatusUnauthorized)
			})
			t.Run("record", func(t *testing.T) {
				assertStatus(t, postView(t, tc.token, map[string]string{"advertisement_id": uuid.NewString()}), http.StatusUnauthorized)
			})
			t.Run("clear", func(t *testing.T) {
				assertStatus(t, api.Create().Delete(historyPath).Expect(t).End().Response, http.StatusUnauthorized)
			})
		})
	}
}
