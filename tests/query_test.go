package tests

import (
	"context"
	"fmt"
	conn "pzn-belajar-golang-database-mysql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestQuerySql(t *testing.T) {
	db := conn.GetConnection() // connect ke db
	defer db.Close() // close jika gak ada koneksi

	ctx := context.Background() // membuat context dasar
	query := "INSERT INTO customer(id, name) VALUES('2', 'rio')"

	_, err := db.ExecContext(ctx, query) // masukin data ke db with param context + query
	if err != nil { // kalo error
		panic(err) // hentikan app
	}
	fmt.Println("Data Ke input")

}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestQuerySql$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestQuerySql
// Connected
// Data Ke input
// --- PASS: TestQuerySql (0.01s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.974s