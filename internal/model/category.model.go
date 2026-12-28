package model

import (
	"time"
	"uuid"
)

type Category struct {
	ID              uint8      `db:"id"`
	Name            string     `db:"name"`
	Label           string     `db:"label"`
	Description     string     `db:"description"`
	SLAHours        uint8      `db:"sla_hours"`
	DefaultAgencyID *uuid.UUID `db:"default_agency_id"`
	Icon            CatIcon    `db:"icon"`
	DeactivatedAt   *time.Time `db:"deactivated_at"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
}

type CatIcon string

const (
	IconGeneral  CatIcon = "general"
	IconWater    CatIcon = "water"
	IconLight    CatIcon = "light"
	IconTrash    CatIcon = "trash"
	IconTree     CatIcon = "tree"
	IconSound    CatIcon = "sound"
	IconBuilding CatIcon = "building"
)

func (i CatIcon) Valid() bool {
	switch i {
	case IconGeneral, IconWater, IconLight, IconTrash, IconTree, IconSound, IconBuilding:
		return true
	}

	return false
}
