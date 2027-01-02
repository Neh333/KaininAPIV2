package resources

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/supertokens/supertokens-golang/recipe/emailpassword"
	"github.com/supertokens/supertokens-golang/recipe/emailpassword/epmodels"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"github.com/supertokens/supertokens-golang/recipe/thirdparty"
	"github.com/supertokens/supertokens-golang/recipe/thirdparty/tpmodels"
	"github.com/supertokens/supertokens-golang/supertokens"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

type userConnector struct {
	inserted bool
	args     []driver.NamedValue
	query    string
}

func (c *userConnector) Connect(context.Context) (driver.Conn, error) { return &userConn{c}, nil }
func (c *userConnector) Driver() driver.Driver                        { return userDriver{c} }

type userDriver struct{ connector *userConnector }

func (d userDriver) Open(string) (driver.Conn, error) { return &userConn{d.connector}, nil }

type userConn struct{ connector *userConnector }

func (*userConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unexpected prepare") }
func (*userConn) Close() error                        { return nil }
func (*userConn) Begin() (driver.Tx, error)           { return nil, errors.New("unexpected transaction") }
func (c *userConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	switch {
	case strings.HasPrefix(query, `SELECT`):
		rows := &userRows{columns: []string{"UserID", "supertokens_user_id"}}
		if c.connector.inserted {
			rows.values = [][]driver.Value{{int64(42), args[0].Value}}
		}
		return rows, nil
	case strings.HasPrefix(query, `INSERT`):
		if c.connector.inserted {
			return nil, errors.New("duplicate insert")
		}
		c.connector.inserted = true
		c.connector.query = query
		c.connector.args = args
		return &userRows{columns: []string{"UserID"}, values: [][]driver.Value{{int64(42)}}}, nil
	default:
		return nil, errors.New("unexpected query: " + query)
	}
}

type userRows struct {
	columns []string
	values  [][]driver.Value
}

func (r *userRows) Columns() []string { return r.columns }
func (r *userRows) Close() error      { return nil }
func (r *userRows) Next(dest []driver.Value) error {
	if len(r.values) == 0 {
		return io.EOF
	}
	copy(dest, r.values[0])
	r.values = r.values[1:]
	return nil
}

func TestEnsureApplicationUserForSignInMethods(t *testing.T) {
	err := supertokens.Init(supertokens.TypeInput{
		Supertokens: &supertokens.ConnectionInfo{ConnectionURI: "http://localhost:3567"},
		AppInfo: supertokens.AppInfo{
			AppName: "test", APIDomain: "http://localhost:8080", WebsiteDomain: "http://localhost:3000",
		},
		RecipeList: []supertokens.Recipe{
			emailpassword.Init(&epmodels.TypeInput{Override: &epmodels.OverrideStruct{
				Functions: func(original epmodels.RecipeInterface) epmodels.RecipeInterface {
					getUser := func(id string, _ supertokens.UserContext) (*epmodels.User, error) {
						if id == "email-user" {
							return &epmodels.User{ID: id, Email: "email@example.com"}, nil
						}
						return nil, nil
					}
					original.GetUserByID = &getUser
					return original
				},
			}}),
			thirdparty.Init(&tpmodels.TypeInput{Override: &tpmodels.OverrideStruct{
				Functions: func(original tpmodels.RecipeInterface) tpmodels.RecipeInterface {
					getUser := func(id string, _ supertokens.UserContext) (*tpmodels.User, error) {
						user := &tpmodels.User{ID: id, Email: "provider@example.com"}
						user.ThirdParty.ID = id
						return user, nil
					}
					original.GetUserByID = &getUser
					return original
				},
			}}),
			session.Init(nil),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(supertokens.ResetForTest)

	for _, tt := range []struct {
		id, email, method string
	}{
		{"email-user", "email@example.com", "emailpassword"},
		{"google", "provider@example.com", "google"},
		{"apple", "provider@example.com", "apple"},
		{"github", "provider@example.com", "github"},
	} {
		t.Run(tt.method, func(t *testing.T) {
			connector := &userConnector{}
			pool := sql.OpenDB(connector)
			defer pool.Close()
			db, err := gorm.Open(sqlserver.New(sqlserver.Config{Conn: pool}), &gorm.Config{SkipDefaultTransaction: true})
			if err != nil {
				t.Fatal(err)
			}
			user, err := EnsureApplicationUser(context.Background(), db, tt.id)
			if err != nil || user.UserID != 42 || user.RoleID != model.UserRoleCustomer {
				t.Fatalf("provisioned user = %+v, error = %v", user, err)
			}
			found := map[any]bool{}
			for _, arg := range connector.args {
				switch value := arg.Value.(type) {
				case string, int64:
					found[value] = true
				}
			}
			if !connector.inserted || !found[tt.id] || !found[tt.email] || !found[tt.method] || !found[int64(model.UserRoleCustomer)] {
				t.Fatalf("missing account details in insert: %v", connector.args)
			}
			if strings.Contains(connector.query, "IsAdmin") {
				t.Fatalf("insert uses the dropped IsAdmin column: %s", connector.query)
			}
			if _, err := EnsureApplicationUser(context.Background(), db, tt.id); err != nil {
				t.Fatalf("repeated provisioning failed: %v", err)
			}
		})
	}
}
