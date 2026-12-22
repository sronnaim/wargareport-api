package model

type Status struct {
	ID          uint16        `db:"id"`
	Label       string        `db:"label"`
	Description string        `db:"description"`
	Stage       StagePipeline `db:"stage"`
}

type StagePipeline string

const (
	StageSubmitted  StagePipeline = "submitted"
	StageVerified   StagePipeline = "verified"
	StageDispatched StagePipeline = "dispatched"
	StageFixed      StagePipeline = "fixed"
)

func (s StagePipeline) Valid() bool {
	switch s {
	case StageSubmitted, StageVerified, StageDispatched, StageFixed:
		return true
	}

	return false
}
