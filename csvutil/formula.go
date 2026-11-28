// Package csvutil contains CSV helpers shared by the ChurchTools tools.
package csvutil

import "strings"

// FormulaPrefix is prepended to cells that spreadsheet programs would
// interpret as a formula (CSV/formula injection, OWASP).
const FormulaPrefix = "'"

// IsFormulaStart reports whether a cell would start a formula in Excel or
// LibreOffice Calc.
func IsFormulaStart(value string) bool {
	if value == "" {
		return false
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return true
	}
	return false
}

// EscapeFormula neutralises cells that would be evaluated as a formula.
func EscapeFormula(value string) string {
	if IsFormulaStart(value) {
		return FormulaPrefix + value
	}
	return value
}

// UnescapeFormula removes the prefix added by EscapeFormula on import.
func UnescapeFormula(value string) string {
	if strings.HasPrefix(value, FormulaPrefix) && IsFormulaStart(value[len(FormulaPrefix):]) {
		return value[len(FormulaPrefix):]
	}
	return value
}
