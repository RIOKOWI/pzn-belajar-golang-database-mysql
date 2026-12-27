package tests

import (
	"context"
	"database/sql"
	"fmt"
	conn "pzn-belajar-golang-database-mysql"
	"strconv"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// EXEC SQL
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



// QUERY CONTEXT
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


// COMPLEX QUERY
func TestQuerySqlComplex(t *testing.T){
	db := conn.GetConnection() // connect ke db
	defer db.Close() // close jika gak ada koneksi

	ctx := context.Background() // membuat context dasar
	query := "SELECT id, name, email, balance, rating, created_at, birth_date, married FROM customer" // please mention each column

	rows, err := db.QueryContext(ctx, query) // lihat data di db with param context + query
	if err != nil { // kalo error
		panic(err) // hentikan app
	}

	for rows.Next() { // akan cek data jika masih ada kembalikan true jika sudah tidak ada kembalikan flase
		var id, name string // representasi varchar di sql
		var email sql.NullString
		var balance int32 // representasi integer di sql
		var rating float64 // representasi double di sql
		var createdAt, birthDate time.Time // representasi data di sql
		var married bool // representasi boolean di sql
		err := rows.Scan(&id, &name, &email, &balance, &rating, &createdAt, &birthDate, &married) // membaca tiap data
		if err != nil { // jika ada error
			panic(err)
		}
		fmt.Println("===========================")
		fmt.Println("id :", id) // tampilkan data
		fmt.Println("name :", name) // tampilkan data
		if email.Valid {
			fmt.Println("email :", email.String) // biar tampilan nya gak kayak struct
		}
		fmt.Println("balance :", balance) // tampilkan data
		fmt.Println("rating :", rating) // tampilkan data
		fmt.Println("created_at :", createdAt) // tampilkan data
		fmt.Println("birth_date :", birthDate) // tampilkan data
		fmt.Println("married :", married) // tampilkan data

	}


	defer rows.Close() // tutup function ketika selesai di pakai	
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestQuerySqlComplex$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestQuerySqlComplex
// Connected
// ===========================
// id : 1
// name : rio
// email : rio@gauu.com
// balance : 100000000
// rating : 4.9
// created_at : 2026-12-26 13:47:27 +0000 UTC
// birth_date : 2004-11-23 00:00:00 +0000 UTC
// married : false
// ===========================
// id : 2
// name : achyar
// email : bob@gauu.com
// balance : 1000000000
// rating : 4
// created_at : 2026-12-26 13:47:27 +0000 UTC
// birth_date : 2000-11-11 00:00:00 +0000 UTC
// married : false
// --- PASS: TestQuerySqlComplex (0.01s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 2.112s


// === RUN   TestQuerySqlComplex
// Connected
// ===========================
// id : 1
// name : rio
// email : rio@gauu.com
// balance : 100000000
// rating : 4.9
// created_at : 2026-12-26 13:47:27 +0000 UTC
// birth_date : 2004-11-23 00:00:00 +0000 UTC
// married : false
// ===========================
// id : 2
// name : achyar
// email : bob@gauu.com
// balance : 1000000000
// rating : 4
// created_at : 2026-12-26 13:47:27 +0000 UTC
// birth_date : 2000-11-11 00:00:00 +0000 UTC
// married : false
// ===========================
// id : 3
// name : mo
// balance : 1000
// rating : 5
// created_at : 2026-12-26 14:12:50 +0000 UTC
// birth_date : 2002-11-23 00:00:00 +0000 UTC
// married : true
// --- PASS: TestQuerySqlComplex (0.01s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.821s


// SQL INJECTION
func TestSqlInjection(t *testing.T){
	db := conn.GetConnection() // connect ke db
	defer db.Close() // close jika gak ada koneksi

	ctx := context.Background() // membuat context dasar
	username := "rio' #" // sql injection
	password := "achyar"
	query := "SELECT username from user where username = '"+ username +"' and password = '"+ password +"' LIMIT 1" // ambil kolom username dari table user cari user dengan username (rio inputan dari user) dan password (achyar inputan dari user) ambil 1 baris data aja
	fmt.Println(query)

	rows, err := db.QueryContext(ctx, query) // lihat data di db with param context + query
	if err != nil { // kalo error
		panic(err) // hentikan app
	}

	if rows.Next() {  // akan cek data jika masih ada kembalikan true jika sudah tidak ada kembalikan false
		var username string // representasi varchar
		err := rows.Scan(&username) // membaca tiap data
		if err != nil { // jika ada error
			panic(err)
		}
		fmt.Println("Oke Login Bang", username) // tampilkan data
	} else {
		fmt.Println("Gak cocok bosku")
	}
	


	defer rows.Close() // tutup function ketika selesai di pakai
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestSqlInjection$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestSqlInjection
// Connected
// Oke Login Bang rio
// --- PASS: TestSqlInjection (0.01s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.509s



// sql injection
// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestSqlInjection$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestSqlInjection
// Connected
// SELECT username from user where username = 'rio' #' and password = 'achyar' LIMIT 1 {# = command untuk query sql jadi setelah # gabakal di execute makanya login berhasil karena cuma cek username doang }
// Oke Login Bang rio
// --- PASS: TestSqlInjection (0.01s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 2.173s


// SAFE FROM SQL INJECTION
func TestSqlInjectionSafe(t *testing.T){
	db := conn.GetConnection() // connect ke db
	defer db.Close() // close jika gak ada koneksi

	ctx := context.Background() // membuat context dasar
	// username := "rio'; #" // aman dari sql injection
	username := "rio"
	password := "achyar"
	query := "SELECT username from user where username = ? and password = ? LIMIT 1" // ambil kolom username dari table user cari user dengan username (? dai inputan user) dan password (? inputan dari user) ambil 1 baris data aja
	fmt.Println(query)

	rows, err := db.QueryContext(ctx, query, username, password) // kirim data as parameter buat aman dari sql injection
	if err != nil { // kalo error
		panic(err) // hentikan app
	}

	if rows.Next() {  // akan cek data jika masih ada kembalikan true jika sudah tidak ada kembalikan false
		var username string // representasi varchar
		err := rows.Scan(&username) // membaca tiap data
		if err != nil { // jika ada error
			panic(err)
		}
		fmt.Println("Oke Login Bang", username) // tampilkan data
	} else {
		fmt.Println("Gak cocok bosku")
	}
	


	defer rows.Close() // tutup function ketika selesai di pakai
}

// unning tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestSqlInjectionSafe$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestSqlInjectionSafe
// Connected
// SELECT username from user where username = ? and password = ? LIMIT 1 {aman}
// Gak cocok bosku
// --- PASS: TestSqlInjectionSafe (0.04s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.582s


// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestSqlInjectionSafe$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestSqlInjectionSafe
// Connected
// SELECT username from user where username = ? and password = ? LIMIT 1
// Oke Login Bang rio
// --- PASS: TestSqlInjectionSafe (0.01s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.756s



func TestExecSqlSafe(t *testing.T) {
	db := conn.GetConnection() // connect ke db
	defer db.Close() // close jika gak ada koneksi

	ctx := context.Background() // membuat context dasar
	query := "INSERT INTO customer(id, name) VALUES(?, ?)" // ? = agar input data aman dari sql injection
	id := "4"
	name := "zeus"

	_, err := db.ExecContext(ctx, query, id, name) // masukin data ke db with param context + query + sql param
	if err != nil { // kalo error
		panic(err) // hentikan app
	}
	fmt.Println("Data Ke input")

}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestExecSqlSafe$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestExecSqlSafe
// Connected
// Data Ke input
// --- PASS: TestExecSqlSafe (0.01s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.558s

func TestAutoIncrement(t *testing.T) {
	db := conn.GetConnection() // connect ke db
	defer db.Close() // close jika gak ada koneksi

	ctx := context.Background() // membuat context dasar
	query := "INSERT INTO comments(email, comment) VALUES(?, ?)" // ? = agar input data aman dari sql injection
	email := "cungpret@gogo.com"
	name := "rating buruk"

	result, err := db.ExecContext(ctx, query, email, name) // masukin data ke db with param context + query + sql param
	if err != nil { // kalo error
		panic(err) // hentikan app
	}
	lastId, err := result.LastInsertId() // untuk lihat id terakhir comment
	if err != nil {
		panic(err)
	}
	fmt.Println("Comment ter input dengan id :", lastId) // tampilkan sukses + id comment

}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestAutoIncrement$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestAutoIncrement
// Connected
// Comment ter input dengan id : 1 {}
// --- PASS: TestAutoIncrement (0.01s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.563s

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestAutoIncrement$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestAutoIncrement
// Connected
// Comment ter input dengan id : 3
// --- PASS: TestAutoIncrement (0.01s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.587s



// PREPARE STATEMENT
func TestPrepareStatement(t *testing.T) {
	db := conn.GetConnection()
	defer db.Close()

	ctx := context.Background()

	query := "INSERT INTO comments(email, comment) VALUES(?, ?)" // ? = agar input data aman dari sql 

	statement, err := db.PrepareContext(ctx, query) // membuat prepare statement
	if err != nil {
		panic(err)
	} 

	defer statement.Close() // close jika sudah tidak di gunaka


	for i := 0; i < 10; i++ { // perulangan untuk input 10 data
		email := "rio" + strconv.Itoa(i) + "@gago.com" // masukan data email dengan param email
		comment := "comment ke : " + strconv.Itoa(i) // masukan data comment dengan param comment
		result, err := statement.ExecContext(ctx, email, comment) // eksekusi/masukan data pakaai statement yang sudah di buat diatas, tinggal kirim param
		if err != nil { // cek kalo ada error
			panic(err)
		}
		
		lastCommentId, err := result.LastInsertId() // melihat id comment terakhir
		if err != nil {
			panic(err)
		}
		fmt.Println("Comment id : ", lastCommentId) // tampilkan id komen terakhir sampai datanya habis
		
	}
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestPrepareStatement$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestPrepareStatement
// Connected
// --- PASS: TestPrepareStatement (0.01s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.474s


// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestPrepareStatement$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestPrepareStatement
// Connected
// Comment id :  4
// Comment id :  5
// Comment id :  6
// Comment id :  7
// Comment id :  8
// Comment id :  9
// Comment id :  10
// Comment id :  11
// Comment id :  12
// Comment id :  13
// --- PASS: TestPrepareStatement (0.02s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.715s



// DATABASE TRANSACTION
func TestTransaction(t *testing.T){
	db := conn.GetConnection()
	defer db.Close()

	ctx := context.Background()
	tx, err := db.Begin() // memulai transaksi
	if err != nil {
		panic(err)
	}
	
	// lakukan trasansaksi
	query := "INSERT INTO comments(email, comment) VALUES(?, ?)" // ? = agar input data aman dari sql 
	for i := 0; i < 10; i++ { // perulangan untuk input 10 data
		email := "rio" + strconv.Itoa(i) + "@gago.com" // masukan data email dengan param email
		comment := "comment ke : " + strconv.Itoa(i) // masukan data comment dengan param comment
		result, err := tx.ExecContext(ctx, query, email, comment) // eksekusi/masukan data
		if err != nil { // cek kalo ada error
			panic(err)
		}
		
		lastCommentId, err := result.LastInsertId() // melihat id comment terakhir
		if err != nil {
			panic(err)
		}
		fmt.Println("Comment id : ", lastCommentId) // tampilkan id komen terakhir sampai datanya habis
		
	}

	// err = tx.Commit() // kirim/commit transaksi
	err = tx.Rollback() // batalkan transaksi
	if err != nil {
		panic(err)
	}

}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestTransactio$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestTransactio
// Connected
// Comment id :  14
// Comment id :  15
// Comment id :  16
// Comment id :  17
// Comment id :  18
// Comment id :  19
// Comment id :  20
// Comment id :  21
// Comment id :  22
// Comment id :  23
// --- PASS: TestTransactio (0.02s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.732s