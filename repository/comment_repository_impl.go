package repository

import (
	"context"
	"database/sql"
	"errors"
	"pzn-belajar-golang-database-mysql/entity"
	"strconv"
)


type commentRepositoryImpl struct{
	DB *sql.DB
}

func NewCommentRepository(db *sql.DB) CommentRepository { // untuk connect ke db
	return &commentRepositoryImpl{DB: db}
}

func (repository *commentRepositoryImpl) Insert(ctx context.Context, comment entity.Comment) (entity.Comment, error) {
	query := "INSERT INTO comments(email, comment) VALUES (?, ?)" // query sql
	result, err := repository.DB.ExecContext(ctx, query, comment.Email, comment.Comment) // execute query sql
	if err != nil {
		return comment, err
	}

	id, err := result.LastInsertId() // ambil id terakhir auto increment
	if err != nil {
		return comment, err
	}

	comment.Id = int32(id) // convert int64(dari last insert) ke int32 dan memasukan ke field id
	return comment, nil // kembalikan data
	
}


func (repository *commentRepositoryImpl) FindById(ctx context.Context, id int32) (entity.Comment, error) {
	query := "SELECT id, email, comment from comments where id = ?" // query sql
	rows, err := repository.DB.QueryContext(ctx, query, id) // execute query
	comment := entity.Comment{} // masukin 1 data ke struct
	if err != nil {
		return comment, err
	}

	defer rows.Close() // tutup kalo sudah di pake
	if rows.Next(){
		rows.Scan(&comment.Id, &comment.Email, &comment.Comment) // memasukan data ke field struct
		return comment, nil // kembalikan data 
	} else {
		return comment, errors.New("id : " + strconv.Itoa(int(id)) + "Gak ada") // kalo data nya gak ada
	}

}

func (repository *commentRepositoryImpl) FindAll(ctx context.Context) ([]entity.Comment, error) {
	query := "SELECT id, email, comment from comments" // query sql
	rows, err := repository.DB.QueryContext(ctx, query) // execute query sql
	if err != nil {
		return nil, err
	}
	
	defer rows.Close() // tutup jika sudah gak kepake
	comments := []entity.Comment{} // untuk nampung seluruh data
	for rows.Next(){
		comment := entity.Comment{} // untuk tampung satu baris data
		rows.Scan(&comment.Id, &comment.Email, &comment.Comment) // memasukan ke field struct
		comments = append(comments, comment) // memasukan tiap baris comment ke slice comments
	}
	
	return comments, nil // kembalikan semua data comments
}
