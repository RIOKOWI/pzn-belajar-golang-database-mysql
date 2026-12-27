package tests

import (
	"context"
	"fmt"
	conn "pzn-belajar-golang-database-mysql"
	"pzn-belajar-golang-database-mysql/entity"
	rep "pzn-belajar-golang-database-mysql/repository"
	"testing"
)

func TestCommentInsert(t *testing.T) {
	commentRepository := rep.NewCommentRepository(conn.GetConnection()) // connect ke db pake func dari repository impl

	ctx := context.Background() // buat default context
	comment := entity.Comment{ // isi model dari struct
		Email: "gulu@gmail.com",
		Comment: "woi cungret",
	}

	res, err := commentRepository.Insert(ctx, comment) // execute sql dari func yang udah di implemen di repository
	if err != nil {
		panic(err)
	}

	fmt.Println(res) // tampilkan hasilnya
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestCommentInsert$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestCommentInsert
// Connected
// {54 gulu@gmail.com woi cungret}
// --- PASS: TestCommentInsert (0.02s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.714s

func TestCommentFindById(t *testing.T) {
	commentRepository := rep.NewCommentRepository(conn.GetConnection())

	ctx := context.Background()
	comment := entity.Comment{ // isi id yang mau di get
		Id: 55,
	}

	res, err := commentRepository.FindById(ctx, comment.Id) // execute sql pake func yang udah di implemen di repository
	if err != nil {
		panic(err)
	}

	fmt.Println(res) // tampilin hasilnya
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestCommentFindById$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestCommentFindById
// Connected
// --- FAIL: TestCommentFindById (0.01s)
// panic: id : 90Gak ada [recovered, repanicked]

// goroutine 8 [running]:
// testing.tRunner.func1.2({0x7ff63e3c3780, 0x26776a20e410})

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestCommentFindById$ pzn-belajar-golang-database-mysql/tests

// === RUN   TestCommentFindById
// Connected
// {55 gulu@gmail.com woi cungret}
// --- PASS: TestCommentFindById (0.01s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.549s


func TestGetAllComment(t *testing.T) {
	commentRepository := rep.NewCommentRepository(conn.GetConnection())

	ctx := context.Background()

	comments, err := commentRepository.FindAll(ctx) // panggil func get all data dari repo implemen dengan hanya kirim parameter context saja
	if err != nil {
		panic(err)
	}

	for _, comment := range comments { // tampilkan semua data di dalam slice
		fmt.Println(comment)
	}
}

// {30 rio6@gago.com comment ke : 6}
// {31 rio7@gago.com comment ke : 7}
// {32 rio8@gago.com comment ke : 8}
// {33 rio9@gago.com comment ke : 9}
// {54 gulu@gmail.com woi cungret}
// {55 gulu@gmail.com woi cungret}
// --- PASS: TestGetAllComment (0.01s)
// PASS
// ok      pzn-belajar-golang-database-mysql/tests 1.986s