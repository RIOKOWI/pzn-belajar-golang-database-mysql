# Go-Lang Database MySQL
[https://docs.google.com/presentation/d/15pvN3L3HTgA9aIMNkm03PzzIwlff0WDE6hOWWut9pg8/](https://docs.google.com/presentation/d/15pvN3L3HTgA9aIMNkm03PzzIwlff0WDE6hOWWut9pg8/)


---

# My Learning Curve
1. [https://github.com/RIOKOWI/pzn-belajar-golang-dasar](https://github.com/RIOKOWI/pzn-belajar-golang-dasar)
2. [https://github.com/RIOKOWI/pzn-belajar-golang-standard-library](https://github.com/RIOKOWI/pzn-belajar-golang-standard-library)
3. [https://github.com/RIOKOWI/go-say-hello](https://github.com/RIOKOWI/go-say-hello)
4. [https://github.com/RIOKOWI/pzn-belajar-golang-modules](https://github.com/RIOKOWI/pzn-belajar-golang-modules)
5. [https://github.com/RIOKOWI/pzn-belajar-golang-unit-test](https://github.com/RIOKOWI/pzn-belajar-golang-unit-test)
6. [https://github.com/RIOKOWI/pzn-belajar-golang-goroutines](https://github.com/RIOKOWI/pzn-belajar-golang-goroutines)
7. [https://github.com/RIOKOWI/pzn-belajar-golang-context](https://github.com/RIOKOWI/pzn-belajar-golang-context)
8. [https://github.com/RIOKOWI/pzn-belajar-golang-database-mysql](https://github.com/RIOKOWI/pzn-belajar-golang-database-mysql)
9. [https://github.com/RIOKOWI/pzn-belajar-golang-embed](https://github.com/RIOKOWI/pzn-belajar-golang-embed)
10. [https://github.com/RIOKOWI/pzn-belajar-golang-web](https://github.com/RIOKOWI/pzn-belajar-golang-web)
11. [https://github.com/RIOKOWI/pzn-belajar-golang-http-router](https://github.com/RIOKOWI/pzn-belajar-golang-http-router)
12. [https://github.com/RIOKOWI/pzn-belajar-golang-json](https://github.com/RIOKOWI/pzn-belajar-golang-json)
13. [https://github.com/RIOKOWI/pzn-belajar-golang-restful-api](https://github.com/RIOKOWI/pzn-belajar-golang-restful-api)
14. [https://github.com/RIOKOWI/pzn-belajar-golang-dependency-injection](https://github.com/RIOKOWI/pzn-belajar-golang-dependency-injection)
15. [https://github.com/RIOKOWI/pzn-belajar-golang-logging](https://github.com/RIOKOWI/pzn-belajar-golang-logging)
16. [https://github.com/RIOKOWI/pzn-belajar-golang-generics](https://github.com/RIOKOWI/pzn-belajar-golang-generics)
17. [https://github.com/RIOKOWI/pzn-belajar-golang-database-migration](https://github.com/RIOKOWI/pzn-belajar-golang-database-migration)
18. [https://github.com/RIOKOWI/pzn-belajar-golang-validation](https://github.com/RIOKOWI/pzn-belajar-golang-validation)
19. [https://github.com/RIOKOWI/pzn-belajar-golang-viper](https://github.com/RIOKOWI/pzn-belajar-golang-viper)
20. [https://github.com/RIOKOWI/pzn-belajar-golang-fiber](https://github.com/RIOKOWI/pzn-belajar-golang-fiber)
21. [https://github.com/RIOKOWI/pzn-belajar-golang-gorm](https://github.com/RIOKOWI/pzn-belajar-golang-gorm)
22. [https://github.com/RIOKOWI/pzn-belajar-golang-redis](https://github.com/RIOKOWI/pzn-belajar-golang-redis)


---


# Pengenalan Package Database
## Pengenalan Package Database
- Bahasa pemrograman Go-Lang secara default memiliki sebuah package bernama database
- Package database adalah package yang berisikan kumpulan standard interface yang menjadi standard untuk berkomunikasi ke database
- Hal ini menjadikan kode program yang kita buat untuk mengakses jenis database apapun bisa menggunakan kode yang sama
- Yang berbeda hanya kode SQL yang perlu kita gunakan sesuai dengan database yang kita gunakan


## Cara Kerja Package Database
- [https://docs.google.com/presentation/d/15pvN3L3HTgA9aIMNkm03PzzIwlff0WDE6hOWWut9pg8/edit?slide=id.gbbaf426c8a_0_273#slide=id.gbbaf426c8a_0_273](https://docs.google.com/presentation/d/15pvN3L3HTgA9aIMNkm03PzzIwlff0WDE6hOWWut9pg8/edit?slide=id.gbbaf426c8a_0_273#slide=id.gbbaf426c8a_0_273)


## MySQL
- Pada materi kali ini kita akan menggunakan MySQL sebagai Database Management System
- Jadi pastikan teman-teman sudah mengerti tentang MySQL

---


# Database Driver
## Database Driver

- Sebelum kita membuat kode program menggunakan database di Go-Lang, terlebih dahulu kita wajib menambahkan driver database nya
- Tanpa driver database, maka package database di Go-Lang tidak mengerti apapun, karena hanya berisi kontrak interface saja
- [https://golang.org/s/sqldrivers](https://golang.org/s/sqldrivers)

## Menambah Module Database MySQL
```bash
go get -u github.com/go-sql-driver/mysql 
```


contoh di file :
- [go.sum](go.sum)
- [go.mod](go.mod)
- [tests\db_test.go](tests\db_test.go)


---



# Membuat Koneksi Database
## Membuat Koneksi Database


- Hal yang pertama akan kita lakukan ketika membuat aplikasi yang akan menggunakan database adalah melakukan koneksi ke database nya
- Untuk melakukan koneksi ke databsae di Golang, kita bisa membuat object sql.DB menggunakan function sql.Open(driver, dataSourceName)
- Untuk menggunakan database MySQL, kita bisa menggunakan driver “mysql”
- Sedangkan untuk dataSourceName, tiap database biasanya punya cara penulisan masing-masing, misal di MySQL, kita bisa menggunakan dataSourceName seperti dibawah ini :
```bash
username:password@tcp(host:port)/database_name
```
- Jika object sql.DB sudah tidak digunakan lagi, disarankan untuk menutupnya menggunakan function Close()



contoh di file :
- [tests\db_test.go](tests\db_test.go)


---

# Database Pooling
## Database Pooling

- sql.DB di Golang sebenarnya bukanlah sebuah koneksi ke database
- Melainkan sebuah pool ke database, atau dikenal dengan konsep Database Pooling
- Di dalam sql.DB, Golang melakukan management koneksi ke database secara otomatis. Hal ini menjadikan kita tidak perlu melakukan management koneksi database secara manual
- Dengan kemampuan database pooling ini, kita bisa menentukan jumlah minimal dan maksimal koneksi yang dibuat oleh Golang, sehingga tidak membanjiri koneksi ke database, karena biasanya ada batas maksimal koneksi yang bisa ditangani oleh database yang kita gunakan


## Pengaturan Database Pooling

| Method | Keterangan |
|---|---|
| `(DB) SetMaxIdleConns(number)` | Pengaturan jumlah maksimal koneksi yang boleh menganggur (idle). |
| `(DB) SetMaxOpenConns(number)` | Pengaturan jumlah maksimal koneksi yang boleh terbuka. |
| `(DB) SetConnMaxIdleTime(duration)` | Pengaturan berapa lama koneksi yang tidak digunakan boleh menganggur sebelum ditutup. |
| `(DB) SetConnMaxLifetime(duration)` | Pengaturan berapa lama koneksi boleh digunakan sebelum ditutup. |


contoh di file :
- [database.go](database.go)


---


# Eksekusi Perintah SQL
## Eksekusi Perintah SQL
- Saat membuat aplikasi menggunakan database, sudah pasti kita ingin berkomunikasi dengan database menggunakan perintah SQL
- Di Golang juga menyediakan function yang bisa kita gunakan untuk mengirim perintah SQL ke database menggunakan function (DB) ExecContext(context, sql, params)
- Ketika mengirim perintah SQL, kita butuh mengirimkan context, dan seperti yang sudah pernah kita pelajari di course Golang Context, dengan context, kita bisa mengirim sinyal cancel jika kita ingin membatalkan pengiriman perintah SQL nya



contoh di file :
- [query.sql](query.sql)
- [tests\query_test.go](tests\query_test.go)
- [database.go](database.go)


---

# Query SQL
## Query SQL
- Untuk operasi SQL yang tidak membutuhkan hasil, kita bisa menggunakan perintah Exec, namun jika kita membutuhkan result, seperti SELECT SQL, kita bisa menggunakan function yang berbeda
- Function untuk melakukan query ke database, bisa menggunakan function (DB) QueryContext(context, sql, params)


## Rows
- Hasil Query function adalah sebuah data structs sql.Rows
- Rows digunakan untuk melakukan iterasi terhadap hasil dari query
- Kita bisa menggunakan function (Rows) Next() (boolean) untuk melakukan iterasi terhadap data hasil query, jika return data false, artinya sudah tidak ada data lagi didalam result
- Untuk membaca tiap data, kita bisa menggunakan (Rows) Scan(columns...)
- Dan jangan lupa, setelah menggunakan Rows, jangan lupa untuk menutupnya menggunakan (Rows) Close()


contoh di file :
- [tests\query_test.go](tests\query_test.go)


---


# Tipe Data Column
## Tipe Data Column


- Sebelumnya kita hanya membuat table dengan tipe data di kolom nya berupa VARCHAR
- Untuk VARCHAR di database, biasanya kita gunakan String di Golang
- Bagaimana dengan tipe data yang lain?
- Apa representasinya di Golang, misal tipe data timestamp, date dan lain-lain


## Mapping Tipe Data


| Tipe Data Database              | Tipe Data Golang |
|---------------------------------|------------------|
| VARCHAR, CHAR                   | string           |
| INT, BIGINT                     | int32, int64     |
| FLOAT, DOUBLE                   | float32, float64 |
| BOOLEAN                         | bool             |
| DATE, DATETIME, TIME, TIMESTAMP | time.Time        |



## Error Tipe Data Date
```bash
Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestQuerySqlComplex$ pzn-belajar-golang-database-mysql/tests

=== RUN   TestQuerySqlComplex
Connected
--- FAIL: TestQuerySqlComplex (0.01s)
panic: sql: Scan error on column index 5, name "created_at": unsupported Scan, storing driver.Value type []uint8 into type *time.Time [recovered, repanicked]
```

- Secara default, Driver MySQL untuk Golang akan melakukan query tipe data DATE, DATETIME, TIMESTAMP menjadi []byte / []uint8. Dimana ini bisa dikonversi menjadi String, lalu di parsing menjadi time.Time
- Namun hal ini merepotkan jika dilakukan manual, kita bisa meminta Driver MySQL untuk Golang secara otomatis melakukan parsing dengan menambahkan parameter parseDate=true



## Nullable Type
- Golang database tidak mengerti dengan tipe data NULL di database
- Oleh karena itu, khusus untuk kolom yang bisa NULL di database, akan jadi masalah jika kita melakukan Scan secara bulat-bulat menggunakan tipe data representasinya di Golang


## Error Data Null
```bash
--- FAIL: TestQuerySqlComplex (0.01s)
panic: sql: Scan error on column index 2, name "email": converting NULL to string is unsupported [recovered, repanicked]

```

- Konversi secara otomatis NULL tidak didukung oleh Driver MySQL Golang
- Oleh karena itu, khusus tipe kolom yang bisa NULL, kita perlu menggunakan tipe data yang ada dalam package sql



## Tipe Data Nullable



| Tipe Data Golang | Tipe Data Nullable       |
|------------------|--------------------------|
| string           | database/sql.NullString  |
| bool             | database/sql.NullBool    |
| float64          | database/sql.NullFloat64 |
| int32            | database/sql.NullInt32   |
| int64            | database/sql.NullInt64   |
| time.Time        | database/sql.NullTime    |


contoh di file :
- [query.sql](query.sql)
- [database.go](database.go)
- [tests\query_test.go](tests\query_test.go)


---