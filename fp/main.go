package main

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
)

// Toy floating point: 1 sign bit, variable exponent bits, 2 fraction bits.
// Layout:  s  [exponent bits]  f1 f0
//
// E == 0:    denormalized  →  (-1)^s * 2^(1-bias) * 0.f1f0
// E >= 1:    normalized    →  (-1)^s * 2^(E-bias) * 1.f1f0

type fp struct {
	sign, exp, frac uint8
}

type format struct {
	bias    int
	expBits int
}

func (f format) bitsHeader() string {
	return "s " + strings.Repeat("e", f.expBits) + " ff"
}

var fp5 = format{bias: 1, expBits: 2}
var fp6 = format{bias: 3, expBits: 3}

var patterns5 = []fp{
	{0, 0b00, 0b00}, {0, 0b00, 0b01}, {0, 0b00, 0b10}, {0, 0b00, 0b11},
	{0, 0b01, 0b00}, {0, 0b01, 0b01}, {0, 0b01, 0b10}, {0, 0b01, 0b11},
	{0, 0b10, 0b00}, {0, 0b10, 0b01}, {0, 0b10, 0b10}, {0, 0b10, 0b11},
	{0, 0b11, 0b00}, {0, 0b11, 0b01}, {0, 0b11, 0b10}, {0, 0b11, 0b11},
	{1, 0b00, 0b00}, {1, 0b00, 0b01}, {1, 0b00, 0b10}, {1, 0b00, 0b11},
	{1, 0b01, 0b00}, {1, 0b01, 0b01}, {1, 0b01, 0b10}, {1, 0b01, 0b11},
	{1, 0b10, 0b00}, {1, 0b10, 0b01}, {1, 0b10, 0b10}, {1, 0b10, 0b11},
	{1, 0b11, 0b00}, {1, 0b11, 0b01}, {1, 0b11, 0b10}, {1, 0b11, 0b11},
}

var patterns6 = []fp{
	{0, 0b000, 0b00}, {0, 0b000, 0b01}, {0, 0b000, 0b10}, {0, 0b000, 0b11},
	{0, 0b001, 0b00}, {0, 0b001, 0b01}, {0, 0b001, 0b10}, {0, 0b001, 0b11},
	{0, 0b010, 0b00}, {0, 0b010, 0b01}, {0, 0b010, 0b10}, {0, 0b010, 0b11},
	{0, 0b011, 0b00}, {0, 0b011, 0b01}, {0, 0b011, 0b10}, {0, 0b011, 0b11},
	{0, 0b100, 0b00}, {0, 0b100, 0b01}, {0, 0b100, 0b10}, {0, 0b100, 0b11},
	{0, 0b101, 0b00}, {0, 0b101, 0b01}, {0, 0b101, 0b10}, {0, 0b101, 0b11},
	{0, 0b110, 0b00}, {0, 0b110, 0b01}, {0, 0b110, 0b10}, {0, 0b110, 0b11},
	{0, 0b111, 0b00}, {0, 0b111, 0b01}, {0, 0b111, 0b10}, {0, 0b111, 0b11},
	{1, 0b000, 0b00}, {1, 0b000, 0b01}, {1, 0b000, 0b10}, {1, 0b000, 0b11},
	{1, 0b001, 0b00}, {1, 0b001, 0b01}, {1, 0b001, 0b10}, {1, 0b001, 0b11},
	{1, 0b010, 0b00}, {1, 0b010, 0b01}, {1, 0b010, 0b10}, {1, 0b010, 0b11},
	{1, 0b011, 0b00}, {1, 0b011, 0b01}, {1, 0b011, 0b10}, {1, 0b011, 0b11},
	{1, 0b100, 0b00}, {1, 0b100, 0b01}, {1, 0b100, 0b10}, {1, 0b100, 0b11},
	{1, 0b101, 0b00}, {1, 0b101, 0b01}, {1, 0b101, 0b10}, {1, 0b101, 0b11},
	{1, 0b110, 0b00}, {1, 0b110, 0b01}, {1, 0b110, 0b10}, {1, 0b110, 0b11},
	{1, 0b111, 0b00}, {1, 0b111, 0b01}, {1, 0b111, 0b10}, {1, 0b111, 0b11},
}

func decode(p fp, f format, subnormals bool) float64 {
	signFactor := math.Pow(-1, float64(p.sign))
	if p.exp == 0 {
		if !subnormals {
			// No subnormals: treat E=0 as normalized with exponent 0-bias.
			return signFactor * math.Pow(2, float64(-f.bias)) * (1.0 + float64(p.frac)/4.0)
		}
		// Subnormal: implicit leading 0, exponent fixed at 1-bias.
		return signFactor * math.Pow(2, float64(1-f.bias)) * (float64(p.frac) / 4.0)
	}
	// Normalized: implicit leading 1.
	return signFactor * math.Pow(2, float64(int(p.exp)-f.bias)) * (1.0 + float64(p.frac)/4.0)
}

func ulp(p fp, f format, subnormals bool) float64 {
	if p.exp == 0 {
		if !subnormals {
			return math.Pow(2, float64(-f.bias)) / 4.0
		}
		return math.Pow(2, float64(1-f.bias)) / 4.0
	}
	return math.Pow(2, float64(int(p.exp)-f.bias)) / 4.0
}

func buildRow(p fp, f format, subnormals bool) table.Row {
	bitsStr := fmt.Sprintf("%b %0*b %02b", p.sign, f.expBits, p.exp, p.frac)
	signStr := fmt.Sprintf("%b", p.sign)
	expStr := fmt.Sprintf("%0*b", f.expBits, p.exp)

	var fracStr, sigStr string
	isSubnormalRow := p.exp == 0 && subnormals
	fracStr = fmt.Sprintf("%02b", p.frac)
	if isSubnormalRow {
		sigStr = fmt.Sprintf("0.%02b", p.frac)
	} else {
		sigStr = fmt.Sprintf("1.%02b", p.frac)
	}

	row := table.Row{bitsStr, signStr, expStr, fracStr, sigStr, fmt.Sprintf("%g", decode(p, f, subnormals))}
	if subnormals {
		subnormalStr := ""
		if p.exp == 0 {
			subnormalStr = "yes"
		}
		row = append(row, subnormalStr)
	}
	row = append(row, fmt.Sprintf("%g", ulp(p, f, subnormals)))
	return row
}

func renderTable(patterns []fp, f format, subnormals bool) {
	sorted := make([]fp, len(patterns))
	copy(sorted, patterns)
	sort.Slice(sorted, func(i, j int) bool {
		return decode(sorted[i], f, subnormals) < decode(sorted[j], f, subnormals)
	})

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleLight)
	header := table.Row{"#", f.bitsHeader(), "sign", "exponent", "fraction", "significand", "value"}
	if subnormals {
		header = append(header, "subnormal")
	}
	header = append(header, "ULP")
	t.AppendHeader(header)
	for i, p := range sorted {
		t.AppendRow(append(table.Row{i + 1}, buildRow(p, f, subnormals)...))
	}
	t.Render()
}

func fractionTermination() {
	gcd := func(a, b int) int {
		for b != 0 {
			a, b = b, a%b
		}
		return a
	}

	primeFactors := func(n int) []int {
		var factors []int
		for d := 2; d*d <= n; d++ {
			if n%d == 0 {
				factors = append(factors, d)
				for n%d == 0 {
					n /= d
				}
			}
		}
		if n > 1 {
			factors = append(factors, n)
		}
		return factors
	}

	subsetOf := func(small, large []int) bool {
		set := map[int]bool{}
		for _, f := range large {
			set[f] = true
		}
		for _, f := range small {
			if !set[f] {
				return false
			}
		}
		return true
	}

	formatFactors := func(factors []int) string {
		parts := make([]string, len(factors))
		for i, f := range factors {
			parts[i] = fmt.Sprintf("%d", f)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}

	yesNo := func(b bool) string {
		if b {
			return "yes"
		}
		return "no"
	}

	type fraction struct{ p, q int }
	fractions := []fraction{
		{1, 2}, {2, 4}, {5, 10}, {3, 6},
		{1, 5}, {2, 10}, {4, 20},
		{1, 3}, {4, 6}, {6, 9}, {1, 7}, {1, 9},
	}

	base10Factors := primeFactors(10)
	base2Factors := primeFactors(2)

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleLight)
	t.AppendHeader(table.Row{
		"fraction", "reduced denom", "denom factors",
		fmt.Sprintf("base 10 %s", formatFactors(base10Factors)),
		fmt.Sprintf("base 2 %s", formatFactors(base2Factors)),
		"float32 value",
	})

	for _, f := range fractions {
		g := gcd(f.p, f.q)
		rq := f.q / g
		df := primeFactors(rq)
		val := float32(f.p) / float32(f.q)
		t.AppendRow(table.Row{
			fmt.Sprintf("%d/%d", f.p, f.q),
			fmt.Sprintf("%d", rq),
			formatFactors(df),
			yesNo(subsetOf(df, base10Factors)),
			yesNo(subsetOf(df, base2Factors)),
			fmt.Sprintf("%.8f", val),
		})
	}
	t.Render()
}

func float32Additions() {
	type addCase struct {
		a, b     float32
		expected string
	}
	cases := []addCase{
		{0.5, 0.5, "1.0"},
		{0.25, 0.75, "1.0"},
		{0.125, 0.875, "1.0"},
		{0.1, 0.1, "0.2"},
		{0.2, 0.2, "0.4"},
		{0.3, 0.3, "0.6"},
		{0.4, 0.4, "0.8"},
		{0.1, 0.2, "0.3"},
		{0.2, 0.4, "0.6"},
		{0.3, 0.4, "0.7"},
		{0.6, 0.1, "0.7"},
		{0.7, 0.1, "0.8"},
		{0.1, 0.3, "0.4"},
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleLight)
	t.AppendHeader(table.Row{"a", "b", "expected", "float32 result", "error"})

	for _, c := range cases {
		result := c.a + c.b
		expected, _ := strconv.ParseFloat(c.expected, 64)
		diff := float64(result) - expected
		errStr := fmt.Sprintf("%+.10f", diff)
		if diff == 0 {
			errStr = "0"
		}
		t.AppendRow(table.Row{
			fmt.Sprintf("%g", c.a),
			fmt.Sprintf("%g", c.b),
			c.expected,
			fmt.Sprintf("%.10f", result),
			errStr,
		})
	}
	t.Render()
}

func bankExample() {
	balances := []float32{100, 1_000, 10_000, 100_000, 1_000_000, 10_000_000, 100_000_000}
	cent := float32(0.01)

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleLight)
	t.AppendHeader(table.Row{"balance (kr)", "add (kr)", "ULP at balance", "result (kr)"})

	for _, bal := range balances {
		result := bal + cent
		bits := math.Float32bits(bal)
		exp := int((bits>>23)&0xFF) - 127 - 23
		ulp := math.Pow(2, float64(exp))

		t.AppendRow(table.Row{
			fmt.Sprintf("%.2f kr", bal),
			fmt.Sprintf("%.2f kr", cent),
			fmt.Sprintf("%g", ulp),
			fmt.Sprintf("%.2f kr", result),
		})
	}
	t.Render()
}

func cumulativeAddition() {
	counts := []int{10, 100, 1_000, 10_000, 100_000, 1_000_000, 10_000_000}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleLight)
	t.AppendHeader(table.Row{"iterations", "expected", "float32 result", "float32 error", "float64 result", "float64 error", "big.Float result", "big.Float error", "big.Rat result", "big.Rat error"})

	fmtErr := func(err float64) string {
		s := strconv.FormatFloat(err, 'f', -1, 64)
		if err >= 0 {
			s = "+" + s
		}
		return s
	}

	const prec = 256
	tenth := new(big.Rat).SetFrac(big.NewInt(1), big.NewInt(10))
	tenthBF, _ := new(big.Float).SetPrec(prec).SetString("0.1")

	for _, n := range counts {
		var sum32 float32
		var sum64 float64
		sumRat := new(big.Rat)
		sumBF := new(big.Float).SetPrec(prec)
		for i := 0; i < n; i++ {
			sum32 += 0.1
			sum64 += 0.1
			sumRat.Add(sumRat, tenth)
			sumBF.Add(sumBF, tenthBF)
		}
		expected := float64(n) / 10.0
		expectedRat := new(big.Rat).SetFrac(big.NewInt(int64(n)), big.NewInt(10))
		errRat := new(big.Rat).Sub(sumRat, expectedRat)
		expectedBF := new(big.Float).SetPrec(prec).SetInt64(int64(n))
		expectedBF.Quo(expectedBF, new(big.Float).SetPrec(prec).SetInt64(10))
		errBF := new(big.Float).SetPrec(prec).Sub(sumBF, expectedBF)
		t.AppendRow(table.Row{
			fmt.Sprintf("%d", n),
			fmt.Sprintf("%.0f", expected),
			fmt.Sprintf("%.7f", sum32),
			fmtErr(float64(sum32) - expected),
			strconv.FormatFloat(sum64, 'f', -1, 64),
			fmtErr(sum64 - expected),
			sumBF.Text('f', 8),
			errBF.Text('e', 5),
			sumRat.FloatString(8),
			errRat.RatString(),
		})
	}
	t.Render()
}

func main() {
	fmt.Println("Table 1: 5-bit (1 sign, 2 exponent, 2 fraction, bias=1) — no subnormals")
	fmt.Println()
	renderTable(patterns5, fp5, false)

	fmt.Println()

	fmt.Println("Table 2: 5-bit (1 sign, 2 exponent, 2 fraction, bias=1) — with subnormals")
	fmt.Println()
	renderTable(patterns5, fp5, true)

	fmt.Println()
	fmt.Println("Table 3: float32 ULP issue: adding 0.1 to increasing magnitudes")
	fmt.Println()

	t3 := table.NewWriter()
	t3.SetOutputMirror(os.Stdout)
	t3.SetStyle(table.StyleLight)
	t3.AppendHeader(table.Row{"a", "b", "ULP at a", "float32(a+b)", "exact"})

	magnitudes := []float32{1, 10, 100, 1000, 10000, 100000, 1000000, 10000000, 100000000, 1000000000}
	addend := float32(0.1)
	for _, a := range magnitudes {
		result := a + addend
		bits := math.Float32bits(a)
		exp := int((bits>>23)&0xFF) - 127 - 23
		ulp := math.Pow(2, float64(exp))
		exact := float64(a) + float64(addend)
		t3.AppendRow(table.Row{
			fmt.Sprintf("%.0f", a),
			fmt.Sprintf("%g", addend),
			fmt.Sprintf("%g", ulp),
			fmt.Sprintf("%.4f", result),
			fmt.Sprintf("%.4f", exact),
		})
	}
	t3.Render()

	fmt.Println()
	fmt.Println("Table 4: bank account — adding 1 öre to increasing balances (SEK, float32)")
	fmt.Println()
	bankExample()

	fmt.Println()
	fmt.Println("Table 5: float32 addition errors (compared against mathematical expectation)")
	fmt.Println()
	float32Additions()

	fmt.Println()
	fmt.Println("Table 6: Fraction termination in base 10 and base 2")
	fmt.Println()
	fractionTermination()

	fmt.Println()
	fmt.Println("Table 7: cumulative addition of 0.1 — float32 vs float64")
	fmt.Println()
	cumulativeAddition()
}
