package create_checkout

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

type attemptConnector struct {
	found      bool
	queries    []string
	executions []string
	failAt     int
	committed  bool
	rolledBack bool
}

func (c *attemptConnector) Connect(context.Context) (driver.Conn, error) {
	return &attemptConn{connector: c}, nil
}
func (c *attemptConnector) Driver() driver.Driver { return attemptDriver{connector: c} }

type attemptDriver struct{ connector *attemptConnector }

func (d attemptDriver) Open(string) (driver.Conn, error) {
	return &attemptConn{connector: d.connector}, nil
}

type attemptConn struct{ connector *attemptConnector }

func (*attemptConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare")
}
func (*attemptConn) Close() error                                                   { return nil }
func (c *attemptConn) Begin() (driver.Tx, error)                                    { return &attemptTx{connector: c.connector}, nil }
func (c *attemptConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) { return c.Begin() }
func (c *attemptConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	c.connector.queries = append(c.connector.queries, query)
	return &attemptRows{found: c.connector.found}, nil
}
func (c *attemptConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.connector.executions = append(c.connector.executions, query)
	if c.connector.failAt == len(c.connector.executions) {
		return nil, errors.New("database failure")
	}
	return driver.RowsAffected(1), nil
}

type attemptTx struct{ connector *attemptConnector }

func (t *attemptTx) Commit() error   { t.connector.committed = true; return nil }
func (t *attemptTx) Rollback() error { t.connector.rolledBack = true; return nil }

type attemptRows struct{ found bool }

func (*attemptRows) Columns() []string { return []string{"AttemptID"} }
func (*attemptRows) Close() error      { return nil }
func (r *attemptRows) Next(values []driver.Value) error {
	if !r.found {
		return io.EOF
	}
	r.found = false
	values[0] = int64(9)
	return nil
}

func attemptTestDB(t *testing.T, connector *attemptConnector) *gorm.DB {
	t.Helper()
	pool := sql.OpenDB(connector)
	t.Cleanup(func() { _ = pool.Close() })
	db, err := gorm.Open(sqlserver.New(sqlserver.Config{Conn: pool}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestCheckAttemptsBlocksExistingKeyOrActiveCustomer(t *testing.T) {
	for _, found := range []bool{false, true} {
		connector := &attemptConnector{found: found}
		err := checkAttempts(context.Background(), attemptTestDB(t, connector), 7, "key")
		if errors.Is(err, errExistingAttempt) != found {
			t.Fatalf("found=%v: error=%v", found, err)
		}
		query := strings.Join(connector.queries, " ")
		if !strings.Contains(query, "CustomerID") || !strings.Contains(query, "IdempotencyKey") ||
			!strings.Contains(query, "Status") {
			t.Fatalf("attempt lookup is missing conditions: %s", query)
		}
	}
}

func TestCompleteAttemptCommitsTogetherOrRollsBack(t *testing.T) {
	for _, failAt := range []int{0, 2} {
		connector := &attemptConnector{failAt: failAt}
		err := completeAttempt(context.Background(), attemptTestDB(t, connector), model.Order{OrderID: 1},
			paymentAttempt{AttemptID: 2}, "payment", 3, 4, []cartLine{{variantID: 5, quantity: 2}})
		if (err != nil) != (failAt != 0) || connector.committed != (failAt == 0) || connector.rolledBack != (failAt != 0) {
			t.Fatalf("failAt=%d error=%v committed=%v rolledBack=%v", failAt, err, connector.committed, connector.rolledBack)
		}
		if len(connector.executions) < 2 || !strings.Contains(connector.executions[1], "Quantity") {
			t.Fatalf("bag cleanup must preserve changed quantities: %v", connector.executions)
		}
	}
}
