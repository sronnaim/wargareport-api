package api

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/wargareport-api/internal/config/db"
	"github.com/sronnaim/wargareport-api/internal/router"
)

type API struct {
	r  *gin.Engine
	db *pgxpool.Pool
}

func NewAPI() (*API, error) {
	db, err := db.DbConn()

	if err != nil {
		log.Println(err.Error())
		return nil, err
	}

	r, err := router.NewAPIRouter(db)

	if err != nil {
		return nil, err
	}

	return &API{
		r:  r,
		db: db,
	}, nil
}

func (api *API) Run() {
	defer api.db.Close()
	api.r.Run()
}

func (api *API) Handle(httpMethod string, relativePath string, handlers ...gin.HandlerFunc) {
	api.r.Handle(httpMethod, relativePath, handlers...)
}
