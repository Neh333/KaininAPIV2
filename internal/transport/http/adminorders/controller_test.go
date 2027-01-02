package adminorders

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/supertokens/supertokens-golang/recipe/session/sessmodels"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

func TestAdminOrdersRequiresAuthentication(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/admin/orders", nil))
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestList(t *testing.T) {
	called := 0
	controller := Controller{list: func(_ context.Context, offset int) (page, error) {
		called++
		if offset != 25 {
			t.Fatalf("got offset %d, want 25", offset)
		}
		return page{Orders: []Order{{OrderID: 42, Items: []Item{{Quantity: 2}}}}, HasMore: true}, nil
	}}
	response := httptest.NewRecorder()
	controller.List(response, httptest.NewRequest(http.MethodGet, "/api/admin/orders?offset=25", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"orderId":42`) || !strings.Contains(response.Body.String(), `"hasMore":true`) {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("order data must not be cached")
	}
	if called != 1 {
		t.Fatalf("list called %d times", called)
	}
}

func TestListRejectsInvalidOffset(t *testing.T) {
	controller := Controller{list: func(context.Context, int) (page, error) {
		t.Fatal("list must not be called for invalid offset")
		return page{}, nil
	}}
	for _, offset := range []string{"-1", "invalid"} {
		response := httptest.NewRecorder()
		controller.List(response, httptest.NewRequest(http.MethodGet, "/api/admin/orders?offset="+offset, nil))
		if response.Code != http.StatusBadRequest {
			t.Errorf("offset %q: got status %d, want %d", offset, response.Code, http.StatusBadRequest)
		}
	}
}

func TestListReportsDatabaseErrors(t *testing.T) {
	controller := Controller{list: func(context.Context, int) (page, error) {
		return page{}, errors.New("database unavailable")
	}}
	response := httptest.NewRecorder()
	controller.List(response, httptest.NewRequest(http.MethodGet, "/api/admin/orders", nil))
	if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "database unavailable") {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
}

func TestAdminOrdersAccessByRole(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, testDB(t))
	for userID, want := range map[string]int{
		"customer":    http.StatusForbidden,
		"admin":       http.StatusOK,
		"fulfillment": http.StatusOK,
	} {
		request := httptest.NewRequest(http.MethodGet, "/api/admin/orders", nil)
		request = request.WithContext(context.WithValue(request.Context(), sessmodels.SessionContext, &sessmodels.TypeSessionContainer{
			GetUserID: func() string { return userID },
		}))
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != want {
			t.Errorf("%s: got status %d, want %d", userID, response.Code, want)
		}
	}
}

func TestListOrdersGroupsItemsAndPaginates(t *testing.T) {
	result, err := listOrders(context.Background(), testDB(t), 0)
	if err != nil {
		t.Fatal(err)
	}
	if !result.HasMore || len(result.Orders) != pageSize {
		t.Fatalf("got %d orders, hasMore=%v", len(result.Orders), result.HasMore)
	}
	order := result.Orders[0]
	if order.OrderID != 26 || order.PaymentID != "payment" || order.ShipmentID != "shipment" ||
		len(order.Items) != 1 || order.Items[0].Quantity != 2 || order.Items[0].ProductName != "Item" {
		t.Fatalf("unexpected order: %+v", order)
	}
	if len(result.Orders[1].Items) != 0 {
		t.Fatal("items were assigned to the wrong order")
	}
}

type testConnector struct{}
type testDriver struct{}
type testConn struct{}

func (testConnector) Connect(context.Context) (driver.Conn, error) { return testConn{}, nil }
func (testConnector) Driver() driver.Driver                        { return testDriver{} }
func (testDriver) Open(string) (driver.Conn, error)                { return testConn{}, nil }
func (testConn) Prepare(string) (driver.Stmt, error)               { return nil, errors.New("unexpected prepare") }
func (testConn) Close() error                                      { return nil }
func (testConn) Begin() (driver.Tx, error)                         { return nil, errors.New("unexpected transaction") }

func (testConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	switch {
	case strings.Contains(strings.ToLower(query), `"users"`):
		roles := map[any]model.UserRole{"customer": model.UserRoleCustomer, "admin": model.UserRoleAdmin, "fulfillment": model.UserRoleFulfillment}
		return &testRows{columns: []string{"UserID", "RoleID"}, values: [][]driver.Value{{int64(1), int64(roles[args[0].Value])}}}, nil
	case strings.Contains(query, "Orders AS o"):
		values := make([][]driver.Value, 0, pageSize+1)
		for i := pageSize + 1; i > 0; i-- {
			values = append(values, []driver.Value{int64(i), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), "Paid", 25.0, "payment", "shipment"})
		}
		return &testRows{columns: []string{"OrderID", "OrderDate", "Status", "Amount", "PaymentID", "ShipmentID"}, values: values}, nil
	case strings.Contains(query, "OrderItems AS i"):
		return &testRows{columns: []string{"OrderID", "ProductVariantID", "ProductName", "SKU", "Quantity", "UnitPrice"}, values: [][]driver.Value{{int64(26), int64(3), "Item", "SKU", int64(2), 10.0}}}, nil
	default:
		return nil, errors.New("unexpected query: " + query)
	}
}

type testRows struct {
	columns []string
	values  [][]driver.Value
}

func (r *testRows) Columns() []string { return r.columns }
func (r *testRows) Close() error      { return nil }
func (r *testRows) Next(values []driver.Value) error {
	if len(r.values) == 0 {
		return io.EOF
	}
	copy(values, r.values[0])
	r.values = r.values[1:]
	return nil
}

func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	pool := sql.OpenDB(testConnector{})
	t.Cleanup(func() { _ = pool.Close() })
	db, err := gorm.Open(sqlserver.New(sqlserver.Config{Conn: pool}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return db
}
