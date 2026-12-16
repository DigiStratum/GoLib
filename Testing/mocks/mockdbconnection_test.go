package mocks

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	db "github.com/DigiStratum/GoLib/DB"
)

func testDSN(t *testing.T, schema string) *db.DSN {
	t.Helper()
	dsn, err := db.NewDSN("test:test@tcp(localhost:3306)/" + schema)
	if err != nil {
		t.Fatal(err)
	}
	return dsn
}

func TestNewMockDBConnectionRegistersQueryableMock(t *testing.T) {
	dsn := testDSN(t, "mock_connection")
	conn, err := NewMockDBConnection("testdriver", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	info := GetDBConnectionMockInfo("testdriver", dsn)
	if info == nil || info.GetConn() != conn || info.GetMock() == nil {
		t.Fatalf("registered mock connection = %#v", info)
	}
	mock := *info.GetMock()
	mock.ExpectQuery("SELECT 1").WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(1))

	var value int
	if err := conn.QueryRow("SELECT 1").Scan(&value); err != nil {
		t.Fatal(err)
	}
	if value != 1 {
		t.Fatalf("query result = %d, want 1", value)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestGetDBConnectionMockInfoReturnsNilForUnknownKey(t *testing.T) {
	if info := GetDBConnectionMockInfo("unknown-driver", testDSN(t, "unknown_mock")); info != nil {
		t.Fatalf("unknown mock info = %#v", info)
	}
}

func TestMockDBConnectionFactoryCreatesRegisteredConnection(t *testing.T) {
	dsn := testDSN(t, "factory_connection")
	factory := NewMockDBConnectionFactory()
	conn, err := factory.NewConnection(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	info := GetDBConnectionMockInfo("mockdriver", dsn)
	if info == nil || info.GetConn() != conn {
		t.Fatalf("factory connection was not registered: %#v", info)
	}
}
