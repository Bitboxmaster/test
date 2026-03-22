 Проект: Go Backend — URL Shortener с JWT Auth
  Стек: Go 1.22+, net/http, GORM, PostgreSQL, Docker
  Структура: cmd/ → internal/{auth,link,myuser} → pkg/{db,jwt,middleware,request,resp}
  ПЛАН УЛУЧШЕНИЙ (для передачи другой модели)
  ФАЗА 0 — КРИТИЧЕСКИЕ БАГИ (делать первым)

  0.1 pkg/jwt/jwt.go — баг: ошибка подписи проглатывается
  // Строка ~23-24: возвращается nil вместо err
  s, err := t.SignedString(...)
  if err != nil {
      return "", nil  // ← BUG: должно быть return "", err
  }

  0.2 pkg/middleware/auth.go — middleware IsAuthed не валидирует токен. Извлекает Bearer token, печатает в stdout, пропускает запрос дальше. Нужно:
  - Парсить и верифицировать JWT (jwt.Parse с проверкой подписи)
  - Извлекать claims и класть user data в context.Context
  - Возвращать 401 при невалидном/просроченном токене

  0.3 pkg/jwt/jwt.go — токены не имеют срока жизни. Добавить claims:
  - exp (expiration) — например 24h
  - iat (issued at)
  - sub (subject / user ID)
  - Заменить jwt.MapClaims на типизированную структуру

  0.4 internal/link/handlerLink.go — DELETE /link/{id} не защищён middleware IsAuthed. Обернуть так же, как PATCH.

  0.5 .env — секреты закоммичены в git. Действия:
  - Добавить .env в .gitignore (сейчас указан, но файл всё равно tracked)
  - git rm --cached .env
  - Ротировать JWT secret (он скомпрометирован)

  ---
  ФАЗА 1 — БЕЗОПАСНОСТЬ

  1.1 pkg/middleware/cors.go — рефлектит любой Origin без проверки:
  header.Set("Access-Control-Allow-Origin", origin) // любой origin
  → Сделать whitelist допустимых origins из конфига.

  1.2 internal/auth/service.go — нет политики паролей. Добавить валидацию минимальной длины (≥8 символов) в RegisterRequest payload через тег validate:"min=8".

  1.3 Dockerfile — копирует .env с секретами в образ. Убрать COPY .env, передавать через docker-compose environment/env_file.

  1.4 Убрать все fmt.Println() из production-кода (handler.go строки ~23, 42, 53, 56, 58; auth.go). Там печатаются токены и данные пользователей.

  ---
  ФАЗА 2 — АРХИТЕКТУРА И КАЧЕСТВО КОДА

  2.1 Порт сервера ":8081" захардкожен в cmd/main.go. Вынести в configs.Config.

  2.2 configs/config.go — хрупкое определение пути к .env:
  if strings.HasSuffix(wd, "/cmd") { envFile = "../.env" }
  → Использовать переменную окружения ENV_FILE или искать от корня проекта.

  2.3 internal/myuser/ — переименовать пакет: myuser → user, файлы mymodel.go → model.go, myrepo.go → repository.go.

  2.4 internal/myuser/mymodel.go — поле Password может сериализоваться в JSON. Добавить тег json:"-" чтобы пароль не утёк в ответах API.

  2.5 pkg/resp/resp.go — ошибка json.Encoder игнорируется (_ = json.NewEncoder(...)). Логировать ошибку.

  2.6 internal/link/model.go — генерация хеша в бесконечном цикле при коллизии. Добавить лимит попыток (например 10), после — возвращать ошибку.

  2.7 HTTP статус-коды: 400 Bad Request используется для "user not found" (должен быть 401) и для ошибок валидации (лучше 422).

  2.8 internal/auth/errors.go — текст ошибки "Wrong Cred" → "Wrong credentials" или лучше generic "Invalid email or password".

  2.9 internal/token/ — пустой пакет, удалить.

  ---
  ФАЗА 3 — ЛОГИРОВАНИЕ И OBSERVABILITY

  3.1 Заменить fmt.Println / log.Println на структурированный логгер (slog из stdlib Go 1.21+ или zerolog/zap).

  3.2 Добавить request ID middleware — генерировать UUID, класть в контекст и в заголовок ответа X-Request-ID.

  3.3 Добавить health-check endpoint GET /health — проверка соединения с БД.

  ---
  ФАЗА 4 — ТЕСТИРОВАНИЕ (сейчас 0 тестов)

  4.1 Unit-тесты для internal/auth/service.go — Login, Register, хеширование.

  4.2 Unit-тесты для pkg/jwt/jwt.go — создание и валидация токенов.

  4.3 Handler-тесты для auth и link endpoints (httptest).

  4.4 Repository-тесты с моками или test-БД.

  ---
  ФАЗА 5 — API DESIGN

  5.1 Добавить версионирование: /v1/auth/login, /v1/link.

  5.2 Добавить GET /links — список ссылок текущего пользователя (с пагинацией).

  5.3 Привязать ссылки к пользователю (сейчас Link не имеет UserID — кто угодно может менять чужие ссылки).

  5.4 Документация API (Swagger/OpenAPI).

  ---
  Приоритет выполнения

  ┌───────────┬────────┬────────────────────────────────────────────────────┐
  │ Приоритет │  Фаза  │                      Описание                      │
  ├───────────┼────────┼────────────────────────────────────────────────────┤
  │ P0        │ Фаза 0 │ Критические баги — сломанная auth, утёкшие секреты │
  ├───────────┼────────┼────────────────────────────────────────────────────┤
  │ P1        │ Фаза 1 │ Безопасность — CORS, пароли, debug-вывод           │
  ├───────────┼────────┼────────────────────────────────────────────────────┤
  │ P2        │ Фаза 2 │ Качество кода и архитектура                        │
  ├───────────┼────────┼────────────────────────────────────────────────────┤
  │ P3        │ Фаза 3 │ Логирование                                        │
  ├───────────┼────────┼────────────────────────────────────────────────────┤
  │ P4        │ Фаза 4 │ Тесты                                              │
  ├───────────┼────────┼────────────────────────────────────────────────────┤
  │ P5        │ Фаза 5 │ API дизайн                                         │
  └───────────┴────────┴────────────────────────────────────────────────────┘

  ---

   0.1 — pkg/jwt/jwt.go: нет expiration + нет валидации

  Сейчас токен содержит только email и живёт вечно. Нужно:
  - Добавить exp, iat claims
  - Добавить метод Parse() для валидации токена в middleware

  Предлагаю:

  // pkg/jwt/jwt.go
  package jwt

  import (
      "errors"
      "time"
      "github.com/golang-jwt/jwt/v5"
  )

  type JWT struct {
      Secret string
  }

  type JWTData struct {
      Email string
  }

  func NewJWT(secret string) *JWT {
      return &JWT{Secret: secret}
  }

  func (j *JWT) Create(email string) (string, error) {
      t := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
          "email": email,
          "exp":   jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
          "iat":   jwt.NewNumericDate(time.Now()),
      })
      return t.SignedString([]byte(j.Secret))
  }

  func (j *JWT) Parse(tokenString string) (*JWTData, error) {
      token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{},
   error) {
          if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
              return nil, errors.New("unexpected signing method")
          }
          return []byte(j.Secret), nil
      })
      if err != nil {
          return nil, err
      }
      claims, ok := token.Claims.(jwt.MapClaims)
      if !ok || !token.Valid {
          return nil, errors.New("invalid token")
      }
      email, _ := claims["email"].(string)
      return &JWTData{Email: email}, nil
  }

  ---
  0.2 — pkg/middleware/auth.go: middleware не валидирует токен

  Сейчас просто fmt.Println(token) и пропускает. Нужно:
  - Парсить и проверять JWT
  - Класть email в context
  - Возвращать 401 при ошибке

  Middleware должен принимать секрет — значит нужно сделать его фабрикой, а
   не простой функцией. Это потребует небольшое изменение в cmd/main.go и
  internal/link/handlerLink.go.

  Предлагаю:

  // pkg/middleware/auth.go
  package middleware

  import (
      "context"
      "backend/pkg/jwt"
      "net/http"
      "strings"
  )

  type contextKey string
  const ContextEmailKey contextKey = "email"

  func IsAuthed(jwtService *jwt.JWT) func(http.Handler) http.Handler {
      return func(next http.Handler) http.Handler {
          return http.HandlerFunc(func(w http.ResponseWriter, r
  *http.Request) {
              authHeader := r.Header.Get("Authorization")
              if !strings.HasPrefix(authHeader, "Bearer ") {
                  http.Error(w, "unauthorized", http.StatusUnauthorized)
                  return
              }
              token := strings.TrimPrefix(authHeader, "Bearer ")
              data, err := jwtService.Parse(token)
              if err != nil {
                  http.Error(w, "unauthorized", http.StatusUnauthorized)
                  return
              }
              ctx := context.WithValue(r.Context(), ContextEmailKey,
  data.Email)
              next.ServeHTTP(w, r.WithContext(ctx))
          })
      }
  }

  ---
  0.3 — internal/link/handlerLink.go: DELETE не защищён + нужен новый тип
  middleware

  Теперь IsAuthed — фабрика, принимающая *jwt.JWT. Нужно:
  - Передать *jwt.JWT в LinkHandler
  - Обернуть DELETE в IsAuthed

  // Изменения в handlerLink.go
  type LinkHandlerDeps struct {
      LinkRepository *LinkRepository
      JWTService     *jwt.JWT        // добавить
  }
  type LinkHandler struct {
      LinkRepository *LinkRepository
      JWTService     *jwt.JWT        // добавить
  }

  func NewLinkHandler(router *http.ServeMux, deps LinkHandlerDeps) {
      handler := &LinkHandler{
          LinkRepository: deps.LinkRepository,
          JWTService:     deps.JWTService,
      }
      isAuthed := middleware.IsAuthed(handler.JWTService)
      router.HandleFunc("POST /link", handler.Create())
      router.Handle("PATCH /link/{id}", isAuthed(handler.Update()))
      router.Handle("DELETE /link/{id}", isAuthed(handler.Delete()))  //
  защищён
      router.HandleFunc("GET /{hash}", handler.GoTo())
  }

  ---
  0.4 — cmd/main.go: передать JWT service + убрать debug-вывод

  // В main.go нужно:
  // 1. Создать jwtService
  // 2. Передать в LinkHandler
  // 3. Убрать fmt.Printf с конфигом и комментарий с матом

  jwtService := jwt.NewJWT(conf.Auth.Secret)

  link.NewLinkHandler(router, link.LinkHandlerDeps{
      LinkRepository: linkRepository,
      JWTService:     jwtService,
  })

  ---
  0.5 — internal/auth/handler.go: убрать debug-вывод

  Строки 42, 53, 55-56, 58 — печатают body, email, секрет в stdout.
  Удалить.

  ---
  0.6 — .env в git

  .gitignore содержит .env, но файл уже tracked. Нужно git rm --cached
  .env.

  ---
