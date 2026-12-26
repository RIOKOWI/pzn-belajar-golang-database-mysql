package pzn_belajar_golang_database_mysql

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func GetConnection() *sql.DB{
	source := "root:@tcp(127.0.0.1:3306)/go_mysql?parseTime=true"
	db, err := sql.Open("mysql", source) // ("driver", "username:pass@tcp(host:port)/namadb")
	if err != nil { // jika ada error
		panic(err) // hentikan program dan tampilkan errornya
	} else {
		fmt.Println("Connected")
	}

	db .SetMaxIdleConns(10) // batas koneksi yang idle/nganggur
	db.SetMaxOpenConns(100) // batas koneksi yang boleh dibuka secara bersamaan
	db.SetConnMaxIdleTime(5 * time.Minute) // kalo melebihi durasi db nya tidak melakukan apa apa akan di putus koneksi nya
	db.SetConnMaxLifetime(60 * time.Minute) // batas durasi 1 koneksi

	return db
}