package domains

import "database/sql"

// The content models keep the legacy nullable values at their boundary.
type (
	NullString = sql.NullString
	NullTime   = sql.NullTime
	NullInt32  = sql.NullInt32
	NullBool   = sql.NullBool
)
