# API-тесты для проекта https://testboard.avito.com/

## Полезные ссылки

1. [Swagger-спецификация](https://testboard.avito.com/swagger/index.html)
2. [Техническое задание](https://docs.google.com/document/d/1IZ9SxEcePoQT6lyEmukycp1qNok4HZtok73UQnPwKSA/edit?usp=sharing)
3. [Библиотека для написания API-тестов](https://github.com/steinfletcher/apitest)
4. [Мощная библиотека анализа JSON для Go](https://github.com/tidwall/gjson)

## Запуск тестов

1. Установите любое IDE для разработки: [Jetbrains GoLand](https://www.jetbrains.com/ru-ru/go/) (Платное или по студенческой лицензии), [VS Code](https://code.visualstudio.com/) (бесплатное).
2. Установите [Git](https://git-scm.com/install/) на компьютер
3. [Установите](https://go.dev/doc/install) Go версии 1.25.1
4. [Настройте](https://docs.github.com/ru/authentication/connecting-to-github-with-ssh) доступ к своему Github-аккаунту
   по SSH-ключу.
5. Склонируйте себе репозиторий: `git clone <путь к вашему репозиторию>`
6. Подтяните необходимые зависимости через команду в корне проекта:

```bash
   go mod tidy
```

7. В файле `.env.override` (создайте его в корне, если нет) выставьте правильные значения для переменных окружения:

```
TEST_LOGIN=your_login
TEST_PASSWORD=your_password
TEST_LOGIN_SECOND=second_login
TEST_PASSWORD_SECOND=second_password
```

   `TEST_LOGIN_SECOND` / `TEST_PASSWORD_SECOND` — второй аккаунт TestBoard (зарегистрируйте его на сайте, если нет).
   Он нужен тестам избранного: свое объявление в избранное добавить нельзя, поэтому объявления создает второй
   аккаунт, а в избранное их добавляет основной. Файл `.env.override` в `.gitignore`, креды в репозиторий не попадают.

8. Для запуска всех тестов достаточно выполнить команду в корне проекта:

```bash
  go test -v ./...
```

9. Отдельный пакет с тестами можно запустить командой:

```bash
  go test -v ./tests/scenarios/myAdvertisement/
```

10. Пакеты с тестами лабораторной работы:

```bash
  go test -v -count=1 ./tests/scenarios/createAdvertisement/
  go test -v -count=1 ./tests/scenarios/favorites/
```

`-count=1` отключает кеш результатов `go test`, чтобы тесты действительно ходили в API при каждом запуске.

## Структура тестов

Тесты построены по схеме Client → Manager → Scenario:

- `internal/client/http/...` — HTTP-запросы к ручкам без проверок;
- `internal/managers/...` — проверка статус-кода и разбор ответа в модели;
- `internal/assertions` — общие проверки (тело ошибки, наличие объявления в избранном);
- `internal/constants` — пути ручек, имена переменных окружения, коды и тексты ошибок API;
- `tests/scenarios/...` — сами сценарии, по одному пакету на функциональность.

| Пакет | Что проверяется |
|---|---|
| `createAdvertisement` | Создание объявления со всеми параметрами: те же данные в `GET /advertisement`, поиск по полному названию, фото в `GET /advertisements/{id}/photos`. Негатив: пустые title/description, длина title > 50 и description > 500, цена вне диапазона и не число, количество вне диапазона, 0 и 4 фото, запрос без токена и с неверным токеном |
| `favorites` | Добавление и удаление из избранного, исчезновение из избранного после удаления объявления. Негатив: несуществующий и некорректный ad_id при добавлении и удалении, 401 на всех ручках избранного, повторное добавление (409), свое объявление (403), пустой `advertisement_id` (400) |

Тесты идемпотентны: каждое объявление создается с уникальным названием `autotest-<random>` и удаляется
после теста (`t.Cleanup`), записи избранного тоже удаляются. Ответы 500 из swagger на практике не
воспроизводятся, поэтому не покрыты.

## Логирование

Для включения логирования request/response в консоль: выставьте переменную окружения `DEBUG=true` в
`.env.override`

## Запуск линтера

1. Установить приложение [golangci-lint](https://golangci-lint.run/docs/welcome/install/local/)
2. Запуск линтера (из корня репозитория):

```bash
  golangci-lint run
```