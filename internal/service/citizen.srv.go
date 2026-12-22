package service

import "github.com/sronnaim/wargareport-api/internal/repo"

type CitizenService struct {
	cr repo.CitizenRepo
}

func NewCitizenServ(cr repo.CitizenRepo) CitizenService {
	return CitizenService{
		cr: cr,
	}
}

func (cs CitizenService) RegisterUser()
