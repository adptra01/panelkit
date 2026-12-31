package panelkit

import (
	"net/http"
	"net/http/httptest"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
)

// registerTestUser supplies the auth guard required by Register's protected
// route group without needing a users table or database connection.
type registerTestUser struct {
	ID int64
}

func (registerTestUser) AuthIdentifier() string    { return "1" }
func (registerTestUser) AuthPassword() string      { return "" }
func (registerTestUser) AuthRememberToken() string { return "" }

func TestCodegenEnabledMatrix(t *testing.T) {
	cases := []struct {
		name string
		cfg  *config.Config
		want bool
	}{
		{name: "nil config", cfg: nil, want: false},
		{name: "zero config", cfg: &config.Config{}, want: false},
		{name: "local", cfg: &config.Config{App: config.App{Env: config.Local}}, want: true},
		{name: "dev", cfg: &config.Config{App: config.App{Env: "dev"}}, want: true},
		{name: "demo", cfg: &config.Config{App: config.App{Env: "demo"}}, want: true},
		{name: "uppercase local", cfg: &config.Config{App: config.App{Env: "LOCAL"}}, want: true},
		{name: "testing", cfg: &config.Config{App: config.App{Env: config.Testing}}, want: false},
		{name: "staging", cfg: &config.Config{App: config.App{Env: config.Staging}}, want: false},
		{name: "production", cfg: &config.Config{App: config.App{Env: config.Production}}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CodegenEnabled(tc.cfg); got != tc.want {
				t.Fatalf("CodegenEnabled(%v) = %v, want %v", tc.cfg, got, tc.want)
			}
		})
	}
}

func TestPackageRegisterWithNilApp(t *testing.T) {
	res := NewResource[articleModel]("articles", "articles").Build()
	if err := New(res).Register(nil); err != nil {
		t.Fatalf("Register(nil) on valid resources: %v", err)
	}
	if err := New(nil).Register(nil); err == nil {
		t.Fatal("expected Register(nil) to reject a nil resource")
	}

	first := NewResource[articleModel]("shared", "articles").Build()
	second := NewResource[categoryModel]("shared", "categories").Build()
	if err := New(first, second).Register(nil); err == nil {
		t.Fatal("expected Register(nil) to reject duplicate resource names")
	}
}

func TestPackageRegisterMountsRoutesWithoutDatabase(t *testing.T) {
	cases := []struct {
		env       string
		codegen   int
		protected int
	}{
		{env: "production", codegen: http.StatusNotFound, protected: http.StatusUnauthorized},
		{env: "local", codegen: http.StatusOK, protected: http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.env, func(t *testing.T) {
			pkg := New(NewResource[articleModel]("articles", "articles").Build())
			app, err := laravel.New(laravel.Options{
				Env: config.NewEnv(map[string]string{
					"APP_ENV":              tc.env,
					"APP_KEY":              "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
					"APP_URL":              "http://localhost",
					"BCRYPT_ROUNDS":        "4",
					"BROADCAST_CONNECTION": "discard",
					"CACHE_STORE":          "memory",
					"FEATURE_STORE":        "memory",
					"QUEUE_CONNECTION":     "sync",
					"SESSION_DRIVER":       "memory",
				}),
				Packages: []laravel.Package{pkg},
				Middleware: func(m *laravel.Middleware, _ *config.Config) {
					m.Web.Append(auth.Session[registerTestUser]{})
				},
			})
			if err != nil {
				t.Fatalf("laravel.New: %v", err)
			}
			t.Cleanup(func() { _ = app.Close() })

			rec := httptest.NewRecorder()
			app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost/panelkit/codegen", nil))
			if rec.Code != tc.codegen {
				t.Fatalf("GET /panelkit/codegen = %d, want %d (body %q)", rec.Code, tc.codegen, rec.Body.String())
			}
			if tc.codegen == http.StatusOK && rec.Body.String() != `{"status":"available"}` {
				t.Fatalf("codegen body = %q", rec.Body.String())
			}

			rec = httptest.NewRecorder()
			app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost/panelkit/articles", nil))
			if rec.Code != tc.protected {
				t.Fatalf("GET /panelkit/articles = %d, want %d (body %q)", rec.Code, tc.protected, rec.Body.String())
			}
		})
	}
}
