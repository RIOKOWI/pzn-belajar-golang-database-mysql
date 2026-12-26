package tests

import (
	"database/sql"
	"fmt"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestKosong(t *testing.T){

}

func TestConnectDb(t *testing.T){
	db, err := sql.Open("mysql", "root:@tcp(127.0.0.1:3306)/cungpret") // ("driver", "username:pass@tcp(host:port)/namadb")
	if err != nil { // jika ada error
		panic(err) // hentikan program dan tampilkan errornya
	} else {
		fmt.Println("Connected")
	}
	defer db.Close() // tutup koneksi jika sudah ga kepake
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestConnectDb$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestConnectDb
// Connected
// --- PASS: TestConnectDb (0.00s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.755s