package config

import (
	"fmt"
	"strconv"
)

// Unit is a length unit as written in YAML (INV-CFG-3).
type Unit string

// Supported length units.
const (
	UnitPt Unit = "pt"
	UnitMM Unit = "mm"
	UnitCM Unit = "cm"
	UnitIn Unit = "in"
	UnitEm Unit = "em"
)

// Length is a configured length. Conversion to absolute pt is done by
// config.Resolve (D-17), not here.
type Length struct {
	Value float64
	Unit  Unit
}

// ParseLength parses a decimal number directly followed by one of the units
// pt, mm, cm, in or em, for example "11pt" or "0.19em". Units are
// case-sensitive. A leading minus sign is accepted so that negative values
// can be reported with their own code (E-CFG-NEGATIVE) by later checks.
func ParseLength(s string) (Length, error) {
	if len(s) < 2 {
		return Length{}, fmt.Errorf("invalid length %q: want a number followed by pt, mm, cm, in or em", s)
	}
	num, unit := s[:len(s)-2], Unit(s[len(s)-2:])
	switch unit {
	case UnitPt, UnitMM, UnitCM, UnitIn, UnitEm:
	default:
		return Length{}, fmt.Errorf("invalid length %q: unit must be pt, mm, cm, in or em", s)
	}
	if !isDecimal(num) {
		return Length{}, fmt.Errorf("invalid length %q: want a number followed by pt, mm, cm, in or em", s)
	}
	v, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return Length{}, fmt.Errorf("invalid length %q: %v", s, err)
	}
	return Length{Value: v, Unit: unit}, nil
}

// isDecimal reports whether s is an optional minus sign, digits and at most
// one decimal point, with at least one digit. It rejects forms that
// strconv.ParseFloat accepts but a config file should not (exponents, hex,
// Inf, NaN, underscores).
func isDecimal(s string) bool {
	if len(s) > 0 && s[0] == '-' {
		s = s[1:]
	}
	digits, dots := 0, 0
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
			digits++
		case c == '.':
			dots++
		default:
			return false
		}
	}
	return digits > 0 && dots <= 1
}
