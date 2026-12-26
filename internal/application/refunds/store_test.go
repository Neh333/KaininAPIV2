package refunds

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"testing"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

type candidateConnector struct {
	query string
}

func (c *candidateConnector) Connect(context.Context) (driver.Conn, error) {
	return &candidateConn{connector: c}, nil
}
func (c *candidateConnector) Driver() driver.Driver { return candidateDriver{connector: c} }

type candidateDriver struct{ connector *candidateConnector }

func (d candidateDriver) Open(string) (driver.Conn, error) {
	return &candidateConn{connector: d.connector}, nil
}

type candidateConn struct{ connector *candidateConnector }

func (*candidateConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare")
}
func (*candidateConn) Close() error              { return nil }
func (*candidateConn) Begin() (driver.Tx, error) { return nil, errors.New("unexpected transaction") }
func (c *candidateConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	c.connector.query = query
	return &candidateRows{}, nil
}

type candidateRows struct{ done bool }

func (*candidateRows) Columns() []string {
	return []string{"RequestID", "OrderID", "RequestedCents", "RequestStatus", "OrderAmount", "PaymentID", "OrderStatus"}
}
func (*candidateRows) Close() error { return nil }
func (r *candidateRows) Next(values []driver.Value) error {
	if r.done {
		return io.EOF
	}
	copy(values, []driver.Value{int64(1), int64(12), int64(2500), "pending", float64(25), "payment", "Paid"})
	r.done = true
	return nil
}

func TestCandidateQueryMapsFieldsAndLocksRequest(t *testing.T) {
	connector := &candidateConnector{}
	pool := sql.OpenDB(connector)
	defer pool.Close()
	db, err := gorm.Open(sqlserver.New(sqlserver.Config{Conn: pool}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	result, err := candidateQuery(db, 1, true)
	if err != nil {
		t.Fatal(err)
	}
	if result.RequestID != 1 || result.OrderID != 12 || result.RequestedCents != 2500 ||
		result.OrderAmount != 25 || result.PaymentID != "payment" || result.OrderStatus != "Paid" ||
		result.RequestStatus != "pending" {
		t.Fatalf("unexpected candidate: %+v", result)
	}
	if !strings.Contains(connector.query, "WITH (UPDLOCK, HOLDLOCK)") {
		t.Fatalf("candidate query lacks locking hints: %s", connector.query)
	}
}
