package mocks

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mailgun/mailgun-go/v5/mtypes"
)

func (ms *Server) addCredentialsRoutes(r chi.Router) {
	r.Get("/domains/{domain}/credentials", ms.listCredentials)
	r.Put("/domains/{domain}/credentials/{login}", ms.updateCredential)
	r.Delete("/domains/{domain}/credentials/{login}", ms.deleteCredential)
	r.Post("/domains/{domain}/credentials", ms.createCredential)

	ms.credentials = append(ms.credentials, mtypes.Credential{
		CreatedAt:      mtypes.RFC2822Time(time.Now()),
		Login:          "alice",
		Password:       "alices_password",
		Mailbox:        "alice@example.com",
		SizeBytes:      nil,
		IsDisabled:     true,
		DisabledReason: "abuse",
	})

	sizeBytes := "4096"
	ms.credentials = append(ms.credentials, mtypes.Credential{
		CreatedAt:  mtypes.RFC2822Time(time.Now()),
		Login:      "bob",
		Password:   "bobs_password",
		Mailbox:    "bob@example.com",
		SizeBytes:  &sizeBytes,
		IsDisabled: false,
	})
}

func (ms *Server) listCredentials(w http.ResponseWriter, r *http.Request) {
	defer ms.mutex.Unlock()
	ms.mutex.Lock()

	limit := stringToInt(r.FormValue("limit"))
	if limit == 0 {
		limit = 100
	}

	skip := stringToInt(r.FormValue("skip"))

	var results []mtypes.Credential

	if skip > 0 {
		if len(ms.credentials[skip:]) < limit {
			results = ms.credentials[skip:]
		} else {
			results = ms.credentials[skip : skip+limit-1]
		}
	} else {
		if len(ms.credentials) < limit {
			results = ms.credentials
		} else {
			results = ms.credentials[:limit-1]
		}
	}

	toJSON(w, mtypes.CredentialsListResponse{
		Items:      results,
		TotalCount: len(results),
	})
}

func (ms *Server) createCredential(w http.ResponseWriter, r *http.Request) {
	defer ms.mutex.Unlock()
	ms.mutex.Lock()

	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}

	login := r.FormValue("login")
	if login == "" {
		login = r.FormValue("mailbox")
	}
	password := r.FormValue("password")

	if len(login) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("{\"message\": \"login is required\"}"))
		return
	}

	resp := mtypes.CreateCredentialResponse{Message: "Credentials created"}
	if password == "" {
		password = randomString(16, "pw")
		note := "Store the generated password, it is not shown again"
		resp.Note = &note
		resp.Credentials = map[string]string{login: password}
	}

	if len(password) < 5 || len(password) > 32 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("{\"message\": \"password should be in range 5-32 characters\"}"))
		return
	}

	for _, existingCredential := range ms.credentials {
		if existingCredential.Login == login {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte("{\"message\": \"Created 1 credentials pair(s)\"}"))
			return
		}
	}

	ms.credentials = append(ms.credentials, mtypes.Credential{Login: login, Password: password, CreatedAt: mtypes.RFC2822Time(time.Now())})

	toJSON(w, resp)
}

func (ms *Server) deleteCredential(w http.ResponseWriter, r *http.Request) {
	defer ms.mutex.Unlock()
	ms.mutex.Lock()

	login, err := loginParam(r)
	if err != nil {
		msg := fmt.Sprintf("invalid format for parameter 'login': %s", err)
		http.Error(w, msg, http.StatusBadRequest)
		return
	}
	domain := chi.URLParam(r, "domain")

	for i, credential := range ms.credentials {
		if credential.Login != login && credential.Login != login+"@"+domain {
			continue
		}

		ms.credentials = append(ms.credentials[:i], ms.credentials[i+1:]...)
		toJSON(w, map[string]any{
			"message": "Credentials have been deleted",
			"spec":    login,
		})
		return
	}

	w.WriteHeader(http.StatusNotFound)
	toJSON(w, map[string]string{"message": "Credentials not found"})
}

func (ms *Server) updateCredential(w http.ResponseWriter, r *http.Request) {
	defer ms.mutex.Unlock()
	ms.mutex.Lock()

	domain := chi.URLParam(r, "domain")
	login, err := loginParam(r)
	if err != nil {
		msg := fmt.Sprintf("invalid format for parameter 'login': %s", err)
		http.Error(w, msg, http.StatusBadRequest)
		return
	}
	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return
	}

	password := r.FormValue("password")
	if len(password) < 5 || len(password) > 32 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("{\"message\": \"password should be in range 5-32 characters\"}"))
		return
	}

	for i, credential := range ms.credentials {
		if credential.Login == login || credential.Login == login+"@"+domain {
			ms.credentials[i].Password = password
			toJSON(w, map[string]any{
				"message": "Password changed",
			})
			return
		}

	}

	w.WriteHeader(http.StatusNotFound)
	toJSON(w, map[string]string{"message": "Credentials not found"})
}

// loginParam returns the decoded login from the request path.
// chi matches routes against RawPath when it is set, and against the already decoded Path otherwise.
func loginParam(r *http.Request) (string, error) {
	login := chi.URLParam(r, "login")
	if r.URL.RawPath == "" {
		return login, nil
	}

	return url.PathUnescape(login)
}
