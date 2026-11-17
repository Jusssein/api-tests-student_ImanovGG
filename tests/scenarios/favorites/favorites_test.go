package favorites

import (
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"api-tests-template/internal/assertions"
	"api-tests-template/internal/constants/apierrors"
	"api-tests-template/internal/constants/env"
	"api-tests-template/internal/managers/advertisement"
	advModels "api-tests-template/internal/managers/advertisement/models"
	listModels "api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/managers/auth"
	authModels "api-tests-template/internal/managers/auth/models"
	"api-tests-template/internal/managers/favorites"
	"api-tests-template/internal/utils"

	base "api-tests-template/tests"
)

const (
	invalidToken           = "incorrect_token"
	invalidAdvertisementID = "abc"
	nilUUID                = "00000000-0000-0000-0000-000000000000"
)

// TestSuite использует два аккаунта: продавец (second) создаёт объявления,
// покупатель (основной аккаунт) добавляет их в избранное — своё объявление в избранное добавить нельзя
type TestSuite struct {
	suite.Suite
	buyer  authModels.LoginOkResponse
	seller authModels.LoginOkResponse
}

func TestSuiteRun(t *testing.T) {
	suite.Run(t, &TestSuite{})
}

func (s *TestSuite) SetupSuite() {
	base.SetupSuite()

	base.Precondition("Авторизация покупателя (TEST_LOGIN)")
	s.buyer = auth.Login(s.T(), os.Getenv(env.Login), os.Getenv(env.Password))

	base.Precondition("Авторизация продавца (TEST_LOGIN_SECOND)")
	require.NotEmpty(s.T(), os.Getenv(env.SecondLogin),
		"Не задан %s: для тестов избранного нужен второй аккаунт, см. README", env.SecondLogin)
	s.seller = auth.Login(s.T(), os.Getenv(env.SecondLogin), os.Getenv(env.SecondPassword))
	require.NotEqual(s.T(), s.buyer.User.Id, s.seller.User.Id,
		"TEST_LOGIN и TEST_LOGIN_SECOND должны быть разными аккаунтами")
}

func (s *TestSuite) TearDownSuite() {
	base.TearDownSuite()
}

// createAdvertisement создаёт объявление от имени пользователя и регистрирует его удаление после теста.
// Возвращает объявление и функцию, которой тест отмечает, что сам уже удалил объявление
func (s *TestSuite) createAdvertisement(t *testing.T, owner authModels.LoginOkResponse) (listModels.Advertisement, func()) {
	t.Helper()
	request := advModels.NewValidCreateAdvertisementRequest()

	base.Precondition("Создаём объявление " + request.Title + " от пользователя " + owner.User.Id)
	created := advertisement.CreateAdvertisementOk(t, owner.Token, request)

	deleted := false
	t.Cleanup(func() {
		if deleted {
			return
		}
		base.Cleanup("Удаляем объявление " + created.Id)
		advertisement.DeleteAdvertisement(t, owner.Token, created.Id, http.StatusNoContent)
	})

	return created, func() { deleted = true }
}

// addToFavoritesWithCleanup добавляет объявление в избранное покупателя и регистрирует удаление из избранного
// после теста. Возвращает функцию, которой тест отмечает, что объявления в избранном уже нет
func (s *TestSuite) addToFavoritesWithCleanup(t *testing.T, advertisementID string) func() {
	t.Helper()
	base.Step("Добавляем объявление " + advertisementID + " в избранное")
	favorite := favorites.AddToFavoritesOk(t, s.buyer.Token, advertisementID)
	require.Equal(t, advertisementID, favorite.Advertisement.Id, "В ответе добавления другое объявление")
	require.NotEmpty(t, favorite.FavoriteID, "В ответе добавления пустой favorite_id")

	removed := false
	t.Cleanup(func() {
		if removed {
			return
		}
		base.Cleanup("Удаляем объявление " + advertisementID + " из избранного")
		favorites.RemoveFromFavorites(t, s.buyer.Token, advertisementID, http.StatusNoContent)
	})

	return func() { removed = true }
}

// Positive: добавленное объявление появляется в избранном, а удалённое из избранного — пропадает
func (s *TestSuite) TestAddAndRemoveFavoritePositive() {
	t := s.T()
	ad, _ := s.createAdvertisement(t, s.seller)
	markRemoved := s.addToFavoritesWithCleanup(t, ad.Id)

	base.Step("Получаем список избранного после добавления")
	assertions.FavoritesContainAdvertisement(t, favorites.GetFavoritesOk(t, s.buyer.Token), ad.Id)
	base.Check("Объявление есть в избранном")

	base.Step("Удаляем объявление из избранного")
	favorites.RemoveFromFavorites(t, s.buyer.Token, ad.Id, http.StatusNoContent)
	markRemoved()

	base.Step("Получаем список избранного после удаления")
	assertions.FavoritesNotContainAdvertisement(t, favorites.GetFavoritesOk(t, s.buyer.Token), ad.Id)
	base.Check("Объявления больше нет в избранном")
}

// Positive: после удаления самого объявления оно пропадает из избранного
func (s *TestSuite) TestDeletedAdvertisementDisappearsFromFavoritesPositive() {
	t := s.T()
	ad, markAdDeleted := s.createAdvertisement(t, s.seller)
	markRemoved := s.addToFavoritesWithCleanup(t, ad.Id)
	assertions.FavoritesContainAdvertisement(t, favorites.GetFavoritesOk(t, s.buyer.Token), ad.Id)

	base.Step("Продавец удаляет объявление " + ad.Id)
	advertisement.DeleteAdvertisement(t, s.seller.Token, ad.Id, http.StatusNoContent)
	markAdDeleted()
	markRemoved()

	base.Step("Проверяем, что объявление больше не открывается")
	body := advertisement.GetAdvertisement(t, ad.Id, http.StatusNotFound)
	assertions.ErrorResponse(t, body, apierrors.CodeNotFound, apierrors.MsgAdvertisementNotFound)

	base.Step("Получаем список избранного покупателя")
	assertions.FavoritesNotContainAdvertisement(t, favorites.GetFavoritesOk(t, s.buyer.Token), ad.Id)
	base.Check("Удалённое объявление исчезло из избранного")
}

// Negative: добавление в избранное несуществующего или некорректного ad_id
func (s *TestSuite) TestAddNonexistentAdvertisementNegative() {
	s.Run("Несуществующий UUID", func() {
		adID := utils.RandomUUID()
		base.Step("Добавляем в избранное несуществующее объявление " + adID)
		body := favorites.AddToFavorites(s.T(), s.buyer.Token, adID, http.StatusNotFound)

		assertions.ErrorResponse(s.T(), body, apierrors.CodeNotFound, apierrors.MsgAdvertisementNotFound)
		base.Check("Получили 404: " + apierrors.MsgAdvertisementNotFound)
	})

	s.Run("Некорректный формат id", func() {
		base.Step("Добавляем в избранное объявление с id " + invalidAdvertisementID)
		body := favorites.AddToFavorites(s.T(), s.buyer.Token, invalidAdvertisementID, http.StatusBadRequest)

		assertions.ErrorResponseContains(s.T(), body, apierrors.CodeInvalidRequest, apierrors.MsgInvalidUUID)
		base.Check("Получили 400 с ошибкой формата UUID")
	})
}

// Negative: удаление из избранного несуществующего или некорректного ad_id
func (s *TestSuite) TestRemoveNonexistentAdvertisementNegative() {
	s.Run("Несуществующий UUID", func() {
		adID := utils.RandomUUID()
		base.Step("Удаляем из избранного несуществующее объявление " + adID)
		body := favorites.RemoveFromFavorites(s.T(), s.buyer.Token, adID, http.StatusNotFound)

		assertions.ErrorResponse(s.T(), body, apierrors.CodeNotFound, apierrors.MsgFavoriteNotFound)
		base.Check("Получили 404: " + apierrors.MsgFavoriteNotFound)
	})

	s.Run("Существующее объявление, которого нет в избранном", func() {
		ad, _ := s.createAdvertisement(s.T(), s.seller)
		base.Step("Удаляем из избранного объявление " + ad.Id + ", которое туда не добавляли")
		body := favorites.RemoveFromFavorites(s.T(), s.buyer.Token, ad.Id, http.StatusNotFound)

		assertions.ErrorResponse(s.T(), body, apierrors.CodeNotFound, apierrors.MsgFavoriteNotFound)
		base.Check("Получили 404: " + apierrors.MsgFavoriteNotFound)
	})

	s.Run("Некорректный формат id", func() {
		base.Step("Удаляем из избранного объявление с id " + invalidAdvertisementID)
		body := favorites.RemoveFromFavorites(s.T(), s.buyer.Token, invalidAdvertisementID, http.StatusBadRequest)

		assertions.ErrorResponse(s.T(), body, apierrors.CodeInvalidRequest, apierrors.MsgInvalidAdvertisementID)
		base.Check("Получили 400: " + apierrors.MsgInvalidAdvertisementID)
	})
}

// Negative: все ручки избранного без токена и с неверным токеном возвращают 401
func (s *TestSuite) TestFavoritesUnauthorizedNegative() {
	tokens := []struct {
		name            string
		token           string
		expectedMessage string
	}{
		{name: "без токена", token: "", expectedMessage: apierrors.MsgAuthHeaderRequired},
		{name: "неверный токен", token: invalidToken, expectedMessage: apierrors.MsgInvalidToken},
	}
	adID := utils.RandomUUID()

	for _, tc := range tokens {
		s.Run("GET /favorites "+tc.name, func() {
			base.Step("Получаем избранное: " + tc.name)
			body := favorites.GetFavorites(s.T(), tc.token, http.StatusUnauthorized)
			assertions.ErrorResponse(s.T(), body, apierrors.CodeUnauthorized, tc.expectedMessage)
			base.Check("Получили 401: " + tc.expectedMessage)
		})

		s.Run("POST /favorites "+tc.name, func() {
			base.Step("Добавляем в избранное: " + tc.name)
			body := favorites.AddToFavorites(s.T(), tc.token, adID, http.StatusUnauthorized)
			assertions.ErrorResponse(s.T(), body, apierrors.CodeUnauthorized, tc.expectedMessage)
			base.Check("Получили 401: " + tc.expectedMessage)
		})

		s.Run("DELETE /favorites/{id} "+tc.name, func() {
			base.Step("Удаляем из избранного: " + tc.name)
			body := favorites.RemoveFromFavorites(s.T(), tc.token, adID, http.StatusUnauthorized)
			assertions.ErrorResponse(s.T(), body, apierrors.CodeUnauthorized, tc.expectedMessage)
			base.Check("Получили 401: " + tc.expectedMessage)
		})
	}
}

// Negative: повторное добавление того же объявления в избранное возвращает 409
func (s *TestSuite) TestAddDuplicateFavoriteNegative() {
	t := s.T()
	ad, _ := s.createAdvertisement(t, s.seller)
	s.addToFavoritesWithCleanup(t, ad.Id)

	base.Step("Повторно добавляем объявление " + ad.Id + " в избранное")
	body := favorites.AddToFavorites(t, s.buyer.Token, ad.Id, http.StatusConflict)

	assertions.ErrorResponse(t, body, apierrors.CodeAlreadyExists, apierrors.MsgAlreadyInFavorites)
	base.Check("Получили 409: " + apierrors.MsgAlreadyInFavorites)
}

// Negative: добавление в избранное собственного объявления возвращает 403
func (s *TestSuite) TestAddOwnAdvertisementNegative() {
	t := s.T()
	ad, _ := s.createAdvertisement(t, s.buyer)

	base.Step("Добавляем в избранное своё объявление " + ad.Id)
	body := favorites.AddToFavorites(t, s.buyer.Token, ad.Id, http.StatusForbidden)

	assertions.ErrorResponse(t, body, apierrors.CodeForbidden, apierrors.MsgCannotFavoriteOwn)
	base.Check("Получили 403: " + apierrors.MsgCannotFavoriteOwn)
}

// Negative: запрос без advertisement_id или с нулевым UUID возвращает 400
func (s *TestSuite) TestAddWithoutAdvertisementIDNegative() {
	cases := []struct {
		name            string
		advertisementID string
	}{
		{name: "Пустое тело запроса", advertisementID: ""},
		{name: "Нулевой UUID", advertisementID: nilUUID},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			base.Step("Добавляем в избранное: " + tc.name)
			body := favorites.AddToFavorites(s.T(), s.buyer.Token, tc.advertisementID, http.StatusBadRequest)

			assertions.ErrorResponseContains(s.T(), body, apierrors.CodeInvalidRequest,
				apierrors.MsgFieldAdvertisementID, apierrors.MsgRequiredTag)
			base.Check("Получили 400: advertisement_id обязателен")
		})
	}
}
