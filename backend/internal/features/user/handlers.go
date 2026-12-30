package user

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/riochat/riochat/backend/internal/platform/httpx"
	"github.com/riochat/riochat/backend/internal/platform/middleware"
)

type settingsResponse struct {
	Settings map[string]string `json:"settings"`
}

type patchSettingsRequest struct {
	Settings settingsPatch `json:"settings" binding:"required"`
}

// settingsPatch is a string map whose type errors name the offending key on
// every Go version. Before Go 1.27, encoding/json only names the map itself.
type settingsPatch map[string]string

func (p *settingsPatch) UnmarshalJSON(raw []byte) error {
	var m map[string]string
	err := json.Unmarshal(raw, &m)
	if err == nil {
		*p = m
		return nil
	}
	var typeErr *json.UnmarshalTypeError
	if !errors.As(err, &typeErr) {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, tokErr := dec.Token(); tokErr != nil || tok != json.Delim('{') {
		return &httpx.BodyTypeError{Field: "settings", Err: typeErr}
	}
	// Walk the entries in document order to find the first bad value.
	for dec.More() {
		key, tokErr := dec.Token()
		if tokErr != nil {
			return err
		}
		var value json.RawMessage
		if dec.Decode(&value) != nil {
			return err
		}
		var str string
		if errors.As(json.Unmarshal(value, &str), &typeErr) {
			name, _ := key.(string)
			return &httpx.BodyTypeError{Field: "settings." + name, Err: typeErr}
		}
	}
	return err
}

func getSettingsHandler(store *SettingsStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		all, err := store.All(c.Request.Context(), middleware.MustPrincipal(c).UserID)
		if err != nil {
			httpx.Fail(c, http.StatusInternalServerError, err)
			return
		}
		httpx.OK(c, settingsResponse{Settings: all})
	}
}

func patchSettingsHandler(store *SettingsStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req patchSettingsRequest
		if !httpx.BindJSON(c, &req) {
			return
		}
		all, err := store.Patch(c.Request.Context(), middleware.MustPrincipal(c).UserID, req.Settings)
		if err != nil {
			httpx.FailErr(c, err)
			return
		}
		httpx.OK(c, settingsResponse{Settings: all})
	}
}
