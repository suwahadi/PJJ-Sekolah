package database

import (
	"math"
	"math/big"

	"github.com/jackc/pgx/v5/pgtype"
)

const numericScale = 100

func FloatFromNumeric(n pgtype.Numeric) *float64 {
	if !n.Valid {
		return nil
	}
	value, err := n.Float64Value()
	if err != nil || !value.Valid {
		return nil
	}
	return &value.Float64
}

func NumericFromFloat(value float64) pgtype.Numeric {
	return pgtype.Numeric{Int: big.NewInt(int64(math.Round(value * numericScale))), Exp: -2, Valid: true}
}

func NumericFromOptional(value *float64) pgtype.Numeric {
	if value == nil {
		return pgtype.Numeric{}
	}
	return NumericFromFloat(*value)
}

func RoundScore(value float64) float64 {
	return math.Round(value*numericScale) / numericScale
}
