package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/Mohaiminul-Ayon/AGENCY-Abroad/api/internal/tools"
)

type api struct {
	tools *tools.Service
	log   *slog.Logger
}

// call builds the tool caller from the verified JWT; UI requests act as "user".
func call(r *http.Request) tools.Call {
	return tools.Call{UserID: UserID(r.Context()), Actor: tools.ActorUser}
}

func (a *api) getProfile(w http.ResponseWriter, r *http.Request) {
	p, err := a.tools.GetProfile(r.Context(), call(r))
	if err != nil {
		a.toolError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (a *api) putProfile(w http.ResponseWriter, r *http.Request) {
	var in tools.ProfileInput
	if err := decodeStrict(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := a.tools.UpdateProfile(r.Context(), call(r), in)
	if err != nil {
		a.toolError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (a *api) putMode(w http.ResponseWriter, r *http.Request) {
	var in tools.ModeInput
	if err := decodeStrict(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := a.tools.SetMode(r.Context(), call(r), in)
	if err != nil {
		a.toolError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (a *api) listProfessors(w http.ResponseWriter, r *http.Request) {
	in := tools.ListInput{Country: r.URL.Query().Get("country")}
	if l := r.URL.Query().Get("limit"); l != "" {
		n, err := strconv.Atoi(l)
		if err != nil {
			writeError(w, http.StatusBadRequest, "limit must be a number")
			return
		}
		in.Limit = n
	}
	res, err := a.tools.ListProfessors(r.Context(), call(r), in)
	if err != nil {
		a.toolError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *api) refreshProfessors(w http.ResponseWriter, r *http.Request) {
	res, err := a.tools.FindProfessors(r.Context(), call(r))
	if err != nil {
		a.toolError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (a *api) voteProfessor(w http.ResponseWriter, r *http.Request) {
	var in tools.VoteInput
	if err := decodeStrict(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := a.tools.RateProfessor(r.Context(), call(r), chi.URLParam(r, "id"), in); err != nil {
		a.toolError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) undo(w http.ResponseWriter, r *http.Request) {
	res, err := a.tools.UndoLast(r.Context(), call(r))
	if err != nil {
		a.toolError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// toolError maps tool errors to status codes; unexpected errors are logged, not leaked.
func (a *api) toolError(w http.ResponseWriter, r *http.Request, err error) {
	var verr *tools.ValidationError
	switch {
	case errors.As(err, &verr):
		writeError(w, http.StatusBadRequest, verr.Msg)
	case errors.Is(err, tools.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, tools.ErrMatchingDisabled):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	default:
		a.log.ErrorContext(r.Context(), "tool failed", "err", err, "path", r.URL.Path)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

// decodeStrict reads exactly one JSON object with no unknown fields (rule 12).
func decodeStrict(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid JSON body: %w", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("invalid JSON body: expected a single object")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // client gone; nothing useful to do
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
