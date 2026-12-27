package repository

import (
	"context"
	"pzn-belajar-golang-database-mysql/entity"
)

type CommentRepository interface {
	Insert(ctx context.Context, comment entity.Comment) (entity.Comment, error) // buat func insert data dengan param (context, comment value) dengan balikan data (comment, error jika ada)
	FindById(ctx context.Context, id int32)(entity.Comment, error) // buat func get data by id dengan param (context, id value int) dengan balikan data (comment, error jika ada)
	FindAll(ctx context.Context)([]entity.Comment, error) // buat func get all data dengan param (context) dengan balikan data (slice comment, error jika ada)
}