package mocks

import (
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/mailgun/mailgun-go/v5/mtypes"
)

func (ms *Server) addSubaccountRoutes(r chi.Router) {
	ms.subaccountList = append(ms.subaccountList, mtypes.Subaccount{
		ID:     "enabled.subaccount",
		Name:   "mailgun.test",
		Status: mtypes.SubaccountStatusOpen,
	}, mtypes.Subaccount{
		ID:     "disabled.subaccount",
		Name:   "mailgun.test",
		Status: mtypes.SubaccountStatusDisabled,
	})

	r.Get("/accounts/subaccounts", ms.listSubaccounts)
	r.Post("/accounts/subaccounts", ms.createSubaccount)

	r.Get("/accounts/subaccounts/{subaccountID}", ms.getSubaccount)
	r.Post("/accounts/subaccounts/{subaccountID}/enable", ms.enableSubaccount)
	r.Post("/accounts/subaccounts/{subaccountID}/disable", ms.disableSubaccount)
}

func (ms *Server) listSubaccounts(w http.ResponseWriter, r *http.Request) {
	defer ms.mutex.Unlock()
	ms.mutex.Lock()

	var list mtypes.ListSubaccountsResponse
	for _, subaccount := range ms.subaccountList {
		if enabled := r.FormValue("enabled"); enabled != "" && (enabled == "true") == (subaccount.Status == mtypes.SubaccountStatusDisabled) {
			continue
		}
		list.Items = append(list.Items, subaccount)
	}

	byName := func(a, b mtypes.Subaccount) int { return strings.Compare(a.Name, b.Name) }
	switch r.FormValue("sort") {
	case "asc":
		slices.SortStableFunc(list.Items, byName)
	case "desc":
		slices.SortStableFunc(list.Items, func(a, b mtypes.Subaccount) int { return byName(b, a) })
	}

	skip := stringToInt(r.FormValue("skip"))
	limit := stringToInt(r.FormValue("limit"))
	if limit == 0 {
		limit = 100
	}

	if skip > len(list.Items) {
		skip = len(list.Items)
	}

	end := limit + skip
	if end > len(list.Items) {
		end = len(list.Items)
	}

	// If we are at the end of the list
	if skip == end {
		toJSON(w, mtypes.ListSubaccountsResponse{
			Total: len(list.Items),
			Items: []mtypes.Subaccount{},
		})
		return
	}

	toJSON(w, mtypes.ListSubaccountsResponse{
		Total: len(list.Items),
		Items: list.Items[skip:end],
	})
}

func (ms *Server) getSubaccount(w http.ResponseWriter, r *http.Request) {
	defer ms.mutex.Unlock()
	ms.mutex.Lock()

	for _, s := range ms.subaccountList {
		if s.ID == chi.URLParam(r, "subaccountID") {
			toJSON(w, mtypes.SubaccountResponse{Item: s})
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
	toJSON(w, okResp{Message: "Not Found"})
}

func (ms *Server) createSubaccount(w http.ResponseWriter, r *http.Request) {
	defer ms.mutex.Unlock()
	ms.mutex.Lock()

	subaccount := mtypes.Subaccount{
		ID:     "test",
		Name:   r.FormValue("name"),
		Status: mtypes.SubaccountStatusOpen,
	}
	ms.subaccountList = append(ms.subaccountList, subaccount)
	toJSON(w, mtypes.SubaccountResponse{Item: subaccount})
}

func (ms *Server) enableSubaccount(w http.ResponseWriter, r *http.Request) {
	defer ms.mutex.Unlock()
	ms.mutex.Lock()

	for i, subaccount := range ms.subaccountList {
		if subaccount.ID == chi.URLParam(r, "subaccountID") && subaccount.Status == mtypes.SubaccountStatusDisabled {
			ms.subaccountList[i].Status = mtypes.SubaccountStatusOpen
			toJSON(w, mtypes.SubaccountResponse{Item: ms.subaccountList[i]})
			return
		}
		if subaccount.ID == chi.URLParam(r, "subaccountID") && subaccount.Status == mtypes.SubaccountStatusOpen {
			toJSON(w, okResp{Message: "subaccount is already enabled"})
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
	toJSON(w, okResp{Message: "Not Found"})
}

func (ms *Server) disableSubaccount(w http.ResponseWriter, r *http.Request) {
	defer ms.mutex.Unlock()
	ms.mutex.Lock()

	for i, subaccount := range ms.subaccountList {
		if subaccount.ID == chi.URLParam(r, "subaccountID") && subaccount.Status == mtypes.SubaccountStatusOpen {
			ms.subaccountList[i].Status = mtypes.SubaccountStatusDisabled
			toJSON(w, mtypes.SubaccountResponse{Item: ms.subaccountList[i]})
			return
		}
		if subaccount.ID == chi.URLParam(r, "subaccountID") && subaccount.Status == mtypes.SubaccountStatusDisabled {
			w.WriteHeader(http.StatusBadRequest)
			toJSON(w, okResp{Message: "subaccount is already disabled"})
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
	toJSON(w, okResp{Message: "Not Found"})
}
