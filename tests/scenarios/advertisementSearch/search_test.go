package advertisementSearch

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"api-tests-template/internal/assertions"
	"api-tests-template/internal/constants/env"
	"api-tests-template/internal/managers/advertisement"
	advModels "api-tests-template/internal/managers/advertisement/models"
	advList "api-tests-template/internal/managers/advertisements"
	"api-tests-template/internal/managers/auth"
	"api-tests-template/internal/managers/auth/models"
	"api-tests-template/internal/utils"

	base "api-tests-template/tests"
)

const (
	// titleRandomLength длина случайной части названия: подстроки из неё уникальны,
	// поэтому поиск находит только наше объявление, а не сотни чужих
	titleRandomLength = 12
	// substringLength длина подстроки, по которой ищем
	substringLength = 8
)

type TestSuite struct {
	suite.Suite
	loginData models.LoginOkResponse
	// adTitle название объявления, созданного для поиска; формат "search-<12 случайных символов>"
	adTitle string
}

func TestSuiteRun(t *testing.T) {
	suite.Run(t, &TestSuite{})
}

func (s *TestSuite) SetupSuite() {
	base.SetupSuite()
	t := s.T()

	base.Precondition("Авторизация пользователя")
	s.loginData = auth.Login(t, os.Getenv(env.Login), os.Getenv(env.Password))

	base.Precondition("Создаём объявление с уникальным названием для поиска")
	request := advModels.NewValidCreateAdvertisementRequest()
	request.Title = "search-" + utils.RandomString(titleRandomLength)
	created := advertisement.CreateAdvertisementOk(t, s.loginData.Token, request)
	s.adTitle = created.Title

	t.Cleanup(func() {
		base.Cleanup("Удаляем объявление " + created.Id)
		advertisement.DeleteAdvertisement(t, s.loginData.Token, created.Id, http.StatusNoContent)
	})
}

func (s *TestSuite) TearDownSuite() {
	base.TearDownSuite()
}

// Positive: поиск находит наше объявление по полному названию
func (s *TestSuite) TestSearchByTitle() {
	base.Step("Ищем объявление по полному названию " + s.adTitle)
	list := advList.GetAdvertisementsList(s.T(), s.loginData.Token, s.adTitle)

	s.Run("В ответе есть хотя бы одно объявление", func() {
		require.NotEmpty(s.T(), list.Items, "Поиск по полному названию ничего не вернул")
	})
	s.Run("Среди найденных есть наше объявление", func() {
		assertions.ContainsAdvertisementByTitle(s.T(), list.Items, s.adTitle)
		base.Check("Объявление найдено")
	})
}

// Positive: поиск по началу, середине, концу названия и без учёта регистра
func (s *TestSuite) TestSearchByTitle_Substring() {
	title := s.adTitle
	middle := title[len(title)-titleRandomLength+2 : len(title)-titleRandomLength+2+substringLength]

	cases := []struct {
		name   string
		search string
	}{
		{"начало", title[:len(title)-titleRandomLength+substringLength]},
		{"середина", middle},
		{"конец", title[len(title)-substringLength:]},
		{"нижний регистр", strings.ToLower(middle)},
		{"верхний регистр", strings.ToUpper(middle)},
		{"смешанный регистр", utils.MixCase(middle)},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			base.Step("Ищем объявление по подстроке " + tc.search)
			list := advList.GetAdvertisementsList(s.T(), s.loginData.Token, tc.search)
			assertions.ContainsAdvertisementByTitle(s.T(), list.Items, title)
			base.Check("Объявление найдено по подстроке " + tc.search)
		})
	}
}
