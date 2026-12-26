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


func TestQueryContext(t *testing.T) {
	db := conn.GetConnection() // connect ke db
	defer db.Close() // close jika gak ada koneksi

	ctx := context.Background() // membuat context dasar
	query := "SELECT id, name FROM customer"

	rows, err := db.QueryContext(ctx, query) // lihat data di db with param context + query
	if err != nil { // kalo error
		panic(err) // hentikan app
	}

	for rows.Next() { // akan cek data jika masih ada kembalikan true jika sudah tidak ada kembalikan flase
		var id, name string // representasi varchar
		err := rows.Scan(&id, &name) // membaca tiap data
		if err != nil { // jika ada error
			panic(err)
		}
		fmt.Println("id :", id) // tampilkan data
		fmt.Println("name :", name) // tampilkan data
	}


	defer rows.Close() // tutup function ketika selesai di pakai

}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestQueryContext$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestQueryContext
// Connected
// id : 1
// name : cungpret
// id : 2
// name : rio
// --- PASS: TestQueryContext (0.00s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.394s