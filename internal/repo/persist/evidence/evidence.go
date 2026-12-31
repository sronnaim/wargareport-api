package evidence

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/sronnaim/wargareport-api/internal/apierror"
	"github.com/sronnaim/wargareport-api/internal/dto"
	repo "github.com/sronnaim/wargareport-api/internal/repo/persist"
)

type Repo struct {
	db repo.DBTX
}

func NewRepo(db repo.DBTX) Repo {
	return Repo{
		db: db,
	}
}

func (r Repo) AddEvidences(ctx context.Context, rid string, es []dto.NewEvidence) error {
	if len(es) == 0 {
		return nil
	}

	sqlx := strings.Builder{}
	sqlx.WriteString(`
		INSERT INTO evidences (
			filename,
			description,
			type,
			size,
			report_id
		) VALUES 
	`)

	vals := []string{}
	args := []any{rid}
	for idx, e := range es {
		num := idx*4 + 2
		vals = append(vals, fmt.Sprintf(`($%d, $%d, $%d, $%d, $1)`, num, num+1, num+2, num+3))
		args = append(args, e.Filename, e.Description, e.Type, e.Size)
	}

	sqlx.WriteString(strings.Join(vals, ", "))
	tag, err := r.db.Exec(ctx, sqlx.String(), args...)

	if err != nil {
		return repo.MapError(err, "repo/evidence.AddEvidences")
	}

	if tag.RowsAffected() != int64(len(es)) {
		log.Printf("[ERROR] repo/evidence.AddEvidences: insert into evidences affected unmatched rows, affected %d, length %d\n", tag.RowsAffected(), len(es))
		return apierror.ErrInternalError
	}

	return nil
}
