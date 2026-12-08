package recentlyViewed

import (
	"net/http"
	"os"
	"testing"
	"time"

	advertisementClient "api-tests-template/internal/client/http/advertisement"
	recentlyViewedClient "api-tests-template/internal/client/http/recentlyViewed"
	"api-tests-template/internal/managers/auth"
	authModels "api-tests-template/internal/managers/auth/models"
	"api-tests-template/internal/managers/recentlyViewed"
	base "api-tests-template/tests"
	"api-tests-template/tests/utils/advertisementCreating"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

const fixtureRequestInterval = 300 * time.Millisecond

type TestSuite struct {
	suite.Suite
	viewer              authModels.LoginOkResponse
	owner               authModels.LoginOkResponse
	historyNeedsCleanup bool
}

func TestSuiteRun(t *testing.T) { suite.Run(t, &TestSuite{}) }

func (s *TestSuite) SetupSuite() {
	base.SetupSuite()
	base.Precondition("Авторизация тестового зрителя и владельца объявления")
	t := s.T()
	s.viewer = auth.Login(t, os.Getenv("TEST_RECENTLY_VIEWED_LOGIN"), os.Getenv("TEST_RECENTLY_VIEWED_PASSWORD"))
	s.owner = auth.Login(t, os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))
	require.NotEmpty(t, s.viewer.Token, "В ответе авторизации зрителя отсутствует токен")
	require.NotEmpty(t, s.owner.Token, "В ответе авторизации владельца отсутствует токен")
	require.NotEmpty(t, s.viewer.User.Id, "В ответе авторизации зрителя отсутствует ID")
	require.NotEmpty(t, s.owner.User.Id, "В ответе авторизации владельца отсутствует ID")
	require.NotEqual(t, s.viewer.User.Id, s.owner.User.Id, "Нужны два разных тестовых аккаунта")
}

func (s *TestSuite) TearDownSuite() { base.TearDownSuite() }

func (s *TestSuite) SetupTest() {
	t := s.T()
	base.Precondition("История просмотров тестового зрителя пуста")
	items := recentlyViewed.GetRecentlyViewed(t, s.viewer.Token)
	require.Zero(t, len(items), "Для сценария нужен тестовый аккаунт с пустой историей")

	s.historyNeedsCleanup = false
	t.Cleanup(func() {
		if s.historyNeedsCleanup {
			status := cleanupStatus(func() *http.Response {
				return recentlyViewedClient.HttpClearRecentlyViewed(t, s.viewer.Token)
			})
			require.Equal(t, http.StatusNoContent, status, "Очистка тестовой истории просмотров")
		}
	})
}

func (s *TestSuite) createAdvertisement() (string, func()) {
	t := s.T()
	t.Helper()

	// Разносим запросы к стенду при массовом создании и удалении объявлений.
	time.Sleep(fixtureRequestInterval)
	ad := advertisementCreating.CreateTestAdvertisement(&s.Suite, s.owner.Token)
	require.NotEmpty(t, ad.Id, "В ответе создания объявления отсутствует ID")

	requestDeletion := func() *http.Response {
		return advertisementClient.HttpDeleteAdvertisement(t, s.owner.Token, ad.Id)
	}
	deleted := false
	t.Cleanup(func() {
		if !deleted {
			status := cleanupStatus(requestDeletion)
			require.Contains(t, []int{http.StatusNoContent, http.StatusNotFound}, status,
				"Очистка тестового объявления %s", ad.Id)
		}
	})
	return ad.Id, func() {
		raw := requestDeletion()
		defer raw.Body.Close()
		require.Equal(t, http.StatusNoContent, raw.StatusCode, "Удаление тестового объявления")
		deleted = true
	}
}

func (s *TestSuite) recordView(advertisementID string) {
	s.T().Helper()
	s.historyNeedsCleanup = true
	recentlyViewed.RecordView(s.T(), s.viewer.Token, advertisementID)
}

// Записываем просмотр и проверяем через GET, что объявление появилось, а после очистки история пуста.
func (s *TestSuite) TestRecordAndClearHistory() {
	t := s.T()
	adID, _ := s.createAdvertisement()

	t.Log("Записываем просмотр и проверяем историю отдельным GET")
	s.recordView(adID)
	items := recentlyViewed.GetRecentlyViewed(t, s.viewer.Token)
	require.Equal(t, 1, len(items), "После одного просмотра в истории должно быть одно объявление")
	require.Equal(t, adID, items[0].Id, "В истории должно быть просмотренное объявление")

	t.Log("Очищаем историю и проверяем её отдельным GET")
	recentlyViewed.ClearRecentlyViewed(t, s.viewer.Token)
	s.historyNeedsCleanup = false
	require.Zero(t, len(recentlyViewed.GetRecentlyViewed(t, s.viewer.Token)), "История должна быть пуста")
}

// Просматриваем шесть объявлений и проверяем, что в истории остались пять последних.
func (s *TestSuite) TestHistoryKeepsFiveLatestAdvertisements() {
	t := s.T()

	t.Log("Записываем просмотры шести разных объявлений")
	viewedIDs := make([]string, 0, 6)
	for range 6 {
		adID, _ := s.createAdvertisement()
		s.recordView(adID)
		viewedIDs = append(viewedIDs, adID)
	}

	items := recentlyViewed.GetRecentlyViewed(t, s.viewer.Token)
	historyIDs := make([]string, 0, len(items))
	for _, item := range items {
		historyIDs = append(historyIDs, item.Id)
	}

	require.ElementsMatch(t, viewedIDs[1:], historyIDs,
		"В истории должны остаться пять последних просмотренных объявлений")
}

// Удаляем просмотренное объявление и проверяем, что оно исчезло из истории.
func (s *TestSuite) TestDeletedAdvertisementDisappearsFromHistory() {
	t := s.T()
	adID, deleteAdvertisement := s.createAdvertisement()

	s.recordView(adID)
	items := recentlyViewed.GetRecentlyViewed(t, s.viewer.Token)
	require.Equal(t, 1, len(items), "Перед удалением в истории должно быть одно объявление")
	require.Equal(t, adID, items[0].Id, "Перед удалением объявление должно быть в истории")

	t.Log("Удаляем просмотренное объявление и проверяем историю отдельным GET")
	deleteAdvertisement()
	require.Zero(t, len(recentlyViewed.GetRecentlyViewed(t, s.viewer.Token)),
		"После удаления единственного просмотренного объявления история должна быть пуста")
}

func cleanupStatus(request func() *http.Response) int {
	time.Sleep(fixtureRequestInterval)
	for attempt := 0; ; attempt++ {
		response := request()
		_ = response.Body.Close()
		if response.StatusCode != http.StatusServiceUnavailable || attempt == 2 {
			return response.StatusCode
		}
		time.Sleep(time.Second)
	}
}
