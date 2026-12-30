package report

import "github.com/sronnaim/wargareport-api/internal/repo"

type Repo struct {
	db repo.DBTX
}

func NewRepo(db repo.DBTX)
