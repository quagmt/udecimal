//go:build fuzz

package udecimal

import (
	"encoding/binary"
	"math"
	"math/big"
	"math/rand/v2"
	"testing"

	ss "github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

var corpus = []struct {
	neg  bool
	hi   uint64
	lo   uint64
	prec uint8
}{
	{false, 0, 0, 0},
	{false, 1, 0, 0},
	{false, 1234567890123456789, 0, 0},
	{true, 1, 0, 0},
	{false, 1123, 0, 3},
	{true, 1123, 0, 3},
	{false, 123123, 0, 6},
	{true, 123123, 0, 6},
	{false, 123456789123456789, 1234567890123456789, 9},
	{true, 123456789123456789, 1234567890123456789, 9},
	{false, 0, 1234567890123456789, 19},
	{true, 0, 1234567890123456789, 19},
	{false, 0, 1, 19},
	{true, 0, 1, 19},
	{false, math.MaxUint64, math.MaxUint64, 0},
	{false, math.MaxUint64, math.MaxUint64, 10},
	{true, math.MaxUint64, math.MaxUint64, 0},
	{true, math.MaxUint64, math.MaxUint64, 10},
}

func ssDecimal(neg bool, hi, lo uint64, prec uint8) ss.Decimal {
	bytes := make([]byte, 16)
	binary.BigEndian.PutUint64(bytes, hi)
	binary.BigEndian.PutUint64(bytes[8:], lo)

	bint := new(big.Int).SetBytes(bytes)

	if neg {
		bint = bint.Neg(bint)
	}

	d := ss.NewFromBigInt(bint, -int32(prec))
	return d
}

func FuzzParse(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		c := a.Mul(b)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		cstr := c.String()
		d := MustParse(cstr)

		require.Equal(t, cstr, d.String())
	})
}

func FuzzAddDec(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		c := a.Add(b)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)
		bb := ssDecimal(bneg, bhi, blo, bprec)
		cc := aa.Add(bb)

		require.Equal(t, cc.String(), c.String(), "add %s %s", a, b)
	})
}

func FuzzAdd64(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.lo)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, blo uint64) {
		aprec = aprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		c := a.Add64(blo)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)
		bb := ssDecimal(false, 0, blo, 0)
		cc := aa.Add(bb)

		require.Equal(t, cc.String(), c.String(), "add64 %s %d", a, blo)
	})
}

func FuzzSubDec(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		c := a.Sub(b)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)
		bb := ssDecimal(bneg, bhi, blo, bprec)
		cc := aa.Sub(bb)

		require.Equal(t, cc.String(), c.String(), "sub %s %s", a, b)
	})
}

func FuzzSub64(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.lo)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, blo uint64) {
		aprec = aprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		c := a.Sub64(blo)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)
		bb := ssDecimal(false, 0, blo, 0)
		cc := aa.Sub(bb)

		require.Equal(t, cc.String(), c.String(), "sub64 %s %d", a, blo)
	})
}

func FuzzMulDec(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		if err == ErrPrecOutOfRange {
			t.Skip()
		} else {
			require.NoError(t, err)
		}

		c := a.Mul(b)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)
		bb := ssDecimal(bneg, bhi, blo, bprec)

		prec := int32(c.Prec())
		cc := aa.Mul(bb).Truncate(prec)

		require.Equal(t, cc.String(), c.String(), "mul %s %s", a, b)
	})
}

func FuzzMul64(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.lo)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, blo uint64) {
		aprec = aprec % (maxPrec + 1)
		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		c := a.Mul64(blo)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)
		bb := ssDecimal(false, 0, blo, 0)

		prec := int32(c.Prec())
		cc := aa.Mul(bb).Truncate(prec)

		require.Equal(t, cc.String(), c.String(), "mul64 %s %d", a, blo)
	})
}

func FuzzDivDec(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec)
		}
	}

	// inputs where div256by128 hits a window whose top word equals v.hi (issue #46),
	// same as TestDivU128FastPath
	for _, tc := range []struct{ a, b string }{
		{"340282366920938463463374607431768211455", "184467440737095516141553255926290448384"},
		{"133409721833455732588068166446", "72321555121259769515495888249"},
		{"270240073904042979334573788632", "146497437609703335958137008241"},
		{"21017606257478205086286238203243994173", "11862310486351613452867632067"},
		{"481189726465641369515805649831748674", "587233650842469866172483"},
		{"62771017795841019268", "1.8446744203594098861"},
		{"8632437340181229192449342221", "253684533.1802602069988042818"},
	} {
		a, b := MustParse(tc.a), MustParse(tc.b)
		f.Add(a.neg, a.coef.u128.hi, a.coef.u128.lo, a.prec, b.neg, b.coef.u128.hi, b.coef.u128.lo, b.prec)
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		c, err := a.Div(b)
		if b.IsZero() {
			require.Equal(t, ErrDivideByZero, err)
			return
		}

		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		require.NoError(t, err)

		// The u128 fast path may only give up (and Div falls back to big.Int) when the result
		// doesn't fit in u128. See TestDivU128FastPath.
		fast, err := tryDivU128(a, b, aneg != bneg)
		if c.coef.GetBig().BitLen() <= 128 {
			require.NoError(t, err, "a: %s, b: %s", a, b)
			require.Equal(t, c.String(), fast.String(), "a: %s, b: %s", a, b)
		} else {
			require.Equal(t, errOverflow, err, "a: %s, b: %s", a, b)
		}

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)
		bb := ssDecimal(bneg, bhi, blo, bprec)

		prec := int32(c.Prec())
		cc := aa.DivRound(bb, 28).Truncate(prec)

		// sometimes shopspring/decimal does rounding differently
		// e.g. 0.099999999999999 -> 0.1
		// so to check the result, we can check the difference
		// between our result and shopspring/decimal result
		// valid result should be less than or equal to 1e-19, which is our smallest unit
		d := MustParse(cc.String())
		e := c.Sub(d)

		require.LessOrEqual(t, e.Abs().Cmp(oneUnit), 0, "a: %s, b: %s, expected %s, got %s", a, b, cc.String(), c.String())
	})
}

// FuzzDiv256by128 checks div256by128 against big.Int on the dividends issue #46 broke.
// With the normalized dividend a = [a3, a2, a1, a0] and normalized divisor [v.hi, v.lo]:
//  1. a3 = 0 and a2 == v.hi:
//     - a1 < v.lo: q has 1 digit, and its step's window starts with u2 == v.hi
//     - a1 >= v.lo: q has 2 digits (the digit count the old a2 > v.hi check got wrong)
//  2. a3 == v.hi: the 1st step of a 2-digit q has a window starting with u2 == v.hi
//  3. the 1st step leaves a remainder [v.hi, x]: the 2nd step's window starts with u2 == v.hi
//
// Cases 1 (a1 < v.lo), 2 and 3 are the only ways a window can start with u2 == v.hi.
//
// Random words almost never produce these, so each run builds all 3 from the fuzz inputs.
// Random dividends are covered by TestDiv256by128Random.
func FuzzDiv256by128(f *testing.F) {
	f.Add(uint8(0), uint64(9999999999999999999), uint64(0), uint64(math.MaxUint64), uint64(math.MaxUint64))
	f.Add(uint8(13), uint64(1<<63|12345), uint64(0x5555<<48), uint64(0x1234), uint64(0xabcdef))
	f.Add(uint8(47), uint64(1<<63), uint64(math.MaxUint64), uint64(math.MaxUint64-1), uint64(1<<63))

	f.Fuzz(func(t *testing.T, shift uint8, vhi, vlo, x, y uint64) {
		n := uint(shift % 64)

		// vn is v after normalization (top bit set, low n bits 0), v is the real divisor
		vn := u128FromHiLo(vhi|1<<63, vlo&^(1<<n-1))
		v := vn.Rsh(n)

		// 1. a2 == v.hi: q has 1 or 2 digits depending on x (e.g. 866 vs 896 / 87)
		require.True(t, compareWithBigInt(t, fromNormalized(0, vn.hi, x, y, n), v))

		// Cases 2 and 3 need x < v.lo:
		//   - case 2: [a3, a2] = [v.hi, x] must be < v (div256by128 requires u.carry < v)
		//   - case 3: the remainder [v.hi, x] must be < v
		// Neither is possible when v.lo == 0.
		if vn.lo == 0 {
			return
		}

		x %= vn.lo

		// 2. a3 == v.hi: the 1st window starts with v.hi (e.g. 8666 / 87)
		require.True(t, compareWithBigInt(t, fromNormalized(vn.hi, x, y, y, n), v))

		// 3. the 1st window leaves remainder [v.hi, x], so the 2nd window starts with v.hi
		//    (e.g. 6046 / 87: 604 -> rem 82, next window 826)
		//    a = (y*v + [v.hi, x]) << 64 + y
		a := new(big.Int).Mul(new(big.Int).SetUint64(y), vn.ToBigInt())
		a.Add(a, u128FromHiLo(vn.hi, x).ToBigInt())
		a.Lsh(a, 64).Or(a, new(big.Int).SetUint64(y))

		w := u256FromBig(a)
		require.True(t, compareWithBigInt(t, fromNormalized(w.carry.hi, w.carry.lo, w.hi, w.lo, n), v))
	})
}

func FuzzDiv64(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.lo)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, blo uint64) {
		aprec = aprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		c, err := a.Div64(blo)
		if blo == 0 {
			require.Equal(t, ErrDivideByZero, err)
			return
		}

		require.NoError(t, err)

		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)
		bb := ssDecimal(false, 0, blo, 0)

		prec := int32(c.Prec())
		cc := aa.DivRound(bb, 24).Truncate(prec)

		// sometimes shopspring/decimal does rounding differently
		// e.g. 0.099999999999999 -> 0.1
		// so to check the result, we can check the difference
		// between our result and shopspring/decimal result
		// valid result should have the difference less than or equal to 1e-19, which is our smallest unit
		d := MustParse(cc.String())
		e := c.Sub(d)
		require.LessOrEqual(t, e.Abs().Cmp(oneUnit), 0)
	})
}

func FuzzQuoRem(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		q, r, err := a.QuoRem(b)

		if b.IsZero() {
			require.Equal(t, ErrDivideByZero, err)
			return
		}

		require.NoError(t, err)

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)
		bb := ssDecimal(bneg, bhi, blo, bprec)

		qq, rr := aa.QuoRem(bb, 0)

		require.Equal(t, qq.String(), q.String(), "quo %s %s", a, b)
		require.Equal(t, rr.String(), r.String(), "rem %s %s", a, b)
	})
}

func FuzzRoundBank(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			roundPrecision := uint8(rand.N(20))
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec, roundPrecision)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8, roundPrecision uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		c := a.Mul(b)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		cstr := c.String()

		u8Round := uint8(roundPrecision % (maxPrec + 1))
		cround := c.RoundBank(u8Round)

		// compare with shopspring/decimal
		i32Round := int32(roundPrecision % (maxPrec + 1))
		cc := ss.RequireFromString(cstr).RoundBank(i32Round)

		require.Equal(t, cc.String(), cround.String(), "roundBank %s %d", c, roundPrecision)
	})
}

func FuzzRoundAwayFromZero(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			roundPrecision := uint8(rand.N(20))
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec, roundPrecision)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8, roundPrecision uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		c := a.Mul(b)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		cstr := c.String()

		u8Round := uint8(roundPrecision % (maxPrec + 1))
		cround := c.RoundAwayFromZero(u8Round)

		// compare with shopspring/decimal
		i32Round := int32(roundPrecision % (maxPrec + 1))
		cc := ss.RequireFromString(cstr).RoundUp(i32Round)

		require.Equal(t, cc.String(), cround.String(), "roundAwayFromZero %s %d", c, roundPrecision)
	})
}

func FuzzFloor(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		c := a.Mul(b)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		cstr := c.String()

		cround := c.Floor()

		// compare with shopspring/decimal
		cc := ss.RequireFromString(cstr).Floor()

		require.Equal(t, cc.String(), cround.String(), "floor %s", c)
	})
}

func FuzzCeil(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		c := a.Mul(b)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		cstr := c.String()

		cround := c.Ceil()

		// compare with shopspring/decimal
		cc := ss.RequireFromString(cstr).Ceil()

		require.Equal(t, cc.String(), cround.String(), "ceil %s", c)
	})
}

func FuzzTrunc(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			roundPrecision := uint8(rand.N(20))
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec, roundPrecision)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8, roundPrecision uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		c := a.Mul(b)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		cstr := c.String()

		u8Round := uint8(roundPrecision) % (maxPrec + 1)
		cround := c.Trunc(u8Round)

		// compare with shopspring/decimal
		i32Round := int32(roundPrecision % (maxPrec + 1))
		cc := ss.RequireFromString(cstr).Truncate(i32Round)

		require.Equal(t, cc.String(), cround.String(), "trunc %s %d", c, roundPrecision)
	})
}

func FuzzDepcrecatedPowInt(f *testing.F) {
	for _, c := range corpus {
		f.Add(c.neg, c.hi, c.lo, c.prec, rand.Int())
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, pow int) {
		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		if err == ErrPrecOutOfRange {
			t.Skip()
		} else {
			require.NoError(t, err)
		}

		// use pow less than 10000
		p := pow % 10000

		c := a.PowInt(p)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)

		prec := int32(c.Prec())
		aa = aa.Pow(ss.NewFromInt(int64(p))).Truncate(prec)

		require.Equal(t, aa.String(), c.String(), "powInt %s %d", a, p)
	})
}

func FuzzPowToIntPart(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		// use pow less than 10000
		b, err = b.Mod(MustFromInt64(10000, 0))
		require.NoError(t, err)

		// only the integer part of b is used, e.g. 0^-0.5 = 0^0 = 1
		d := b.Trunc(0)

		c, err := a.PowToIntPart(b)
		if a.IsZero() && d.IsNeg() {
			require.Equal(t, ErrZeroPowNegative, err, "zero pow negative, %s %s", a, b)
			return
		}

		if d.coef.overflow() || d.coef.u128.Cmp64(math.MaxInt32) > 0 {
			require.Equal(t, ErrExponentTooLarge, err, "exponent too large, %s %s", a, b)
			return
		}

		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)
		bb := ssDecimal(bneg, bhi, blo, bprec).Mod(ss.NewFromInt(10000))
		aa, err = aa.PowWithPrecision(bb.Truncate(0), int32(c.prec)+4)

		// special case for 0^0
		// udecimal: 0^0 = 1
		// shopspring/decimal: 0^0 is undefined and will return an error
		if a.IsZero() && d.IsZero() {
			require.EqualError(t, err, "cannot represent undefined value of 0**0", "a = %s, b = %s", a, b)
			require.Equal(t, "1", c.String())
			return
		}

		require.NoError(t, err)
		aa = aa.Truncate(int32(c.prec))

		require.Equal(t, aa.String(), c.String(), "PowToIntPart %s %s", a, b)
	})
}

func FuzzPowInt32(f *testing.F) {
	for _, c := range corpus {
		f.Add(c.neg, c.hi, c.lo, c.prec, rand.Int())
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, pow int) {
		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		if err == ErrPrecOutOfRange {
			t.Skip()
		} else {
			require.NoError(t, err)
		}

		// use pow less than 10000
		p := pow % 10000

		c, err := a.PowInt32(int32(p))
		if a.IsZero() && p < 0 {
			require.Equal(t, ErrZeroPowNegative, err)
			return
		}

		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)
		aa, err = aa.PowWithPrecision(ss.New(int64(p), 0), int32(c.prec)+4)

		// special case for 0^0
		// udecimal: 0^0 = 1
		// shopspring/decimal: 0^0 is undefined and will return an error
		if a.IsZero() && p == 0 {
			require.EqualError(t, err, "cannot represent undefined value of 0**0")
			require.Equal(t, "1", c.String())
			return
		}

		require.NoError(t, err)
		aa = aa.Truncate(int32(c.prec))

		require.Equal(t, aa.String(), c.String(), "powInt %s %d", a, p)
	})
}

func FuzzPowNegative(f *testing.F) {
	for _, c := range corpus {
		f.Add(c.neg, c.hi, c.lo, c.prec, rand.Int64())
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, pow int64) {
		aprec = aprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		p := -(pow % int64(maxPrec))

		c := a.PowInt(int(p))
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		if a.IsZero() {
			require.Equal(t, "0", c.String())
			return
		}

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)

		ssPow := ss.NewFromInt(p)
		aa, err = aa.PowWithPrecision(ssPow, int32(c.prec)+8)
		require.NoError(t, err)

		prec := int32(c.Prec())
		aa = aa.Truncate(prec)

		require.Equal(t, aa.String(), c.String(), "powIntNegative %s %d, %s", a, p, ssPow)
	})
}

func FuzzMarshalJSON(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		c := a.Mul(b)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		data, err := c.MarshalJSON()
		require.NoError(t, err)

		var e Decimal
		require.NoError(t, e.UnmarshalJSON(data))

		require.Equal(t, c.String(), e.String())
	})
}

func FuzzMarshalBinary(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		c := a.Mul(b)
		if c.coef.overflow() {
			require.NotNil(t, c.coef.bigInt)
			require.Equal(t, u128{}, c.coef.u128)
		} else {
			require.Nil(t, c.coef.bigInt)
		}

		data, err := c.MarshalBinary()
		require.NoError(t, err)

		var e Decimal
		require.NoError(t, e.UnmarshalBinary(data))

		require.Equal(t, c.String(), e.String())
	})
}

func FuzzAvg(f *testing.F) {
	for _, c := range corpus {
		for _, d := range corpus {
			f.Add(c.neg, c.hi, c.lo, c.prec, d.neg, d.hi, d.lo, d.prec)
		}
	}

	f.Fuzz(func(t *testing.T, aneg bool, ahi uint64, alo uint64, aprec uint8, bneg bool, bhi uint64, blo uint64, bprec uint8) {
		aprec = aprec % (maxPrec + 1)
		bprec = bprec % (maxPrec + 1)

		a, err := NewFromHiLo(aneg, ahi, alo, aprec)
		require.NoError(t, err)

		b, err := NewFromHiLo(bneg, bhi, blo, bprec)
		require.NoError(t, err)

		// avg with a single input and an empty list must return the input as-is
		single := Avg(a)
		require.Equal(t, a.String(), single.String(), "avg single %s", a)

		avg1 := Avg(a, b)
		avg2 := Avg(b, a)

		// avg must be commutative
		require.Equal(t, avg1.String(), avg2.String(), "avg commutative %s %s", a, b)

		// avg of two inputs must equal the sum divided by 2, truncated to defaultPrec
		sum := a.Add(b)
		expected := sum.MustDiv(MustFromInt64(2, 0))
		require.Equal(t, expected.String(), avg1.String(), "avg %s %s", a, b)

		// compare with shopspring/decimal
		aa := ssDecimal(aneg, ahi, alo, aprec)
		bb := ssDecimal(bneg, bhi, blo, bprec)
		cc := aa.Add(bb).DivRound(ss.NewFromInt(2), 28).Truncate(int32(defaultPrec))

		require.Equal(t, cc.String(), avg1.String(), "avg %s %s", a, b)
	})
}

func FuzzParts(f *testing.F) {
	for _, c := range corpus {
		f.Add(c.neg, c.hi, c.lo, c.prec)
	}

	f.Fuzz(func(t *testing.T, neg bool, hi uint64, lo uint64, prec uint8) {
		prec = prec % (maxPrec + 1)

		a, err := NewFromHiLo(neg, hi, lo, prec)
		require.NoError(t, err)

		whole, frac := Parts(a)

		// whole must equal Trunc(0)
		require.Equal(t, a.Trunc(0).String(), whole.String(), "parts whole %s", a)

		// whole + frac must always reconstruct the original number
		require.Equal(t, a.String(), whole.Add(frac).String(), "parts roundtrip %s", a)

		// frac must keep the sign of a
		if !frac.IsZero() {
			require.Equal(t, a.Sign(), frac.Sign(), "parts sign %s", a)
		}

		// compare with shopspring/decimal
		aa := ssDecimal(neg, hi, lo, prec)
		cc := aa.Truncate(0)
		fd := aa.Sub(cc)

		require.Equal(t, cc.String(), whole.String(), "parts whole %s", a)
		require.Equal(t, fd.String(), frac.String(), "parts frac %s", a)
	})
}
