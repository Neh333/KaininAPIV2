package refundrequests

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"testing"

	mssql "github.com/microsoft/go-mssqldb"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

type storeConnector struct {
	status    string
	duplicate bool
	inserts   int
	closeSQL  string
	closeArgs []driver.NamedValue
}

func (c *storeConnector) Connect(context.Context) (driver.Conn, error) { return &storeConn{c}, nil }
func (c *storeConnector) Driver() driver.Driver                        { return storeDriver{c} }

type storeDriver struct{ connector *storeConnector }

func (d storeDriver) Open(string) (driver.Conn, error) { return &storeConn{d.connector}, nil }

type storeConn struct{ connector *storeConnector }

func (*storeConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unexpected prepare") }
func (*storeConn) Close() error                        { return nil }
func (*storeConn) Begin() (driver.Tx, error)           { return nil, errors.New("unexpected transaction") }
func (c *storeConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.connector.closeSQL = query
	c.connector.closeArgs = args
	return driver.RowsAffected(1), nil
}
func (c *storeConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	switch {
	case strings.Contains(query, `"orders"`):
		rows := &storeRows{columns: []string{"OrderID", "CustomerID", "OrderStatusID", "Amount"}}
		if len(args) >= 2 && args[0].Value == int64(12) && args[1].Value == int64(7) {
			rows.values = [][]driver.Value{{int64(12), int64(7), int64(2), float64(25)}}
		}

		return rows, nil
	case strings.Contains(query, `"OrderStatus"`):
		return &storeRows{columns: []string{"OrderStatusID", "OrderStatusName"}, values: [][]driver.Value{{int64(2), c.connector.status}}}, nil
	case strings.Contains(query, `"users"`):
		return &storeRows{columns: []string{"UserID", "RoleID", "supertokens_user_id"}, values: [][]driver.Value{{int64(7), int64(1), "shopper"}}}, nil
	case strings.Contains(query, `INSERT INTO "RefundRequests"`):
		c.connector.inserts++
		if c.connector.duplicate {
			return nil, mssql.Error{Number: 2601}
		}
		return &storeRows{columns: []string{"RequestID"}, values: [][]driver.Value{{int64(8)}}}, nil
	default:
		return nil, errors.New("unexpected query: " + query)
	}
}

func TestCloseRecordsAdministrator(t *testing.T) {
	connector := &storeConnector{}
	pool := sql.OpenDB(connector)
	defer pool.Close()
	db, err := gorm.Open(sqlserver.New(sqlserver.Config{Conn: pool}), &gorm.Config{SkipDefaultTransaction: true})
	if err != nil {
		t.Fatal(err)
	}
	closed, err := (dbStore{db: db}).close(context.Background(), 12, 99)
	if err != nil || !closed || !strings.Contains(connector.closeSQL, "ClosedBy") ||
		!strings.Contains(connector.closeSQL, "ClosedAt") {
		t.Fatalf("close=%v err=%v sql=%q args=%v", closed, err, connector.closeSQL, connector.closeArgs)
	}
	foundAdmin := false
	foundPending := false
	for _, arg := range connector.closeArgs {
		if arg.Value == int64(99) {
			foundAdmin = true
		}
		if arg.Value == "pending" {
			foundPending = true
		}
	}
	if !foundAdmin || !foundPending {
		t.Fatalf("administrator ID or pending condition missing from update: %v", connector.closeArgs)
	}
}

type storeRows struct {
	columns []string
	values  [][]driver.Value
}

func (r *storeRows) Columns() []string { return r.columns }
func (*storeRows) Close() error        { return nil }
func (r *storeRows) Next(dest []driver.Value) error {
	if len(r.values) == 0 {
		return io.EOF
	}
	copy(dest, r.values[0])
	r.values = r.values[1:]
	return nil
}

func TestStoreChecksOwnershipStatusAmountAndDuplicates(t *testing.T) {
	for _, tt := range []struct {
		name      string
		userID    int64
		cents     int64
		status    string
		duplicate bool
		wantErr   error
		inserts   int
	}{
		{name: "owner", userID: 7, cents: 1000, status: "Paid", inserts: 1},
		{name: "different user", userID: 8, cents: 1000, status: "Paid", wantErr: errNotFound},
		{name: "unpaid", userID: 7, cents: 1000, status: "Pending", wantErr: errNotPaid},
		{name: "amount too high", userID: 7, cents: 2501, status: "Paid", wantErr: errAmount},
		{name: "duplicate", userID: 7, cents: 1000, status: "Paid", duplicate: true, wantErr: errPending, inserts: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			connector := &storeConnector{status: tt.status, duplicate: tt.duplicate}
			pool := sql.OpenDB(connector)
			defer pool.Close()
			db, err := gorm.Open(sqlserver.New(sqlserver.Config{Conn: pool}), &gorm.Config{SkipDefaultTransaction: true})
			if err != nil {
				t.Fatal(err)
			}
			request, err := (dbStore{db: db}).create(context.Background(), tt.userID, 12, tt.cents, "reason")
			if !errors.Is(err, tt.wantErr) || connector.inserts != tt.inserts {
				t.Fatalf("got error %v and %d inserts", err, connector.inserts)
			}
			if err == nil && (request.RequestID != 8 || request.CustomerID != 7 || request.Status != "pending") {
				t.Fatalf("unexpected request: %+v", request)
			}
		})
	}
}
