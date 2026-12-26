package bagitems

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/neh333/KaininAPIV2/internal/application/bagitems/add_bag_item"
	"github.com/neh333/KaininAPIV2/internal/application/bagitems/get_bag_items"
	"github.com/neh333/KaininAPIV2/internal/application/bagitems/remove_bag_item_by_amount"
	"github.com/neh333/KaininAPIV2/internal/model"
)

const guestID = "0f8fad5b-d9cb-469f-a165-70867728950e"

type fakeDispatcher struct {
	added  *add_bag_item.Command
	addErr error
}

func (f *fakeDispatcher) GetBagItems(context.Context, *get_bag_items.Query) (get_bag_items.Result, error) {
	return get_bag_items.Result{}, nil
}

func (f *fakeDispatcher) AddBagItem(_ context.Context, command *add_bag_item.Command) error {
	f.added = command
	return f.addErr
}

func (f *fakeDispatcher) RemoveBagItem(context.Context, *remove_bag_item_by_amount.Command) error {
	return nil
}

func add(userID int64, sessionID, body string, dispatcher *fakeDispatcher, claimed *string) int {
	controller := &Controller{
		dispatcher: dispatcher,
		identify:   func(context.Context) (int64, error) { return userID, nil },
		claim: func(_ context.Context, id string, _ int64) error {
			*claimed = id
			return nil
		},
	}
	request := httptest.NewRequest(http.MethodPost, "/api/bagitems/add", strings.NewReader(body))
	request.Header.Set(SessionHeader, sessionID)
	response := httptest.NewRecorder()
	controller.AddBagItem(response, request)
	return response.Code
}

func TestAddBagItemIdentifiesTheOwner(t *testing.T) {
	const body = `{"productVariantId":34,"quantity":2}`
	tests := []struct {
		name      string
		userID    int64
		sessionID string
		body      string
		status    int
		owner     model.BagOwner
		claimed   string
	}{
		{name: "guest", sessionID: guestID, body: body, status: http.StatusNoContent, owner: model.BagOwner{SessionID: guestID}},
		{name: "guest without a session ID", body: body, status: http.StatusBadRequest},
		{name: "guessable session ID", sessionID: "1", body: body, status: http.StatusBadRequest},
		{name: "user takes over guest bag", userID: 7, sessionID: guestID, body: body, status: http.StatusNoContent, owner: model.BagOwner{UserID: 7}, claimed: guestID},
		{name: "user ID in body", sessionID: guestID, body: `{"userId":7,"productVariantId":34,"quantity":2}`, status: http.StatusBadRequest},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dispatcher, claimed := &fakeDispatcher{}, ""
			status := add(test.userID, test.sessionID, test.body, dispatcher, &claimed)
			if status != test.status || claimed != test.claimed {
				t.Fatalf("status = %d, claimed = %q", status, claimed)
			}
			if dispatcher.added != nil && dispatcher.added.Owner != test.owner {
				t.Fatalf("owner = %+v, want %+v", dispatcher.added.Owner, test.owner)
			}
		})
	}
}

func TestAddBagItemReportsStockLimit(t *testing.T) {
	dispatcher, claimed := &fakeDispatcher{addErr: &add_bag_item.StockError{Sellable: 1}}, ""
	if status := add(0, guestID, `{"productVariantId":34,"quantity":2}`, dispatcher, &claimed); status != http.StatusConflict {
		t.Fatalf("status = %d, want %d", status, http.StatusConflict)
	}
}
