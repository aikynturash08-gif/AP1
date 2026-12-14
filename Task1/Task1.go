package main

import (
	"fmt"
	"strings"
)

type romanPair struct {
	val int
	sym string
}

var romanTable = []romanPair{
	{1000, "M"},
	{900, "CM"},
	{500, "D"},
	{400, "CD"},
	{100, "C"},
	{90, "XC"},
	{50, "L"},
	{40, "XL"},
	{10, "X"},
	{9, "IX"},
	{5, "V"},
	{4, "IV"},
	{1, "I"},
}

func ToRoman(n int) (string, error) {
	if n < 1 || n > 3999 {
		return "", fmt.Errorf("%d is out of range 1-3999", n)
	}
	var b strings.Builder
	for _, item := range romanTable {
		for n >= item.val {
			b.WriteString(item.sym)
			n -= item.val
		}
	}
	return b.String(), nil
}

func romanDigitValue(r rune) (int, bool) {
	switch r {
	case 'I':
		return 1, true
	case 'V':
		return 5, true
	case 'X':
		return 10, true
	case 'L':
		return 50, true
	case 'C':
		return 100, true
	case 'D':
		return 500, true
	case 'M':
		return 1000, true
	default:
		return 0, false
	}
}

func FromRoman(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("%q is not a valid Roman numeral", s)
	}

	runes := []rune(s)
	vals := make([]int, len(runes))
	for i, r := range runes {
		v, ok := romanDigitValue(r)
		if !ok {
			return 0, fmt.Errorf("invalid symbol '%c' in %q", r, s)
		}
		vals[i] = v
	}

	total := 0
	for i := 0; i < len(vals); i++ {
		if i+1 < len(vals) && vals[i] < vals[i+1] {
			total += vals[i+1] - vals[i]
			i++
		} else {
			total += vals[i]
		}
	}

	canonical, err := ToRoman(total)
	if err != nil || canonical != s {
		return 0, fmt.Errorf("%q is not a valid Roman numeral", s)
	}

	return total, nil
}

func main() {
	for _, n := range []int{1994, 2026, 3999} {
		res, err := ToRoman(n)
		if err != nil {
			fmt.Printf("ToRoman(%d) -> error: %v\n", n, err)
		} else {
			fmt.Printf("ToRoman(%d) = %s\n", n, res)
		}
	}
	for _, n := range []int{0, 4000} {
		_, err := ToRoman(n)
		fmt.Printf("ToRoman(%d) -> error: %v\n", n, err)
	}

	res, err := FromRoman("MCMXCIV")
	if err == nil {
		fmt.Printf("FromRoman(\"MCMXCIV\") = %d\n", res)
	}
	for _, s := range []string{"", "IIII", "IC", "ABC"} {
		_, err := FromRoman(s)
		fmt.Printf("FromRoman(%q) -> error: %v\n", s, err)
	}

	for n := 1; n <= 3999; n++ {
		roman, err := ToRoman(n)
		if err != nil {
			panic(err)
		}
		back, err := FromRoman(roman)
		if err != nil || back != n {
			panic(fmt.Sprintf("mismatch at %d: got %d, err=%v", n, back, err))
		}
	}
	fmt.Println("round trip 1..3999: OK")
}
