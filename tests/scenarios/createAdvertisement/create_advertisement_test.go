package createAdvertisement

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/tidwall/gjson"

	"api-tests-template/internal/assertions"
	"api-tests-template/internal/constants/apierrors"
	"api-tests-template/internal/constants/env"
	"api-tests-template/internal/managers/advertisement"
	advModels "api-tests-template/internal/managers/advertisement/models"
	advList "api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/auth"
	authModels "api-tests-template/internal/managers/auth/models"

	base "api-tests-template/tests"
)

const (
	maxTitleLength       = 50
	maxDescriptionLength = 500
	maxPhotosCount       = 3
	invalidToken         = "incorrect_token"
)

type TestSuite struct {
	suite.Suite
	loginData authModels.LoginOkResponse
}

func TestSuiteRun(t *testing.T) {
	suite.Run(t, &TestSuite{})
}

func (s *TestSuite) SetupSuite() {
	base.SetupSuite()

	base.Precondition("Авторизация пользователя с кредами из переменных окружения")
	s.loginData = auth.Login(s.T(), os.Getenv(env.Login), os.Getenv(env.Password))
}

func (s *TestSuite) TearDownSuite() {
	base.TearDownSuite()
}

// deleteIfCreated удаляет объявление после теста, если сервер всё-таки его создал
func (s *TestSuite) deleteIfCreated(t *testing.T, body string) {
	id := gjson.Get(body, "id").String()
	if id == "" {
		return
	}
	base.Cleanup("Сервер создал объявление " + id + ", удаляем его")
	advertisement.DeleteAdvertisement(t, s.loginData.Token, id, http.StatusNoContent)
}

// Positive: создание объявления со всеми параметрами, проверка через GET по id, поиск и список фотографий
func (s *TestSuite) TestCreateAdvertisementWithAllParamsPositive() {
	t := s.T()
	request := advModels.NewValidCreateAdvertisementRequest()

	base.Step("Создаём объявление со всеми параметрами: " + request.Title)
	created := advertisement.CreateAdvertisementOk(t, s.loginData.Token, request)
	t.Cleanup(func() {
		base.Cleanup("Удаляем созданное объявление " + created.Id)
		advertisement.DeleteAdvertisement(t, s.loginData.Token, created.Id, http.StatusNoContent)
	})

	s.Run("Ответ на создание содержит переданные параметры", func() {
		require.NotEmpty(s.T(), created.Id, "id объявления пустой")
		require.Equal(s.T(), s.loginData.User.Id, created.UserId, "user_id не совпадает с автором")
		require.Equal(s.T(), request.Title, created.Title, "Название не совпадает")
		require.Equal(s.T(), advModels.ValidDescription, created.Description, "Описание не совпадает")
		require.Equal(s.T(), advModels.ValidPrice, created.Price, "Цена не совпадает")
		require.Equal(s.T(), advModels.ValidQuantity, created.Quantity, "Количество не совпадает")
		require.Len(s.T(), created.Photos, advModels.ValidPhotosCount, "Неверное количество фотографий")
		base.Check("Ответ на создание совпадает с запросом")
	})

	s.Run("GET /advertisement возвращает те же параметры", func() {
		base.Step("Получаем объявление по id " + created.Id)
		fetched := advertisement.GetAdvertisementOk(s.T(), created.Id)

		require.Equal(s.T(), created.Id, fetched.Id, "id не совпадает")
		require.Equal(s.T(), s.loginData.User.Id, fetched.UserId, "user_id не совпадает")
		require.Equal(s.T(), request.Title, fetched.Title, "Название не совпадает")
		require.Equal(s.T(), advModels.ValidDescription, fetched.Description, "Описание не совпадает")
		require.Equal(s.T(), advModels.ValidPrice, fetched.Price, "Цена не совпадает")
		require.Equal(s.T(), advModels.ValidQuantity, fetched.Quantity, "Количество не совпадает")
		require.Len(s.T(), fetched.Photos, advModels.ValidPhotosCount, "Неверное количество фотографий")
		require.Equal(s.T(), created.Photos[0].Id, fetched.Photos[0].Id, "id фотографии не совпадает")
		base.Check("Объявление из GET /advertisement совпадает с созданным")
	})

	s.Run("Объявление находится поиском по полному названию", func() {
		base.Step("Ищем объявление через GET /advertisements?search=" + request.Title)
		list := advList.GetAdvertisementsList(s.T(), s.loginData.Token, request.Title)

		require.NotEmpty(s.T(), list.Items, "Поиск по полному названию ничего не вернул")
		assertions.ContainsAdvertisementByTitle(s.T(), list.Items, request.Title)
		base.Check("Объявление найдено поиском")
	})

	s.Run("Фотография доступна через GET /advertisements/{id}/photos", func() {
		base.Step("Получаем фотографии объявления " + created.Id)
		photos := advertisement.GetAdvertisementPhotosOk(s.T(), s.loginData.Token, created.Id)

		require.Len(s.T(), photos, advModels.ValidPhotosCount, "Неверное количество фотографий")
		require.Equal(s.T(), created.Photos[0].Id, photos[0].Id, "id фотографии не совпадает")
		require.NotEmpty(s.T(), photos[0].Url, "У фотографии пустой url")
		base.Check("Фотография загружена и доступна")
	})
}

// Negative: создание объявления без обязательных параметров или с некорректными значениями
func (s *TestSuite) TestCreateAdvertisementInvalidParamsNegative() {
	cases := []struct {
		name            string
		modify          func(request *advModels.CreateAdvertisementRequest)
		expectedMessage string
	}{
		{
			name:            "Пустое название",
			modify:          func(r *advModels.CreateAdvertisementRequest) { r.Title = "" },
			expectedMessage: apierrors.MsgTitleRequired,
		},
		{
			name:            "Пустое описание",
			modify:          func(r *advModels.CreateAdvertisementRequest) { r.Description = "" },
			expectedMessage: apierrors.MsgDescriptionRequired,
		},
		{
			name:            "Название длиннее 50 символов",
			modify:          func(r *advModels.CreateAdvertisementRequest) { r.Title = strings.Repeat("Q", maxTitleLength+1) },
			expectedMessage: fmt.Sprintf(apierrors.MsgTitleTooLongFormat, maxTitleLength+1),
		},
		{
			name: "Описание длиннее 500 символов",
			modify: func(r *advModels.CreateAdvertisementRequest) {
				r.Description = strings.Repeat("d", maxDescriptionLength+1)
			},
			expectedMessage: apierrors.MsgDescriptionLength,
		},
		{
			name:            "Отрицательная цена",
			modify:          func(r *advModels.CreateAdvertisementRequest) { r.Price = "-100" },
			expectedMessage: apierrors.MsgPriceOutOfRange,
		},
		{
			name:            "Цена больше 1 000 000",
			modify:          func(r *advModels.CreateAdvertisementRequest) { r.Price = "1000001" },
			expectedMessage: apierrors.MsgPriceOutOfRange,
		},
		{
			name:            "Цена не число",
			modify:          func(r *advModels.CreateAdvertisementRequest) { r.Price = "abc" },
			expectedMessage: fmt.Sprintf(apierrors.MsgPriceNotNumberFormat, "abc"),
		},
		{
			name:            "Отрицательное количество",
			modify:          func(r *advModels.CreateAdvertisementRequest) { r.Quantity = "-1" },
			expectedMessage: apierrors.MsgQuantityOutOfRange,
		},
		{
			name:            "Количество больше 100",
			modify:          func(r *advModels.CreateAdvertisementRequest) { r.Quantity = "101" },
			expectedMessage: apierrors.MsgQuantityOutOfRange,
		},
		{
			name:            "Без фотографий",
			modify:          func(r *advModels.CreateAdvertisementRequest) { r.PhotosCount = 0 },
			expectedMessage: apierrors.MsgPhotoRequired,
		},
		{
			name:            "Больше 3 фотографий",
			modify:          func(r *advModels.CreateAdvertisementRequest) { r.PhotosCount = maxPhotosCount + 1 },
			expectedMessage: apierrors.MsgTooManyPhotos,
		},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			t := s.T()
			request := advModels.NewValidCreateAdvertisementRequest()
			tc.modify(&request)

			base.Step("Создаём объявление с некорректными данными: " + tc.name)
			body := advertisement.CreateAdvertisement(t, s.loginData.Token, request, http.StatusBadRequest)
			t.Cleanup(func() { s.deleteIfCreated(t, body) })

			assertions.ErrorResponse(t, body, apierrors.CodeInvalidRequest, tc.expectedMessage)
			base.Check("Получили 400: " + tc.expectedMessage)
		})
	}
}

// Negative: создание объявления без токена и с неверным токеном
func (s *TestSuite) TestCreateAdvertisementUnauthorizedNegative() {
	cases := []struct {
		name            string
		token           string
		expectedMessage string
	}{
		{name: "Без токена", token: "", expectedMessage: apierrors.MsgAuthHeaderRequired},
		{name: "Неверный токен", token: invalidToken, expectedMessage: apierrors.MsgInvalidToken},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			base.Step("Создаём объявление с валидными данными: " + tc.name)
			body := advertisement.CreateAdvertisement(s.T(), tc.token, advModels.NewValidCreateAdvertisementRequest(), http.StatusUnauthorized)

			assertions.ErrorResponse(s.T(), body, apierrors.CodeUnauthorized, tc.expectedMessage)
			base.Check("Получили 401: " + tc.expectedMessage)
		})
	}
}
