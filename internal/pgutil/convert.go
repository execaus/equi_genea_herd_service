package pgutil

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func StringPtrToPgText(s *string) *pgtype.Text {
	if s == nil {
		return &pgtype.Text{Valid: false}
	}
	return &pgtype.Text{
		String: *s,
		Valid:  true,
	}
}

func UUIDToPgUUID(uuid uuid.UUID) *pgtype.UUID {
	return &pgtype.UUID{
		Bytes: uuid,
		Valid: true,
	}
}
