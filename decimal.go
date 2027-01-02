package udecimal

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
)

var (
	// defaultPrec is the default number of digits after the decimal point
	// if not specified
	defaultPrec uint8 = 19

	// maxPrec is the maximum number of digits after the decimal point
	maxPrec uint8 = 19

	// maxStrLen is the maximum length of a string that Parse and the text decoders accept, and of the string form of
	// a value that UnmarshalBinary accepts. It limits input only: arithmetic can produce a longer value, and String
	// and the encoders still write it. It bounds the CPU cost of parsing untrusted input into math/big, which grows
	// faster than the length. A number that long is unrealistic in financial systems, which this library is mainly
	// designed for.
	maxStrLen = 200
)

// pre-computed values
var pow10 = [39]u128{
	{lo: 1},                                  // 10^0
	{lo: 10},                                 // 10^1
	{lo: 1e2},                                // 10^2
	{lo: 1e3},                                // 10^3
	{lo: 1e4},                                // 10^4
	{lo: 1e5},                                // 10^5
	{lo: 1e6},                                // 10^6
	{lo: 1e7},                                // 10^7
	{lo: 1e8},                                // 10^8
	{lo: 1e9},                                // 10^9
	{lo: 1e10},                               // 10^10
	{lo: 1e11},                               // 10^11
	{lo: 1e12},                               // 10^12
	{lo: 1e13},                               // 10^13
	{lo: 1e14},                               // 10^14
	{lo: 1e15},                               // 10^15
	{lo: 1e16},                               // 10^16
	{lo: 1e17},                               // 10^17
	{lo: 1e18},                               // 10^18
	{lo: 1e19},                               // 10^19
	{lo: 7_766_279_631_452_241_920, hi: 5},   // 10^20
	{lo: 3_875_820_019_684_212_736, hi: 54},  // 10^21
	{lo: 1_864_712_049_423_024_128, hi: 542}, // 10^22
	{lo: 200_376_420_520_689_664, hi: 5_421}, // 10^23
	{lo: 2_003_764_205_206_896_640, hi: 54_210},                  // 10^24
	{lo: 1_590_897_978_359_414_784, hi: 542_101},                 // 10^25
	{lo: 15_908_979_783_594_147_840, hi: 5_421_010},              // 10^26
	{lo: 11_515_845_246_265_065_472, hi: 54_210_108},             // 10^27
	{lo: 4_477_988_020_393_345_024, hi: 542_101_086},             // 10^28
	{lo: 7_886_392_056_514_347_008, hi: 5_421_010_862},           // 10^29
	{lo: 5_076_944_270_305_263_616, hi: 54_210_108_624},          // 10^30
	{lo: 1_387_595_455_563_353_2928, hi: 542_101_086_242},        // 10^31
	{lo: 9_632_337_040_368_467_968, hi: 5_421_010_862_427},       // 10^32
	{lo: 4_089_650_035_136_921_600, hi: 54_210_108_624_275},      // 10^33
	{lo: 4_003_012_203_950_112_768, hi: 542_101_086_242_752},     // 10^34
	{lo: 3_136_633_892_082_024_448, hi: 5_421_010_862_427_522},   // 10^35
	{lo: 12_919_594_847_110_692_864, hi: 54_210_108_624_275_221}, // 10^36
	{lo: 68_739_955_140_067_328, hi: 542_101_086_242_752_217},    // 10^37
	{lo: 687_399_551_400_673_280, hi: 5_421_010_862_427_522_170}, // 10^38
}

var pow10Big = [20]*big.Int{
	big.NewInt(1),        // 10^0
	big.NewInt(10),       // 10^1
	big.NewInt(1e2),      // 10^2
	big.NewInt(1e3),      // 10^3
	big.NewInt(1e4),      // 10^4
	big.NewInt(1e5),      // 10^5
	big.NewInt(1e6),      // 10^6
	big.NewInt(1e7),      // 10^7
	big.NewInt(1e8),      // 10^8
	big.NewInt(1e9),      // 10^9
	big.NewInt(1e10),     // 10^10
	big.NewInt(1e11),     // 10^11
	big.NewInt(1e12),     // 10^12
	big.NewInt(1e13),     // 10^13
	big.NewInt(1e14),     // 10^14
	big.NewInt(1e15),     // 10^15
	big.NewInt(1e16),     // 10^16
	big.NewInt(1e17),     // 10^17
	big.NewInt(1e18),     // 10^18
	pow10[19].ToBigInt(), // 10^19
}

var (
	errOverflow = fmt.Errorf("overflow")

	// ErrPrecOutOfRange is returned when the decimal precision is greater than the default precision
	// default precision can be configured using SetDefaultPrecision, and its value is up to 19
	ErrPrecOutOfRange = fmt.Errorf("precision out of range: more decimal places than the default precision")

	// ErrEmptyString is returned when the input string is empty
	ErrEmptyString = fmt.Errorf("can't parse empty string")

	// ErrMaxStrLen is returned when the input string is longer than 200 characters.
	// A number that long is unrealistic in financial systems, which this library is mainly designed for.
	ErrMaxStrLen = fmt.Errorf("string input exceeds maximum length %d", maxStrLen)

	// ErrInvalidFormat is returned when the input string is not in the correct format
	// It doesn't support scientific notation, such as 1e-2, 1.23e4, etc.
	ErrInvalidFormat = fmt.Errorf("invalid format")

	// ErrDivideByZero is returned when dividing by zero
	ErrDivideByZero = fmt.Errorf("can't divide by zero")

	// ErrSqrtNegative is returned when calculating square root of negative number
	ErrSqrtNegative = fmt.Errorf("can't calculate square root of negative number")

	// ErrInvalidBinaryData is returned when unmarshalling invalid binary data
	// The binary data should follow the format as described in MarshalBinary,
	// and hold a value whose string form is at most 200 characters, the same limit as Parse.
	ErrInvalidBinaryData = fmt.Errorf("invalid binary data")

	// ErrBinaryTooLarge is returned by MarshalBinary and AppendBinary when the encoded value would be longer than
	// 255 bytes, the most its 1-byte length field can hold. This happens for coefficients of about 600 digits or more.
	ErrBinaryTooLarge = fmt.Errorf("value is too large for the binary format")

	// ErrZeroPowNegative is returned when raising zero to a negative power
	ErrZeroPowNegative = fmt.Errorf("can't raise zero to a negative power")

	// ErrExponentTooLarge is returned when the exponent is too large and becomes impractical.
	ErrExponentTooLarge = fmt.Errorf("exponent is too large. Must be less than or equal math.MaxInt32")

	// ErrIntPartOverflow is returned when the integer part of the decimal is too large to fit in int64
	ErrIntPartOverflow = fmt.Errorf("integer part is too large to fit in int64")
)

var (
	Zero    = Decimal{}
	One     = MustFromInt64(1, 0)
	oneUnit = MustFromUint64(1, 19)
)

// Decimal represents a fixed-point decimal number.
// The number is represented as a struct with three fields: coef, neg, and prec.
//
//   - coef: the coefficient of the decimal number
//   - neg: true if the number is negative
//   - prec: the number of digits after the decimal point (0 to 19)
//
// Decimal numbers are immutable and can be used in arithmetic operations such as addition, subtraction, multiplication, and division.
type Decimal struct {
	coef bint
	neg  bool // true if number is negative
	prec uint8
}

// SetDefaultPrecision changes the default precision for decimal numbers in the package.
// Max precision is 19 and is also default.
//
// This function is particularly useful when you want to have your precision of the deicmal smaller than 19
// across the whole application. It should be called only once at the beginning of your application
//
// Panics if the new precision is greater than 19 (maxPrec) or new precision is 0
func SetDefaultPrecision(prec uint8) {
	if prec > maxPrec {
		panic(fmt.Sprintf("precision out of range. Only allow maximum %d digits after the decimal points", maxPrec))
	}

	if prec == 0 {
		panic("prec must be greater than 0")
	}

	defaultPrec = prec
}

// NewFromHiLo returns a decimal from 128-bit unsigned integer (hi,lo)
func NewFromHiLo(neg bool, hi uint64, lo uint64, prec uint8) (Decimal, error) {
	if prec > defaultPrec {
		return Decimal{}, ErrPrecOutOfRange
	}

	coef := u128{hi: hi, lo: lo}
	return newDecimal(neg, bintFromU128(coef), prec), nil
}

// newDecimal return the decimal.
// This function should be used internally to create a new decimal
// to ensure the Zero value is consistent and avoid unexpected cases.
func newDecimal(neg bool, coef bint, prec uint8) Decimal {
	if coef.IsZero() {
		// make Zero consistent and avoid unexpected cases, such as:
		// - coef = 0 and neg is true
		// - coef = 0 and prec != 0
		// These cases results in incorrect comparison between zero values
		return Zero
	}

	return Decimal{neg: neg, coef: coef, prec: prec}
}

// NewFromUint64 returns a decimal which equals to coef / 10^prec and coef is an uint64
// Trailing zeros wll be removed and the prec will also be adjusted
func NewFromUint64(coef uint64, prec uint8) (Decimal, error) {
	if prec > defaultPrec {
		return Decimal{}, ErrPrecOutOfRange
	}

	return newDecimal(false, bintFromU64(coef), prec), nil
}

// MustFromUint64 similars to NewFromUint64, but panics instead of returning error
func MustFromUint64(coef uint64, prec uint8) Decimal {
	d, err := NewFromUint64(coef, prec)
	if err != nil {
		panic(err)
	}

	return d
}

// NewFromInt64 returns a decimal which equals to coef / 10^prec and coef is an int64.
// Trailing zeros wll be removed and the prec will also be adjusted
func NewFromInt64(coef int64, prec uint8) (Decimal, error) {
	var neg bool
	if coef < 0 {
		neg = true
		coef = -coef
	}

	if prec > defaultPrec {
		return Decimal{}, ErrPrecOutOfRange
	}

	// -math.MinInt64 overflows to math.MinInt64. Converting it to uint64 gives 2^63, the correct magnitude.
	//nolint:gosec // coef is either non-negative or math.MinInt64, and both convert to the correct magnitude
	return newDecimal(neg, bintFromU64(uint64(coef)), prec), nil
}

// MustFromInt64 similars to NewFromInt64, but panics instead of returning error
func MustFromInt64(coef int64, prec uint8) Decimal {
	d, err := NewFromInt64(coef, prec)
	if err != nil {
		panic(err)
	}

	return d
}

// NewFromFloat64 returns a decimal from float64.
//
// **NOTE**: you'll expect to lose some precision for this method due to FormatFloat. See: https://github.com/golang/go/issues/29491
//
// This method is only suitable for small numbers with low precision. e.g. 1.0001, 0.0001, -123.456, -1000000.123456.
// You should avoid using this method if your input number has high precision.
//
// Returns error when:
//  1. f is NaN or Inf
//  2. error when parsing float to string and then to decimal
func NewFromFloat64(f float64) (Decimal, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return Decimal{}, fmt.Errorf("%w: can't parse float '%v' to Decimal", ErrInvalidFormat, f)
	}

	s := strconv.FormatFloat(f, 'f', -1, 64)
	d, err := Parse(s)
	if err != nil {
		return Decimal{}, fmt.Errorf("can't parse float: %w", err)
	}

	return d, nil
}

// MustFromFloat64 similars to NewFromFloat64, but panics instead of returning error
func MustFromFloat64(f float64) Decimal {
	d, err := NewFromFloat64(f)
	if err != nil {
		panic(err)
	}

	return d
}

// Int64 returns the integer part of the decimal.
// It returns [ErrIntPartOverflow] if the integer part is less than [math.MinInt64] or greater than [math.MaxInt64].
func (d Decimal) Int64() (int64, error) {
	d1 := d.Trunc(0)

	// The int64 range is [-2^63, 2^63-1], so the maximum magnitude of a negative value is larger by 1.
	// e.g. -9223372036854775808 fits in int64, 9223372036854775808 overflows
	limit := uint64(math.MaxInt64)
	if d1.neg {
		limit++
	}

	if d1.coef.overflow() || d1.coef.u128.Cmp64(limit) > 0 {
		return 0, ErrIntPartOverflow
	}

	// A magnitude of 2^63 converts to math.MinInt64, and negating math.MinInt64 overflows to the same value.
	//nolint:gosec // lo is at most 2^63, and 2^63 converts to math.MinInt64 as explained above
	int64Part := int64(d1.coef.u128.lo)
	if d1.neg {
		int64Part = -int64Part
	}

	return int64Part, nil
}

// maxExactFloat64Int is the largest n for which float64 stores every integer from 0 to n exactly.
// It is 2^53 because a float64 has 53 significant bits: 52 stored bits and an implicit leading 1.
//
//	e.g. 2^53 + 1 = 9007199254740993 is rounded to 9007199254740992
const maxExactFloat64Int = 1 << 53

// InexactFloat64 returns the float64 representation of the decimal.
// The result may not be 100% accurate due to the limitation of float64 (less decimal precision).
//
// Caution: this method will not return the exact number if the decimal is too large.
//
//	e.g. 123456789012345678901234567890123456789.9999999999999999999 -> 123456789012345680000000000000000000000
func (d Decimal) InexactFloat64() float64 {
	// Fast path: d = coef / 10^prec, e.g. 1.234 = 1234 / 1000
	// float64 stores coef exactly up to 2^53, and 10^prec exactly for every prec (0 to 19). Dividing two exact
	// values returns the same float64 as parsing d.String(), without allocating the string.
	if !d.coef.overflow() && d.coef.u128.Cmp64(maxExactFloat64Int) <= 0 {
		f := float64(d.coef.u128.lo) / float64(pow10[d.prec].lo)
		if d.neg {
			return -f
		}
		return f
	}

	// Slow path: coef is greater than 2^53 and can be rounded before the division, so parse the string instead.
	//   e.g. 90071992547409.93: 9007199254740993 / 100 returns 90071992547409.92, parsing returns 90071992547409.94
	f, _ := strconv.ParseFloat(d.String(), 64)
	return f
}

// ToHiLo returns the internal representation of the decimal.
func (d Decimal) ToHiLo() (neg bool, hi uint64, lo uint64, prec uint8, ok bool) {
	if d.coef.bigInt != nil {
		return
	}
	return d.neg, d.coef.u128.hi, d.coef.u128.lo, d.prec, true
}

// Parse parses a number in string to a decimal.
// The string must be in the format of: [+-]d{1,19}[.d{1,19}]
//
// Returns error if:
//  1. empty/invalid string
//  2. the number has more than 19 digits after the decimal point
//  3. string length exceeds maxStrLen (which is 200 characters. See [ErrMaxStrLen] for more details)
func Parse(s string) (Decimal, error) {
	return parseBytes(unsafeStringToBytes(s))
}

func parseBytes(b []byte) (Decimal, error) {
	neg, bint, prec, err := parseBint(b)
	if err != nil {
		return Decimal{}, err
	}

	return newDecimal(neg, bint, prec), nil
}

// MustParse similars to Parse, but pacnis instead of returning error.
func MustParse(s string) Decimal {
	d, err := Parse(s)
	if err != nil {
		panic(err)
	}

	return d
}

// Add returns d + e
func (d Decimal) Add(e Decimal) Decimal {
	dcoef, ecoef := d.coef, e.coef

	var (
		prec uint8
	)

	switch {
	case d.prec == e.prec:
		prec = d.prec
	case d.prec > e.prec:
		prec = d.prec
		ecoef = ecoef.Mul(bintFromU128(pow10[d.prec-e.prec]))
	case d.prec < e.prec:
		prec = e.prec
		dcoef = dcoef.Mul(bintFromU128(pow10[e.prec-d.prec]))
	}

	if d.neg == e.neg {
		return newDecimal(d.neg, dcoef.Add(ecoef), prec)
	}

	// different sign
	switch dcoef.Cmp(ecoef) {
	case 1:
		// dcoef > ecoef, subtract can't overflow
		coef, _ := dcoef.Sub(ecoef)
		return newDecimal(d.neg, coef, prec)
	default:
		// dcoef <= ecoef
		coef, _ := ecoef.Sub(dcoef)
		return newDecimal(e.neg, coef, prec)
	}
}

// Add64 returns d + e where e is a uint64
func (d Decimal) Add64(e uint64) Decimal {
	ecoef := bintFromU64(e).Mul(bintFromU128(pow10[d.prec]))

	if d.neg {
		var (
			dcoef bint
			neg   bool
		)

		if d.coef.GT(ecoef) {
			// can ignore the error as we already check if dcoef > ecoef
			dcoef, _ = d.coef.Sub(ecoef)
			neg = true
		} else {
			dcoef, _ = ecoef.Sub(d.coef)
			neg = false
		}

		return newDecimal(neg, dcoef, d.prec)
	}

	dcoef := d.coef.Add(ecoef)
	return newDecimal(false, dcoef, d.prec)
}

// Sub returns d - e
func (d Decimal) Sub(e Decimal) Decimal {
	dcoef, ecoef := d.coef, e.coef

	var (
		prec uint8
	)

	switch {
	case d.prec == e.prec:
		prec = d.prec
	case d.prec > e.prec:
		prec = d.prec
		ecoef = ecoef.Mul(bintFromU128(pow10[d.prec-e.prec]))
	case d.prec < e.prec:
		prec = e.prec
		dcoef = dcoef.Mul(bintFromU128(pow10[e.prec-d.prec]))
	}

	if d.neg != e.neg {
		// different sign
		coef := dcoef.Add(ecoef)
		return newDecimal(d.neg, coef, prec)
	}

	// same sign
	switch dcoef.Cmp(ecoef) {
	case 1:
		// dcoef > ecoef, subtract can't overflow
		coef, _ := dcoef.Sub(ecoef)
		return newDecimal(d.neg, coef, prec)
	default:
		// dcoef <= ecoef
		coef, _ := ecoef.Sub(dcoef)
		return newDecimal(!d.neg, coef, prec)
	}
}

// Sub64 returns d - e where e is a uint64
func (d Decimal) Sub64(e uint64) Decimal {
	ecoef := bintFromU64(e).Mul(bintFromU128(pow10[d.prec]))

	if !d.neg {
		var (
			dcoef bint
			neg   bool
		)

		if d.coef.GT(ecoef) {
			// dcoef > ecoef, subtract can't overflow
			dcoef, _ = d.coef.Sub(ecoef)
			neg = false
		} else {
			dcoef, _ = ecoef.Sub(d.coef)
			neg = true
		}

		return newDecimal(neg, dcoef, d.prec)
	}

	return newDecimal(true, d.coef.Add(ecoef), d.prec)
}

// Mul returns d * e.
// The result will have at most defaultPrec digits after the decimal point.
func (d Decimal) Mul(e Decimal) Decimal {
	prec := d.prec + e.prec
	neg := d.neg != e.neg

	v, err := tryMulU128(d, e, neg, prec)
	if err == nil {
		return v
	}

	// overflow, try with *big.Int
	dBig := d.coef.GetBig()
	eBig := e.coef.GetBig()

	dBig.Mul(dBig, eBig)
	if prec <= defaultPrec {
		return newDecimal(neg, bintFromBigInt(dBig), prec)
	}

	q, _ := new(big.Int).QuoRem(dBig, pow10[prec-defaultPrec].ToBigInt(), new(big.Int))
	return newDecimal(neg, bintFromBigInt(q), defaultPrec)
}

func tryMulU128(d, e Decimal, neg bool, prec uint8) (Decimal, error) {
	if d.coef.overflow() || e.coef.overflow() {
		return Decimal{}, errOverflow
	}

	rcoef := d.coef.u128.MulToU256(e.coef.u128)
	if prec <= defaultPrec {
		if !rcoef.carry.IsZero() {
			return Decimal{}, errOverflow
		}

		coef := u128{hi: rcoef.hi, lo: rcoef.lo}
		return newDecimal(neg, bintFromU128(coef), prec), nil
	}

	q, _, err := rcoef.fastQuo(pow10[prec-defaultPrec])
	if err != nil {
		return Decimal{}, err
	}

	return newDecimal(neg, bintFromU128(q), defaultPrec), nil
}

// Mul64 returns d * e where e is a uint64.
// The result will have at most defaultPrec digits after the decimal point.
func (d Decimal) Mul64(v uint64) Decimal {
	if v == 0 {
		return Decimal{}
	}

	if v == 1 {
		return d
	}

	if !d.coef.overflow() {
		coef, err := d.coef.u128.Mul64(v)
		if err == nil {
			return newDecimal(d.neg, bintFromU128(coef), d.prec)
		}
	}

	// overflow, try with *big.Int
	dBig := d.coef.GetBig()
	dBig.Mul(dBig, new(big.Int).SetUint64(v))

	return newDecimal(d.neg, bintFromBigInt(dBig), d.prec)
}

// Div returns d / e.
// If the result has more than defaultPrec fraction digits, it will be truncated to defaultPrec digits.
//
// Returns divide by zero error when e is zero
func (d Decimal) Div(e Decimal) (Decimal, error) {
	if e.coef.IsZero() {
		return Decimal{}, ErrDivideByZero
	}

	neg := d.neg != e.neg

	q, err := tryDivU128(d, e, neg)
	if err == nil {
		return q, nil
	}

	// Need to multiply divident with factor
	// to make sure the total decimal number after the decimal point is defaultPrec
	factor := defaultPrec - (d.prec - e.prec)

	// overflow, try with *big.Int
	dBig := d.coef.GetBig()
	eBig := e.coef.GetBig()

	dBig.Mul(dBig, pow10[factor].ToBigInt())
	dBig.Div(dBig, eBig)
	return newDecimal(neg, bintFromBigInt(dBig), defaultPrec), nil
}

// MustDiv similar to Div, but panics instead of returning error
func (d Decimal) MustDiv(e Decimal) Decimal {
	v, err := d.Div(e)
	if err != nil {
		panic(err)
	}

	return v
}

func tryDivU128(d, e Decimal, neg bool) (Decimal, error) {
	if d.coef.overflow() || e.coef.overflow() {
		return Decimal{}, errOverflow
	}

	// Need to multiply divident with factor
	// to make sure the total decimal number after the decimal point is defaultPrec
	factor := defaultPrec - (d.prec - e.prec)

	d256 := d.coef.u128.MulToU256(pow10[factor])
	quo, _, err := d256.fastQuo(e.coef.u128)
	if err != nil {
		return Decimal{}, err
	}

	return newDecimal(neg, bintFromU128(quo), defaultPrec), nil
}

// Div64 returns d / e where e is a uint64.
// If the result has more than defaultPrec fraction digits, it will be truncated to defaultPrec digits.
//
// Returns divide by zero error when e is zero
func (d Decimal) Div64(v uint64) (Decimal, error) {
	if v == 0 {
		return Decimal{}, ErrDivideByZero
	}

	if v == 1 {
		return d, nil
	}

	if !d.coef.overflow() {
		d256 := d.coef.u128.MulToU256(pow10[defaultPrec-d.prec])
		quo, _, err := d256.div192by64(v)
		if err == nil {
			return newDecimal(d.neg, bintFromU128(quo), defaultPrec), nil
		}

		// overflow, try with *big.Int
	}

	// overflow, try with *big.Int
	dBig := d.coef.GetBig()
	dBig.Mul(dBig, pow10[defaultPrec-d.prec].ToBigInt())
	dBig.Div(dBig, new(big.Int).SetUint64(v))

	return newDecimal(d.neg, bintFromBigInt(dBig), defaultPrec), nil
}

// QuoRem returns q and r where
// - q = d / e and  q is an integer
// - r = d - q * e (r < e and r has the same sign as d)
//
// The implementation is similar to C's fmod function.
// Returns divide by zero error when e is zero
func (d Decimal) QuoRem(e Decimal) (Decimal, Decimal, error) {
	if e.coef.IsZero() {
		return Decimal{}, Decimal{}, ErrDivideByZero
	}

	q, r, err := tryQuoRemU128(d, e)
	if err == nil {
		return q, r, nil
	}

	factor := max(d.prec, e.prec)

	// overflow, try with *big.Int
	dBig := d.coef.GetBig()
	eBig := e.coef.GetBig()

	dBig.Mul(dBig, pow10[factor-d.prec].ToBigInt())
	eBig.Mul(eBig, pow10[factor-e.prec].ToBigInt())

	qBig, rBig := new(big.Int), new(big.Int)
	qBig.QuoRem(dBig, eBig, rBig)

	q = newDecimal(d.neg != e.neg, bintFromBigInt(qBig), 0)
	r = newDecimal(d.neg, bintFromBigInt(rBig), factor)
	return q, r, nil
}

// MustQuoRem similar to QuoRem, but panics instead of returning error
func (d Decimal) MustQuoRem(e Decimal) (Decimal, Decimal) {
	q, r, err := d.QuoRem(e)
	if err != nil {
		panic(err)
	}

	return q, r
}

func tryQuoRemU128(d, e Decimal) (Decimal, Decimal, error) {
	if d.coef.overflow() || e.coef.overflow() {
		return Decimal{}, Decimal{}, errOverflow
	}

	var (
		factor uint8
		d256   u256
		e128   u128
		err    error
	)

	if d.prec == e.prec {
		factor = d.prec
		d256 = u256{lo: d.coef.u128.lo, hi: d.coef.u128.hi}
		e128 = e.coef.u128
	} else {
		factor = max(d.prec, e.prec)
		d256 = d.coef.u128.MulToU256(pow10[factor-d.prec])

		// If divisor >= 2^128, we can't use fastQuo and have to fallback to big.Int
		e128, err = e.coef.u128.Mul(pow10[factor-e.prec])
		if err != nil {
			return Decimal{}, Decimal{}, err
		}
	}

	q1, r1, err := d256.fastQuo(e128)
	if err != nil {
		return Decimal{}, Decimal{}, err
	}

	q := newDecimal(d.neg != e.neg, bintFromU128(q1), 0)
	r := newDecimal(d.neg, bintFromU128(r1), factor)

	return q, r, nil
}

// Mod is similar to [Decimal.QuoRem] but only returns the remainder
func (d Decimal) Mod(e Decimal) (Decimal, error) {
	_, r, err := d.QuoRem(e)
	return r, err
}

// MustMod similar to Mod, but panics instead of returning error
func (d Decimal) MustMod(e Decimal) Decimal {
	_, r, err := d.QuoRem(e)
	if err != nil {
		panic(err)
	}

	return r
}

// Prec returns decimal precision as an integer
func (d Decimal) Prec() int {
	return int(d.prec)
}

// PrecUint returns decimal precision as uint8
// Useful when you want to use the precision
// in other functions like [Decimal.RoundBank] or [Decimal.Trunc] because they accept uint8
//
// Example:
//
//	u := MustParse("0.000001")
//	d := MustParse("123.4567891") // 123.4567891, prec = 7
//	d = d.Trunc(u.PrecUint()) // 123.456789
func (d Decimal) PrecUint() uint8 {
	return d.prec
}

// Cmp compares two decimals d,e and returns:
//
//	-1 if d < e
//	 0 if d == e
//	+1 if d > e
func (d Decimal) Cmp(e Decimal) int {
	if d.neg && !e.neg {
		return -1
	}

	if !d.neg && e.neg {
		return 1
	}

	// d.neg = e.neg
	if d.neg {
		// both are negative, return the opposite
		return -d.cmpDecSameSign(e)
	}

	return d.cmpDecSameSign(e)
}

// Equal reports whether the two decimals d and e are equal.
func (d Decimal) Equal(e Decimal) bool {
	return d.Cmp(e) == 0
}

// LessThan reports whether d < e.
func (d Decimal) LessThan(e Decimal) bool {
	return d.Cmp(e) == -1
}

// LessThanOrEqual reports whether d <= e.
func (d Decimal) LessThanOrEqual(e Decimal) bool {
	return d.Cmp(e) <= 0
}

// GreaterThan reports whether d > e.
func (d Decimal) GreaterThan(e Decimal) bool {
	return d.Cmp(e) == 1
}

// GreaterThanOrEqual reports whether d >= e.
func (d Decimal) GreaterThanOrEqual(e Decimal) bool {
	return d.Cmp(e) >= 0
}

// Max returns the maximum decimal from the list of decimals.
func Max(a Decimal, b ...Decimal) Decimal {
	result := a
	for _, v := range b {
		if v.GreaterThan(result) {
			result = v
		}
	}

	return result
}

// Min returns the minimum decimal from the list of decimals.
func Min(a Decimal, b ...Decimal) Decimal {
	result := a
	for _, v := range b {
		if v.LessThan(result) {
			result = v
		}
	}

	return result
}

// Avg returns the average of the decimals, i.e. their sum divided by the count.
// If the result has more than defaultPrec fraction digits, it will be truncated to defaultPrec digits,
// similar to Div.
func Avg(a Decimal, b ...Decimal) Decimal {
	sum := a
	for _, v := range b {
		sum = sum.Add(v)
	}

	// the count is at least 1, so Div64 always succeeds
	d, _ := sum.Div64(uint64(len(b) + 1))
	return d
}

// Parts returns the integer part and the fraction part of d,
// where whole = Trunc(0) and frac = d - whole.
// frac keeps the sign of d, so whole + frac == d.
//
// Examples:
//
//	Parts(123.456) = (123, 0.456)
//	Parts(-123.456) = (-123, -0.456)
func Parts(num Decimal) (whole, frac Decimal) {
	whole = num.Trunc(0)
	frac = num.Sub(whole)
	return whole, frac
}

func (d Decimal) cmpDecSameSign(e Decimal) int {
	result, err := tryCmpU128(d, e)
	if err == nil {
		return result
	}

	// overflow, fallback to big.Int
	dBig := d.coef.GetBig()
	eBig := e.coef.GetBig()

	if d.prec == e.prec {
		return dBig.Cmp(eBig)
	}

	if d.prec < e.prec {
		dBig.Mul(dBig, pow10[e.prec-d.prec].ToBigInt())
	} else {
		eBig.Mul(eBig, pow10[d.prec-e.prec].ToBigInt())
	}

	return dBig.Cmp(eBig)
}

func tryCmpU128(d, e Decimal) (int, error) {
	if d.coef.overflow() || e.coef.overflow() {
		return 0, errOverflow
	}

	if d.prec == e.prec {
		return d.coef.u128.Cmp(e.coef.u128), nil
	}

	// prec is different
	// e has more fraction digits
	if d.prec < e.prec {
		// d has more fraction digits
		d256 := d.coef.u128.MulToU256(pow10[e.prec-d.prec])
		return d256.cmp128(e.coef.u128), nil
	}

	// d has more fraction digits
	// we need to compare d with e * 10^(d.prec - e.prec)
	e256 := e.coef.u128.MulToU256(pow10[d.prec-e.prec])

	// remember to reverse the result because e256.cmp128(d.coef) returns the opposite
	return -e256.cmp128(d.coef.u128), nil
}

// Rescale returns the decimal with the new prec only if the new prec is greater than the current prec.
// Useful when you want to increase the prec of the decimal for display purposes.
//
// Example:
//
//	d := MustParse("123.456") // 123.456, prec = 3
//	d.rescale(5) // 123.45600, prec = 5
func (d Decimal) rescale(prec uint8) Decimal {
	dTrim := d.trimTrailingZeros()

	if prec > maxPrec {
		prec = maxPrec
	}

	if prec <= dTrim.prec {
		return dTrim
	}

	diff := prec - dTrim.prec
	coef := dTrim.coef.Mul(bintFromU128(pow10[diff]))

	// only this case we're not using  newDecimal to apply exact precision to zero value
	// this happens when calling StringFixed with 0: 0.StringFixed(5) -> "0.00000"
	// If we use newDecimal, the precision will always be 0, then 0.StringFixed(5) -> "0"
	return Decimal{neg: dTrim.neg, coef: coef, prec: prec}
}

// Neg returns -d
func (d Decimal) Neg() Decimal {
	return newDecimal(!d.neg, d.coef, d.prec)
}

// Abs returns |d|
func (d Decimal) Abs() Decimal {
	return newDecimal(false, d.coef, d.prec)
}

// CopySign returns a value with the magnitude of d and the sign of sign.
//
// Examples:
//
//	CopySign(10, 2) = 10
//	CopySign(10, -3) = -10
//	CopySign(-10, 2) = 10
//	CopySign(-10, -3) = -10
func (d Decimal) CopySign(sign Decimal) Decimal {
	if d.neg == sign.neg {
		return d
	}
	return d.Neg()
}

// Sign returns:
//
//	-1 if d < 0
//	 0 if d == 0
//	+1 if d > 0
func (d Decimal) Sign() int {
	// check this first
	// because we allow parsing "-0" into decimal, which results in d.neg = true and d.coef = 0
	if d.coef.IsZero() {
		return 0
	}

	if d.neg {
		return -1
	}

	return 1
}

// IsZero returns
//
//	true if d == 0
//	false if d != 0
func (d Decimal) IsZero() bool {
	return d.coef.IsZero()
}

// IsNeg returns
//
//	true if d < 0
//	false if d >= 0
func (d Decimal) IsNeg() bool {
	return d.neg && !d.coef.IsZero()
}

// IsPos returns
//
//	true if d > 0
//	false if d <= 0
func (d Decimal) IsPos() bool {
	return !d.neg && !d.coef.IsZero()
}

// RoundBank uses half up to even (banker's rounding) to round the decimal to the specified prec.
//
// Examples:
//
//	RoundBank(1.12345, 4) = 1.1234
//	RoundBank(1.12335, 4) = 1.1234
//	RoundBank(1.5, 0) = 2
//	RoundBank(-1.5, 0) = -2
func (d Decimal) RoundBank(prec uint8) Decimal {
	if prec >= d.prec {
		return d
	}

	factor := pow10[d.prec-prec]
	lo := factor.lo / 2

	if !d.coef.overflow() {
		var err error
		q, r := d.coef.u128.QuoRem64(factor.lo)
		if lo < r || (lo == r && q.lo%2 == 1) {
			q, err = q.Add64(1)
		}

		// no overflow, return the result
		if err == nil {
			return newDecimal(d.neg, bintFromU128(q), prec)
		}
	}

	// overflow, fallback to big.Int
	dBig := d.coef.GetBig()
	q, r := new(big.Int).QuoRem(dBig, factor.ToBigInt(), new(big.Int))

	loBig := new(big.Int).SetUint64(lo)
	if r.Cmp(loBig) > 0 || (r.Cmp(loBig) == 0 && q.Bit(0) == 1) {
		q.Add(q, bigOne)
	}

	return newDecimal(d.neg, bintFromBigInt(q), prec)
}

// RoundAwayFromZero rounds the decimal to the specified prec using AWAY FROM ZERO method (https://en.wikipedia.org/wiki/Rounding#Rounding_away_from_zero).
// If differs from HALF AWAY FROM ZERO in a way that the number is always rounded away from zero (or to infinity) no matter if is 0.5 or not.
// In other libraries or languages, this method is also known as ROUND_UP.
//
// Examples:
//
//	RoundAwayFromZero(1.12, 1) = 1.2
//	RoundAwayFromZero(1.15, 1) = 1.2
//	RoundAwayFromZero(-1.12, 1) = -1.2
//	RoundAwayFromZero(-1.15, 1) = -1.2
func (d Decimal) RoundAwayFromZero(prec uint8) Decimal {
	if prec >= d.prec {
		return d
	}

	factor := pow10[d.prec-prec]

	if !d.coef.overflow() {
		var err error
		q, r := d.coef.u128.QuoRem64(factor.lo)

		if r != 0 {
			q, err = q.Add64(1)
		}

		if err == nil {
			return newDecimal(d.neg, bintFromU128(q), prec)
		}
	}

	// overflow, fallback to big.Int
	dBig := d.coef.GetBig()
	q, r := new(big.Int).QuoRem(dBig, factor.ToBigInt(), new(big.Int))

	if r.Cmp(bigZero) != 0 {
		q.Add(q, bigOne)
	}

	return newDecimal(d.neg, bintFromBigInt(q), prec)
}

// RoundHAZ rounds the decimal to the specified prec using HALF AWAY FROM ZERO method (https://en.wikipedia.org/wiki/Rounding#Rounding_half_away_from_zero).
//
// Examples:
//
//	RoundHAZ(1.12345, 4) = 1.1235
//	RoundHAZ(1.12335, 4) = 1.1234
//	RoundHAZ(1.5, 0) = 2
//	RoundHAZ(-1.5, 0) = -2
func (d Decimal) RoundHAZ(prec uint8) Decimal {
	if prec >= d.prec {
		return d
	}

	// factor is a power of 10 with hi == 0 (max is 10^19),
	// so half can be computed with a single shift instead of a 128-bit division
	factor := pow10[d.prec-prec]
	half := u128{lo: factor.lo >> 1}

	if !d.coef.overflow() {
		var err error
		q, r := d.coef.u128.QuoRem64(factor.lo)
		if half.Cmp64(r) <= 0 {
			q, err = q.Add64(1)
		}

		if err == nil {
			return newDecimal(d.neg, bintFromU128(q), prec)
		}
	}

	// overflow, fallback to big.Int
	dBig := d.coef.GetBig()
	q, r := new(big.Int).QuoRem(dBig, factor.ToBigInt(), new(big.Int))

	loBig := half.ToBigInt()
	if r.Cmp(loBig) >= 0 {
		q.Add(q, bigOne)
	}

	return newDecimal(d.neg, bintFromBigInt(q), prec)
}

// RoundHTZ rounds the decimal to the specified prec using HALF TOWARD ZERO method (https://en.wikipedia.org/wiki/Rounding#Rounding_half_toward_zero).
//
// Examples:
//
//	RoundHTZ(1.12345, 4) = 1.1234
//	RoundHTZ(1.12335, 4) = 1.1233
//	RoundHTZ(1.5, 0) = 1
//	RoundHTZ(-1.5, 0) = -1
func (d Decimal) RoundHTZ(prec uint8) Decimal {
	if prec >= d.prec {
		return d
	}

	// factor is a power of 10 with hi == 0 (max is 10^19),
	// so half can be computed with a single shift instead of a 128-bit division
	factor := pow10[d.prec-prec]
	half := u128{lo: factor.lo >> 1}

	if !d.coef.overflow() {
		var err error
		q, r := d.coef.u128.QuoRem64(factor.lo)
		if half.Cmp64(r) < 0 {
			q, err = q.Add64(1)
		}

		if err == nil {
			return newDecimal(d.neg, bintFromU128(q), prec)
		}
	}

	// overflow, fallback to big.Int
	dBig := d.coef.GetBig()
	q, r := new(big.Int).QuoRem(dBig, factor.ToBigInt(), new(big.Int))

	loBig := half.ToBigInt()
	if r.Cmp(loBig) > 0 {
		q.Add(q, bigOne)
	}

	return newDecimal(d.neg, bintFromBigInt(q), prec)
}

// Floor returns the largest integer value less than or equal to d.
func (d Decimal) Floor() Decimal {
	if d.prec == 0 {
		return d
	}

	if !d.coef.overflow() {
		var err error
		q, r := d.coef.u128.QuoRem64(pow10[d.prec].lo)

		// add 1 if it's negative and there's a remainder, e.g. -1.5 -> -2
		if d.neg && r != 0 {
			q, err = q.Add64(1)
		}

		if err == nil {
			return newDecimal(d.neg, bintFromU128(q), 0)
		}
	}

	// overflow, fallback to big.Int
	dBig := d.coef.GetBig()
	q, r := new(big.Int).QuoRem(dBig, pow10[d.prec].ToBigInt(), new(big.Int))

	// add 1 if it's negative and there's a remainder, e.g. -1.5 -> -2
	if d.neg && r.Cmp(bigZero) != 0 {
		q.Add(q, bigOne)
	}

	return newDecimal(d.neg, bintFromBigInt(q), 0)
}

// Ceil returns the smallest integer value greater than or equal to d.
func (d Decimal) Ceil() Decimal {
	if d.prec == 0 {
		return d
	}

	if !d.coef.overflow() {
		var err error
		q, r := d.coef.u128.QuoRem64(pow10[d.prec].lo)

		// add 1 if it's positive and there's a remainder, e.g. 1.5 -> 2
		if !d.neg && r != 0 {
			q, err = q.Add64(1)
		}

		if err == nil {
			return newDecimal(d.neg, bintFromU128(q), 0)
		}
	}

	// overflow, fallback to big.Int
	dBig := d.coef.GetBig()
	q, r := new(big.Int).QuoRem(dBig, pow10[d.prec].ToBigInt(), new(big.Int))

	// add 1 if it's positive and there's a remainder, e.g. 1.5 -> 2
	if !d.neg && r.Cmp(bigZero) != 0 {
		q.Add(q, bigOne)
	}

	return newDecimal(d.neg, bintFromBigInt(q), 0)
}

// Trunc returns d after truncating the decimal to the specified prec.
//
// Examples:
//
//	Trunc(1.12345, 4) = 1.1234
//	Trunc(1.12335, 4) = 1.1233
func (d Decimal) Trunc(prec uint8) Decimal {
	if prec >= d.prec {
		return d
	}

	factor := pow10[d.prec-prec]

	if !d.coef.overflow() {
		q, _ := d.coef.u128.QuoRem64(factor.lo)
		return newDecimal(d.neg, bintFromU128(q), prec)
	}

	// overflow, fallback to big.Int
	dBig := d.coef.GetBig()
	q := new(big.Int).Quo(dBig, factor.ToBigInt())
	return newDecimal(d.neg, bintFromBigInt(q), prec)
}

func (d Decimal) trimTrailingZeros() Decimal {
	if d.coef.overflow() {
		zeros := trailingZerosBigInt(d.coef.bigInt)

		var (
			dBig = d.coef.GetBig()
			prec uint8
		)

		if zeros == 0 {
			return newDecimal(d.neg, bintFromBigInt(dBig), d.prec)
		}

		if zeros >= d.prec {
			dBig.Div(dBig, pow10[d.prec].ToBigInt())
			prec = 0
		} else {
			prec = d.prec - uint8(zeros)
			dBig.Div(dBig, pow10[zeros].ToBigInt())
		}

		return newDecimal(d.neg, bintFromBigInt(dBig), prec)
	}

	zeros := trailingZerosU128(d.coef.u128)
	if zeros == 0 {
		return newDecimal(d.neg, bintFromU128(d.coef.u128), d.prec)
	}

	var (
		coef u128
		prec uint8
	)

	if zeros >= d.prec {
		coef, _, _ = d.coef.u128.QuoRem(pow10[d.prec])
		prec = 0
	} else {
		prec = d.prec - zeros
		coef, _, _ = d.coef.u128.QuoRem(pow10[zeros])
	}

	d.coef = bintFromU128(coef)
	d.prec = prec
	return d
}

func trailingZerosBigInt(n *big.Int) uint8 {
	var (
		zeros uint8
		z, m  = new(big.Int), new(big.Int)
	)

	_, m = z.QuoRem(n, pow10Big[16], m)
	if m.Cmp(bigZero) == 0 {
		zeros += 16

		// shortcut because maxPrec = 19
		_, m = z.QuoRem(n, pow10Big[zeros+2], m)
		if m.Cmp(bigZero) == 0 {
			zeros += 2
		}

		_, m = z.QuoRem(n, pow10Big[zeros+1], m)
		if m.Cmp(bigZero) == 0 {
			zeros++
		}

		return zeros
	}

	_, m = z.QuoRem(n, pow10Big[8], m)
	if m.Cmp(bigZero) == 0 {
		zeros += 8
	}

	_, m = z.QuoRem(n, pow10Big[zeros+4], m)
	if m.Cmp(bigZero) == 0 {
		zeros += 4
	}

	_, m = z.QuoRem(n, pow10Big[zeros+2], m)
	if m.Cmp(bigZero) == 0 {
		zeros += 2
	}

	_, m = z.QuoRem(n, pow10Big[zeros+1], m)
	if m.Cmp(bigZero) == 0 {
		zeros++
	}

	return zeros
}

func trailingZerosU128(n u128) uint8 {
	var zeros uint8

	_, rem := n.QuoRem64(1e16)
	if rem == 0 {
		zeros += 16

		_, rem = n.QuoRem64(pow10[zeros+2].lo)
		if rem == 0 {
			zeros += 2
		}

		_, rem = n.QuoRem64(pow10[zeros+1].lo)
		if rem == 0 {
			zeros++
		}

		return zeros
	}

	_, rem = n.QuoRem64(1e8)
	if rem == 0 {
		zeros += 8
	}

	_, rem = n.QuoRem64(pow10[zeros+4].lo)
	if rem == 0 {
		zeros += 4
	}

	_, rem = n.QuoRem64(pow10[zeros+2].lo)
	if rem == 0 {
		zeros += 2
	}

	_, rem = n.QuoRem64(pow10[zeros+1].lo)
	if rem == 0 {
		zeros++
	}

	return zeros
}

// PowToIntPart raises the decimal d to the power of integer part of e (d^int(e)).
// This is useful when the exponent is an integer but stored in [Decimal].
//
// Returns error if:
//   - d is zero and e is a negative integer.
//   - |int(e)| > [math.MaxInt32] (because MaxInt32 is already ~2 billion, supporting more than that value is not practical and unnecessary).
//
// Special cases:
//   - 0^0 = 1
//   - 0^(any negative integer) results in [ErrZeroPowNegative]
//
// Examples:
//
//	PowToIntPart(0, 0) = 1
//	PowToIntPart(2, 0) = 1
//	PowToIntPart(0, 1) = 0
//	PowToIntPart(0, -1) results in an error
//	PowToIntPart(2.5, 2.6) = 2.5^2 = 6.25
//	PowToIntPart(2.5, -2.123) = 2.5^(-2) = 0.16
func (d Decimal) PowToIntPart(e Decimal) (Decimal, error) {
	eInt := e.Trunc(0)
	if d.coef.IsZero() && eInt.neg {
		return Decimal{}, ErrZeroPowNegative
	}

	if eInt.coef.overflow() || eInt.coef.u128.Cmp64(math.MaxInt32) > 0 {
		return Decimal{}, ErrExponentTooLarge
	}

	// convert eInt to int32
	var exponent int32

	//nolint:gosec // Can be safely converted to int32 because u128.lo is already checked to be less than math.MaxInt32
	exponent = int32(eInt.coef.u128.lo)

	if eInt.neg {
		exponent = -exponent
	}

	return d.PowInt32(exponent)
}

// Deprecated: Use [PowInt32] instead for correct handling of 0^0 and negative exponents.
// This function treats 0 raised to any power as 0, which may not align with mathematical conventions
// but is practical in certain cases. See: https://github.com/quagmt/udecimal/issues/25.
//
// PowInt raises the decimal d to the integer power e (d^e).
//
// Special cases:
//   - 0^e = 0 for any integer e
//   - d^0 = 1 for any decimal d ≠ 0
//
// Examples:
//
//	PowInt(0, 0)    = 0
//	PowInt(0, 1)    = 0
//	PowInt(0, -1)   = 0
//	PowInt(2, 0)    = 1
//	PowInt(2.5, 2)  = 6.25
//	PowInt(2.5, -2) = 0.16
func (d Decimal) PowInt(e int) Decimal {
	// check 0 first to avoid 0^0 = 1
	if d.coef.IsZero() {
		return Zero
	}

	if e == 0 {
		return One
	}

	if e == 1 {
		return d
	}

	// rescale fist to remove trailing zeros
	dTrim := d.trimTrailingZeros()

	if e < 0 {
		return dTrim.powIntInverse(-int64(e))
	}

	// e > 1 && d != 0
	q, err := dTrim.tryPowIntU128(int64(e))
	if err == nil {
		return q
	}

	if dTrim.powIsZero(int64(e)) {
		return Zero
	}

	// overflow, fallback to big.Int
	dBig := dTrim.coef.GetBig()

	var factor int64
	powPrecision := int64(dTrim.prec) * int64(e)
	if powPrecision >= int64(defaultPrec) {
		factor = powPrecision - int64(defaultPrec)
		powPrecision = int64(defaultPrec)
	}

	m := new(big.Int).Exp(bigTen, big.NewInt(factor), nil)
	dBig = new(big.Int).Exp(dBig, big.NewInt(int64(e)), nil)
	qBig := dBig.Quo(dBig, m)

	neg := d.neg
	if e%2 == 0 {
		neg = false
	}

	//nolint:gosec // powPrecision <= defaultPrec, so it's safe to convert to uint8
	return newDecimal(neg, bintFromBigInt(qBig), uint8(powPrecision))
}

// PowInt32 returns d raised to the power of e, where e is an int32.
//
// Returns:
//   - The result of d raised to the power of e.
//   - An error if d is zero and e is a negative integer.
//
// There is no limit on e: unless the result is 0, the exact power is computed before it is truncated, so a large e can
// take minutes and hundreds of MB. Limit e yourself if it comes from untrusted input.
//
// Special cases:
//   - 0^0 = 1
//   - 0^(any negative integer) results in [ErrZeroPowNegative]
//
// Examples:
//
//	PowInt32(0, 0) = 1
//	PowInt32(2, 0) = 1
//	PowInt32(0, 1) = 0
//	PowInt32(0, -1) results in an error
//	PowInt32(2.5, 2) = 6.25
//	PowInt32(2.5, -2) = 0.16
func (d Decimal) PowInt32(e int32) (Decimal, error) {
	// special case: 0 raised to a negative power
	if d.coef.IsZero() && e < 0 {
		return Decimal{}, ErrZeroPowNegative
	}

	if e == 0 {
		return One, nil
	}

	if e == 1 {
		return d, nil
	}

	// Rescale first to remove trailing zeros
	dTrim := d.trimTrailingZeros()

	if e < 0 {
		return dTrim.powIntInverse(-int64(e)), nil
	}

	// e > 1 && d != 0
	q, err := dTrim.tryPowIntU128(int64(e))
	if err == nil {
		return q, nil
	}

	if dTrim.powIsZero(int64(e)) {
		return Zero, nil
	}

	// overflow, fallback to big.Int
	dBig := dTrim.coef.GetBig()

	// int64, because prec * e can exceed math.MaxInt32, e.g. 0.01^1073741825 has 2147483650 decimal places
	var factor int64
	powPrecision := int64(dTrim.prec) * int64(e)
	if powPrecision >= int64(defaultPrec) {
		factor = powPrecision - int64(defaultPrec)
		powPrecision = int64(defaultPrec)
	}

	m := new(big.Int).Exp(bigTen, big.NewInt(factor), nil)
	dBig = new(big.Int).Exp(dBig, big.NewInt(int64(e)), nil)
	qBig := dBig.Quo(dBig, m)

	neg := d.neg
	if e%2 == 0 {
		neg = false
	}

	//nolint:gosec // powPrecision <= defaultPrec, so it's safe to convert to uint8
	return newDecimal(neg, bintFromBigInt(qBig), uint8(powPrecision)), nil
}

// powIsZero reports whether d^e is known to underflow to 0, i.e. |d^e| < 10^-defaultPrec, without computing d^e.
// It is conservative: if it returns false, d^e may still truncate to 0, and the caller must compute it.
//
// For example, 0.01^1073741825 = 10^-2147483650 underflows to 0, but computing it exactly takes a number with
// 2 billion digits.
//
// d and e must not be zero.
func (d Decimal) powIsZero(e int64) bool {
	// A Decimal keeps at most defaultPrec decimal places (19 in these examples), so d^e underflows to 0 if
	// |d^e| < 10^-19. Logarithms tell how small d^e is without computing it:
	//   1. Compute x, the exponent in |d^e| = 10^x, as x = e * log10(|d|).
	//   2. x is a float64, so it has a rounding error. Compute maxErr, the upper bound of that error.
	//   3. The true exponent is at most x + maxErr. If that is below -19, d^e underflows to 0.
	//
	//   e.g. 0.05^100: x = -130, maxErr = 0.000000000001 -> x + maxErr < -19 -> true
	//   e.g. 0.5^63:   x = -18.96                        -> x + maxErr > -19 -> false, the result is 10^-19

	// coef >= 2^128 and prec <= 19, so |d| > 3.4 * 10^19: d^-1 is already below 10^-19, and d^e > 1 if e > 0.
	if d.coef.overflow() {
		return e < 0
	}

	// Step 1: |d| = coef / 10^prec, so log10(|d|) = log10(coef) - prec.
	//   e.g. 0.05 = 5 / 10^2: log10(0.05) = 0.7 - 2 = -1.3, so 0.05^100 has x = 100 * -1.3 = -130
	coefLog := math.Log10(float64(d.coef.u128.hi)*(1<<64) + float64(d.coef.u128.lo))
	x := float64(e) * (coefLog - float64(d.prec))

	// Step 2: the error of coefLog is at most 1e-14. A float64 has about 16 significant digits, and the largest coefLog,
	// log10(2^128) = 38.53183944498959, has 2 of them before the decimal point and 14 after. A smaller coef has a
	// smaller error.
	//
	// x multiplies coefLog by e, which amplifies the error by e too:
	//   e.g. e = 100:     maxErr = 100 * 1e-14     = 0.000000000001
	//   e.g. e = 2*10^16: maxErr = 2*10^16 * 1e-14 = 200
	maxErr := math.Abs(float64(e)) * 1e-14

	// Step 3: comparing x alone with -19 can return true for a non-zero result:
	//   e.g. 0.9999999999999998^(2*10^16) = 0.018, so the true exponent is -1.7, but x = -36 (on amd64)
	//        x          = -36       < -19 -> true, wrong
	//        x + maxErr = -36 + 200 > -19 -> false, correct
	return x+maxErr < -float64(defaultPrec)
}

// powIntInverse returns d^(-e), with e > 0
func (d Decimal) powIntInverse(e int64) Decimal {
	q, err := d.tryInversePowIntU128(e)
	if err == nil {
		return q
	}

	if d.powIsZero(-e) {
		return Zero
	}

	// overflow, fallback to big.Int
	dBig := d.coef.GetBig()
	powPrecision := int64(d.prec) * e

	// d^(-e) = 10^(defaultPrec + e) / d^e (with defaultPrec digits after the decimal point)
	m := new(big.Int).Exp(bigTen, big.NewInt(powPrecision+int64(defaultPrec)), nil)
	dBig = new(big.Int).Exp(dBig, big.NewInt(e), nil)
	qBig := dBig.Quo(m, dBig)

	neg := d.neg
	if e%2 == 0 {
		neg = false
	}

	return newDecimal(neg, bintFromBigInt(qBig), defaultPrec)
}

func (d Decimal) tryPowIntU128(e int64) (Decimal, error) {
	if d.coef.overflow() {
		return Decimal{}, errOverflow
	}

	if d.coef.u128.hi != 0 && e >= 4 {
		// e >= 4 and u128.hi != 0 means the result will >= 2^256,
		// which we can't use fast division. So we need to use big.Int instead
		return Decimal{}, errOverflow
	}

	neg := d.neg
	if e%2 == 0 {
		neg = false
	}

	exponent := int64(d.prec) * e
	if exponent > int64(defaultPrec)+38 {
		// we can't do adjustment if exponent > defaultPrec + 38 (can't find pow10[exponent - defaultPrec])
		return Decimal{}, errOverflow
	}

	d256 := u256{lo: d.coef.u128.lo, hi: d.coef.u128.hi}
	result, err := d256.pow(e)
	if err != nil {
		return Decimal{}, err
	}

	// exponent <= defaultPrec, no need to adjust the result
	if exponent <= int64(defaultPrec) {
		if !result.carry.IsZero() {
			return Decimal{}, errOverflow
		}

		//nolint:gosec // exponent <= defaultPrec, so it's safe to convert to uint8
		return newDecimal(neg, bintFromU128(u128{hi: result.hi, lo: result.lo}), uint8(exponent)), nil
	}

	// exponent > defaultPrec, adjust the result to u128 by dividing it with 10^(exponent - defaultPrec)
	factor := exponent - int64(defaultPrec)
	q, _, err := result.fastQuo(pow10[factor]) // it's safe to use pow10[factor] as factor <= 38 (conditional check above)
	if err != nil {
		return Decimal{}, err
	}

	return newDecimal(neg, bintFromU128(q), defaultPrec), nil
}

func (d Decimal) tryInversePowIntU128(e int64) (Decimal, error) {
	if d.coef.overflow() {
		return Decimal{}, errOverflow
	}

	if d.coef.u128.hi != 0 && e >= 4 {
		// e >= 4 and u128.hi != 0 means the result will >= 2^256,
		// which we can't use fast division. So we need to use big.Int instead
		return Decimal{}, errOverflow
	}

	neg := d.neg
	if e%2 == 0 {
		neg = false
	}

	// d^(-e) = 10^(defaultPrec + d.prec * e) / (d.coef)^e (with defaultPrec digits after the decimal point)
	// let exponent = defaultPrec + d.prec * e and B = (d.coef)^e
	// --> d^(-e) = 10^exponent / B
	// Can only use fastQuo if 10^exponent < 2^256 and B < 2^128
	// --> defaultPrec + d.prec * e < log10(2) * 256 != 77
	//
	// Choose exponent <= 76 so if exponent > 38, it's safe to use 10^exponent = pow10[exponent - 38] * pow10[38]
	// as 0 < exponent - 38 <= 38 and max(pow10) = 10^38
	exponent := int64(d.prec)*e + int64(defaultPrec)
	if exponent > 76 {
		return Decimal{}, errOverflow
	}

	d256 := u256{lo: d.coef.u128.lo, hi: d.coef.u128.hi}
	result, err := d256.pow(e)
	if err != nil {
		return Decimal{}, err
	}

	if !result.carry.IsZero() {
		// can't use fastQuo to adjust result if result >= 2^128
		return Decimal{}, errOverflow
	}

	if exponent <= 38 {
		q, _, err := pow10[exponent].QuoRem(u128{hi: result.hi, lo: result.lo})
		if err != nil {
			return Decimal{}, err
		}

		return newDecimal(neg, bintFromU128(q), defaultPrec), nil
	}

	// exponent > 38 --> 10^exponent = pow10[exponent - 38] * pow10[38]
	a256 := pow10[exponent-38].MulToU256(pow10[38])
	q, _, err := a256.fastQuo(u128{hi: result.hi, lo: result.lo})
	if err != nil {
		return Decimal{}, err
	}

	return newDecimal(neg, bintFromU128(q), defaultPrec), nil
}

// Sqrt returns the square root of d using Newton-Raphson method. (https://en.wikipedia.org/wiki/Newton%27s_method)
// The result will have at most defaultPrec digits after the decimal point.
// Returns error if d < 0
//
// Examples:
//
//	Sqrt(4) = 2
//	Sqrt(2) = 1.4142135623730950488
func (d Decimal) Sqrt() (Decimal, error) {
	if d.neg {
		return Decimal{}, ErrSqrtNegative
	}

	if d.coef.IsZero() {
		return Zero, nil
	}

	if d.Cmp(One) == 0 {
		return One, nil
	}

	if !d.coef.overflow() {
		q, err := d.sqrtU128()
		if err == nil {
			return q, nil
		}
	}

	// overflow, fallback to big.Int
	dBig := d.coef.GetBig()
	factor := 2*defaultPrec - d.prec
	coef := dBig.Mul(dBig, pow10[factor].ToBigInt())
	return newDecimal(false, bintFromBigInt(coef.Sqrt(coef)), defaultPrec), nil
}

func (d Decimal) sqrtU128() (Decimal, error) {
	factor := 2*defaultPrec - d.prec

	coef := d.coef.u128.MulToU256(pow10[factor])
	if coef.carry.hi != 0 {
		return Decimal{}, errOverflow
	}

	//nolint:gosec // 0 <= coef.bitLen() < 256, so it's safe to convert to uint
	bitLen := uint(coef.bitLen())

	// initial guess = 2^((bitLen + 1) / 2) ≥ √coef
	x := one128.Lsh((bitLen + 1) / 2)

	// Newton-Raphson method
	for {
		// calculate x1 = (x + coef/x) / 2
		y, _, err := coef.fastQuo(x)
		if err != nil {
			return Decimal{}, err
		}

		x1, err := x.Add(y)
		if err != nil {
			return Decimal{}, err
		}

		x1 = x1.Rsh(1)

		// x never gets below floor(sqrt(coef)), so stop as soon as x doesn't decrease.
		// Stopping only when x1 == x never ends if coef+1 is a perfect square,
		// because then x jumps between floor(sqrt(coef)) and floor(sqrt(coef))+1.
		if x1.Cmp(x) >= 0 {
			break
		}

		x = x1
	}

	return newDecimal(false, bintFromU128(x), defaultPrec), nil
}
