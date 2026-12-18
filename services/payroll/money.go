package payroll

import "strings"

// FormatCentavosToPesos returns the exact decimal string of an amount, such
// as "1234.50".
//
// The string is never grouped: a comma would corrupt the columns of a CSV
// file.
func FormatCentavosToPesos(cents Centavos) string {
	sign, pesos, fraction := splitCentavos(cents)

	return sign + pesos + "." + fraction
}

// FormatCentavosGrouped returns the exact string of an amount with the
// thousands grouped, such as "1,234.50".
//
// The grouping is applied with string operations, so no amount passes through
// a float.
func FormatCentavosGrouped(cents Centavos) string {
	sign, pesos, fraction := splitCentavos(cents)

	return sign + groupThousands(pesos) + "." + fraction
}

// splitCentavos divides an amount into its sign, pesos, and fraction.
func splitCentavos(cents Centavos) (string, string, string) {
	negative := cents < 0

	absolute := cents
	if negative {
		absolute = -absolute
	}

	sign := ""
	if negative {
		sign = "-"
	}

	return sign, formatInteger(int64(absolute / 100)), formatFraction(int64(absolute % 100))
}

// groupThousands groups the digits of an integer part in threes.
func groupThousands(digits string) string {
	if len(digits) <= 3 {
		return digits
	}

	var grouped strings.Builder

	head := len(digits) % 3
	if head > 0 {
		grouped.WriteString(digits[:head])
	}

	for index := head; index < len(digits); index += 3 {
		if grouped.Len() > 0 {
			grouped.WriteByte(',')
		}

		grouped.WriteString(digits[index : index+3])
	}

	return grouped.String()
}

// formatFraction writes the centavos of an amount with two digits.
func formatFraction(value int64) string {
	text := formatInteger(value)
	if len(text) < 2 {
		return "0" + text
	}

	return text
}

// formatInteger writes an integer.
func formatInteger(value int64) string {
	if value == 0 {
		return "0"
	}

	digits := make([]byte, 0, 20)
	for value > 0 {
		digits = append(digits, byte('0'+value%10))
		value /= 10
	}

	for left, right := 0, len(digits)-1; left < right; left, right = left+1, right-1 {
		digits[left], digits[right] = digits[right], digits[left]
	}

	return string(digits)
}
