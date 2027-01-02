package udecimal

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStringFixed(t *testing.T) {
	testcases := []struct {
		in   string
		prec uint8
		want string
	}{
		{"0", 3, "0.000"},
		{"0", 1, "0.0"},
		{"0", 0, "0"},
		{"0", 2, "0.00"},
		{"1", 3, "1.000"},
		{"-10", 10, "-10.0000000000"},
		{"123.123", 0, "123.123"},
		{"123.123", 1, "123.123"},
		{"123.123", 2, "123.123"},
		{"123.123", 3, "123.123"},
		{"123.123", 4, "123.1230"},
		{"-123.123", 4, "-123.1230"},
		{"-123.123", 5, "-123.12300"},
		{"123.123000000", 1, "123.123"},
		{"123.123000000", 2, "123.123"},
		{"123.123000000", 3, "123.123"},
		{"123.123000000", 4, "123.1230"},
		{"123.123000000", 5, "123.12300"},
		{"123.123000000", 6, "123.123000"},
		{"-123.123000000", 1, "-123.123"},
		{"-123.123000000", 2, "-123.123"},
		{"-123.123000000", 3, "-123.123"},
		{"-123.123000000", 4, "-123.1230"},
		{"-123.123000000", 5, "-123.12300"},
		{"-123.123000000", 6, "-123.123000"},
		{"123456789012345678901234567890123.123456789", 15, "123456789012345678901234567890123.123456789000000"},
		{"-123456789012345678901234567890123.123456789", 15, "-123456789012345678901234567890123.123456789000000"},
		{"-123456789012345678901234567890123.123456789", 20, "-123456789012345678901234567890123.1234567890000000000"},
		{"-34028236692093846346.3374607431768211455", 19, "-34028236692093846346.3374607431768211455"},
	}

	for _, tc := range testcases {
		t.Run(fmt.Sprintf("%s.StringFixed(%d)", tc.in, tc.prec), func(t *testing.T) {
			d := MustParse(tc.in)
			require.Equal(t, tc.want, d.StringFixed(tc.prec))
		})
	}
}

func TestMarshalText(t *testing.T) {
	testcases := []struct {
		in string
	}{
		{"123456789.123456789"},
		{"0"},
		{"1"},
		{"-1"},
		{"-123456789.123456789"},
		{"0.000000001"},
		{"-0.000000001"},
		{"123.123"},
		{"-123.123"},
		{"12345678901234567890123456789.1234567890123456789"},
		{"-12345678901234567890123456789.1234567890123456789"},
	}

	for _, tc := range testcases {
		t.Run(tc.in, func(t *testing.T) {
			a := MustParse(tc.in)

			b, err := a.MarshalText()
			require.NoError(t, err)

			var c Decimal
			require.NoError(t, c.UnmarshalText(b))

			require.Equal(t, a, c)
		})
	}
}

func TestUnmarshalText(t *testing.T) {
	testcases := []struct {
		in          string
		wantErr     string
		wantErrType error
	}{
		{"", "error unmarshaling to Decimal: can't parse empty string", ErrEmptyString},
		{" ", "error unmarshaling to Decimal: invalid format: can't parse ' '", ErrInvalidFormat},
		{"abc", "error unmarshaling to Decimal: invalid format: can't parse 'abc'", ErrInvalidFormat},
		{"1234567890123.12345678901234567899", "error unmarshaling to Decimal: precision out of range: more decimal places than the default precision", ErrPrecOutOfRange},
		{"1234567890123.1234567890123", "", nil},
	}

	for _, tc := range testcases {
		t.Run(tc.in, func(t *testing.T) {
			var d Decimal
			err := d.UnmarshalText([]byte(tc.in))

			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
				require.ErrorIs(t, err, tc.wantErrType)
				return
			}

			require.NoError(t, err)
			require.Equal(t, MustParse(tc.in), d)
		})
	}
}

type A struct {
	P Decimal `json:"a"`
}

func TestMarshalJSON(t *testing.T) {
	testcases := []struct {
		in string
	}{
		{"123456789.123456789"},
		{"0"},
		{"1"},
		{"-1"},
		{"-123456789.123456789"},
		{"0.000000001"},
		{"-0.000000001"},
		{"123.123"},
		{"-123.123"},
		{"12345678901234567890123456789.1234567890123456789"},
		{"-12345678901234567890123456789.1234567890123456789"},
	}

	for _, tc := range testcases {
		t.Run(tc.in, func(t *testing.T) {
			a := A{P: MustParse(tc.in)}

			b, err := json.Marshal(a)
			require.NoError(t, err)

			require.Equal(t, fmt.Sprintf(`{"a":"%s"}`, tc.in), string(b))

			// unmarshal back
			var c A
			require.NoError(t, json.Unmarshal(b, &c))

			require.Equal(t, a, c)
		})
	}
}

type Test struct {
	Test Decimal `json:"price"`
}

func TestUnmarshalJSON(t *testing.T) {
	testcases := []struct {
		in      string
		wantErr error
	}{
		{`""`, ErrEmptyString},
		{`" "`, ErrInvalidFormat},
		{`"abc"`, ErrInvalidFormat},
		{"1234567890123.1234567890123", nil},
		{"1234567890123.12345678901234567899", ErrPrecOutOfRange},
		{`"1234567890123.1234567890123"`, nil},
	}

	for _, tc := range testcases {
		t.Run(tc.in, func(t *testing.T) {
			s := fmt.Sprintf(`{"price":%s}`, tc.in)

			var test Test
			err := json.Unmarshal([]byte(s), &test)
			require.ErrorIs(t, err, tc.wantErr)

			if tc.wantErr == nil {
				require.Equal(t, strings.Trim(tc.in, `"`), test.Test.String())
			}
		})
	}
}

func TestUnmarshalJSONNull(t *testing.T) {
	var test Test
	err := json.Unmarshal([]byte(`{"price": null}`), &test)
	require.NoError(t, err)
	require.True(t, test.Test.IsZero())
}

func TestMarshalBinary(t *testing.T) {
	testcases := []struct {
		in string
	}{
		{"0"},
		{"1"},
		{"-1"},
		{"123456789.123456789"},
		{"-123456789.123456789"},
		{"0.000000001"},
		{"-0.000000001"},
		{"123.123"},
		{"-123.123"},
		{"1234567890123456789.1234567890123456789"},
		{"-1234567890123456789.1234567890123456789"},
		{"12345678901234567890123456789.1234567890123456789"},
		{"-12345678901234567890123456789.1234567890123456789"},
		{"0.0000000000000000001"},
		{"-0.0000000000000000001"},
	}

	for _, tc := range testcases {
		t.Run(tc.in, func(t *testing.T) {
			a := A{P: MustParse(tc.in)}

			var buffer bytes.Buffer
			encoder := gob.NewEncoder(&buffer)
			require.NoError(t, encoder.Encode(a))

			var c A
			decoder := gob.NewDecoder(&buffer)
			require.NoError(t, decoder.Decode(&c))

			require.Equal(t, a, c)
		})
	}
}

func TestInvalidUnmarshalBinary(t *testing.T) {
	testcases := []struct {
		name    string
		data    []byte
		wantErr error
	}{
		{"empty", []byte{}, fmt.Errorf("invalid binary data")},
		{"invalid", []byte{0x01, 0x02, 0x03}, fmt.Errorf("invalid binary data")},
		{"total len mismatched", []byte{0x01, 0x02, 0x01, 0x04, 0x05}, fmt.Errorf("invalid binary data")},
		{"len is less than 3", []byte{0x01, 0x02}, fmt.Errorf("invalid binary data")},
		{"len is less than 3, bigInt", []byte{0x11, 0x02, 0x01}, fmt.Errorf("invalid binary data")},
		{"prec out of range", []byte{0x00, 20, 11, 0, 0, 0, 0, 0, 0, 0, 1}, fmt.Errorf("invalid binary data")},
		{"prec out of range, bigInt", []byte{0x10, 200, 11, 0, 0, 0, 0, 0, 0, 0, 1}, fmt.Errorf("invalid binary data")},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			var d Decimal
			err := d.UnmarshalBinary(tc.data)
			require.Equal(t, tc.wantErr, err)
		})
	}
}

// Like Parse, UnmarshalBinary must reject more decimal places than the default precision; Div panics on such a value.
func TestUnmarshalBinaryPrecAboveDefault(t *testing.T) {
	defer SetDefaultPrecision(maxPrec)

	SetDefaultPrecision(2)

	testcases := []struct {
		name    string
		data    []byte
		want    string
		wantErr error
	}{
		{"prec 2", []byte{0x00, 2, 11, 0, 0, 0, 0, 0, 0, 0, 123}, "1.23", nil},
		{"prec 3", []byte{0x00, 3, 11, 0, 0, 0, 0, 0, 0, 0x04, 0xd2}, "", ErrInvalidBinaryData}, // 1.234
		{"prec 3, bigInt", []byte{0x10, 3, 4, 1}, "", ErrInvalidBinaryData},                     // 0.001
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			var d Decimal
			err := d.UnmarshalBinary(tc.data)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, d.String())
		})
	}
}

// A failed UnmarshalBinary must not change the value.
func TestUnmarshalBinaryInvalidKeepsValue(t *testing.T) {
	d := MustParse("-1.5")

	require.Error(t, d.UnmarshalBinary([]byte{0x00, 20, 11, 0, 0, 0, 0, 0, 0, 0, 1}))
	require.Equal(t, "-1.5", d.String())

	require.Error(t, d.UnmarshalBinary([]byte{0x10, 200, 11, 0, 0, 0, 0, 0, 0, 0, 1}))
	require.Equal(t, "-1.5", d.String())

	require.Error(t, d.UnmarshalBinary([]byte{0x00, 2, 12, 0, 0, 0, 0, 0, 0, 0, 1}))
	require.Equal(t, "-1.5", d.String())
}

// Decoding into a Decimal that already holds a value (e.g. in a loop) must not keep anything of the old value.
func TestUnmarshalBinaryReusedReceiver(t *testing.T) {
	values := []string{
		"123456789012345678901234567890123456789.5", // the coefficient needs a big.Int
		"1.23",
		"-4.56",
		"123456789012345678901234567890123456789.5",
		"0",
		"-12345678901234567890.1234567890123456789",
		"-12345678901234567890123456789012345678901.5",
		"7",
	}

	t.Run("UnmarshalBinary", func(t *testing.T) {
		var d Decimal

		for _, v := range values {
			want := MustParse(v)

			data, err := want.MarshalBinary()
			require.NoError(t, err)

			require.NoError(t, d.UnmarshalBinary(data))
			require.Equal(t, want.String(), d.String())
			require.Zero(t, want.Cmp(d))
		}
	})

	t.Run("gob", func(t *testing.T) {
		var buffer bytes.Buffer

		encoder := gob.NewEncoder(&buffer)
		for _, v := range values {
			require.NoError(t, encoder.Encode(MustParse(v)))
		}

		var d Decimal

		decoder := gob.NewDecoder(&buffer)
		for _, v := range values {
			require.NoError(t, decoder.Decode(&d))
			require.Equal(t, MustParse(v).String(), d.String())
		}
	})
}

// Zero must be the same value as everywhere else, whatever sign and prec the data has.
func TestUnmarshalBinaryZero(t *testing.T) {
	testcases := []struct {
		name string
		data []byte
	}{
		{"negative zero", []byte{0x01, 0, 11, 0, 0, 0, 0, 0, 0, 0, 0}},
		{"zero with prec", []byte{0x00, 5, 11, 0, 0, 0, 0, 0, 0, 0, 0}},
		{"zero, 128 bits", []byte{0x01, 3, 19, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
		{"zero, bigInt", []byte{0x11, 3, 3}},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			// start from a value, so a decode that keeps part of it is found
			d := MustParse("123456789012345678901234567890123456789.5")

			require.NoError(t, d.UnmarshalBinary(tc.data))
			require.Equal(t, Zero, d)
			require.Zero(t, d.Cmp(Zero))
			require.True(t, d.Equal(Zero))
		})
	}
}

func TestAppendText(t *testing.T) {
	testcases := []struct {
		in      string
		initCap int
		wantLen int
		wantCap int
	}{
		{"0", 0, 1, 8},
		{"1", 0, 1, 8},
		{"-1", 0, 2, 8},
		{"123456789.123456789", 0, 19, 24},
		{"-123456789.123456789", 0, 20, 24},
		{"0.000000001", 0, 11, 16},
		{"-0.000000001", 0, 12, 16},
		{"123.123", 0, 7, 8},
		{"-123.123", 0, 8, 8},
		{"1234567890123456789.1234567890123456789", 0, 39, 48},
		{"-1234567890123456789.1234567890123456789", 0, 40, 48},
		{"12345678901234567890123456789.1234567890123456789", 0, 49, 64},
		{"-12345678901234567890123456789.1234567890123456789", 0, 50, 64},
		{"0.0000000000000000001", 0, 21, 24},
		{"-0.0000000000000000001", 0, 22, 24},
		{"0", 10, 1, 10},
		{"1", 10, 1, 10},
		{"-1", 3, 2, 3},
		{"123456789.123456789", 20, 19, 20},
		{"-123456789.123456789", 21, 20, 21},
		{"0.000000001", 10, 11, 24}, // should be 16 but somehow it's 24?
		{"-0.000000001", 6, 12, 16},
		{"123.123", 8, 7, 8},
		{"-123.123", 10, 8, 10},
		{"1234567890123456789.1234567890123456789", 50, 39, 50},
		{"-1234567890123456789.1234567890123456789", 41, 40, 41},
		{"12345678901234567890123456789.1234567890123456789", 50, 49, 50},
		{"-12345678901234567890123456789.1234567890123456789", 25, 50, 64},
		{"0.0000000000000000001", 22, 21, 22},
		{"-0.0000000000000000001", 30, 22, 30},
	}

	for _, tc := range testcases {
		t.Run(tc.in, func(t *testing.T) {
			d := MustParse(tc.in)

			b := make([]byte, 0, tc.initCap)
			b, err := d.AppendText(b)
			require.NoError(t, err)

			require.Equal(t, tc.in, string(b))
			require.Len(t, b, tc.wantLen)
			require.Equal(t, tc.wantCap, cap(b))
		})
	}
}

func TestAppendBinary(t *testing.T) {
	testcases := []struct {
		in      string
		initCap int
		wantLen int
		wantCap int
	}{
		{"0", 0, 11, 16},
		{"1", 0, 11, 16},
		{"-1", 0, 11, 16},
		{"123456789.123456789", 0, 11, 16},
		{"-123456789.123456789", 0, 11, 16},
		{"0.000000001", 0, 11, 16},
		{"-0.000000001", 0, 11, 16},
		{"123.123", 0, 11, 16},
		{"-123.123", 0, 11, 16},
		{"1234567890123456789.1234567890123456789", 0, 19, 24},
		{"-1234567890123456789.1234567890123456789", 0, 19, 24},
		{"12345678901234567890123456789.1234567890123456789", 0, 27, 32},
		{"-12345678901234567890123456789.1234567890123456789", 0, 27, 32},
		{"0.0000000000000000001", 0, 11, 16},
		{"-0.0000000000000000001", 0, 11, 16},
		{"0", 13, 11, 13},
		{"1", 13, 11, 13},
		{"1", 20, 11, 20},
		{"-1", 11, 11, 11},
		{"123456789.123456789", 20, 11, 20},
		{"-123456789.123456789", 12, 11, 12},
		{"0.000000001", 16, 11, 16},
		{"-0.000000001", 18, 11, 18},
		{"123.123", 8, 11, 16},
		{"-123.123", 10, 11, 24}, // should be 16 but somehow it's 24?
		{"1234567890123456789.1234567890123456789", 20, 19, 20},
		{"-1234567890123456789.1234567890123456789", 19, 19, 19},
		{"12345678901234567890123456789.1234567890123456789", 31, 27, 31},
		{"-12345678901234567890123456789.1234567890123456789", 30, 27, 30},
		{"0.0000000000000000001", 22, 11, 22},
		{"-0.0000000000000000001", 30, 11, 30},
	}

	for _, tc := range testcases {
		t.Run(tc.in, func(t *testing.T) {
			d := MustParse(tc.in)

			b := make([]byte, 0, tc.initCap)
			b, err := d.AppendBinary(b)
			require.NoError(t, err)

			require.Len(t, b, tc.wantLen)
			require.Equal(t, tc.wantCap, cap(b))

			var c Decimal
			require.NoError(t, c.UnmarshalBinary(b))
			require.Equal(t, d.String(), c.String())
		})
	}
}

func TestScan(t *testing.T) {
	testcases := []struct {
		in      any
		want    Decimal
		wantErr error
	}{
		{int(0), MustParse("0"), nil},
		{int(-1234567), MustParse("-1234567"), nil},
		{int32(1), MustParse("1"), nil},
		{int64(0), MustParse("0"), nil},
		{int64(1), MustParse("1"), nil},
		{uint64(1234567890123456789), MustParse("1234567890123456789"), nil},
		{int64(-1), MustParse("-1"), nil},
		{int64(math.MinInt64), MustParse("-9223372036854775808"), nil},
		{float64(1.123), MustParse("1.123"), nil},
		{float64(-1.123), MustParse("-1.123"), nil},
		{"123.123", MustParse("123.123"), nil},
		{[]byte("123456789.123456789"), MustParse("123456789.123456789"), nil},
		{[]byte("-123456789.123456789"), MustParse("-123456789.123456789"), nil},
		{"-12345678901234567890123456789.1234567890123456789", MustParse("-12345678901234567890123456789.1234567890123456789"), nil},
		{nil, Decimal{}, fmt.Errorf("can't scan nil to Decimal")},
		{byte('a'), Decimal{}, fmt.Errorf("can't scan uint8 to Decimal: uint8 is not supported")},
	}

	for _, tc := range testcases {
		t.Run(fmt.Sprintf("%v", tc.in), func(t *testing.T) {
			var d Decimal
			err := d.Scan(tc.in)
			if tc.wantErr != nil {
				require.Equal(t, tc.wantErr, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, d)

			// test that the value is the same after scanning
			val, err := d.Value()
			require.NoError(t, err)

			require.Equal(t, tc.want.String(), val)
		})
	}
}

func TestEncodeValues(t *testing.T) {
	testcases := []string{
		"123456789.123456789",
		"0",
		"1",
		"-1",
		"-123456789.123456789",
		"0.000000001",
		"-0.000000001",
		"123.123",
		"-123.123",
		"12345678901234567890123456789.1234567890123456789",
		"-12345678901234567890123456789.1234567890123456789",
	}

	for _, in := range testcases {
		t.Run(in, func(t *testing.T) {
			d := MustParse(in)

			key := "testKey"
			want := url.Values{key: []string{d.String()}}
			got := url.Values{}
			err := d.EncodeValues(key, &got)

			require.NoError(t, err)
			require.Equal(t, want, got)
		})
	}
}

func TestNullScan(t *testing.T) {
	testcases := []struct {
		in      any
		want    NullDecimal
		wantErr error
	}{
		{int(0), NullDecimal{Valid: true, Decimal: MustParse("0")}, nil},
		{int(-1234567), NullDecimal{Valid: true, Decimal: MustParse("-1234567")}, nil},
		{int32(1), NullDecimal{Valid: true, Decimal: MustParse("1")}, nil},
		{int64(0), NullDecimal{Valid: true, Decimal: MustParse("0")}, nil},
		{int64(1), NullDecimal{Valid: true, Decimal: MustParse("1")}, nil},
		{uint64(1234567890123456789), NullDecimal{Valid: true, Decimal: MustParse("1234567890123456789")}, nil},
		{int64(-1), NullDecimal{Valid: true, Decimal: MustParse("-1")}, nil},
		{float64(1.123), NullDecimal{Valid: true, Decimal: MustParse("1.123")}, nil},
		{float64(-1.123), NullDecimal{Valid: true, Decimal: MustParse("-1.123")}, nil},
		{"123.123", NullDecimal{Valid: true, Decimal: MustParse("123.123")}, nil},
		{[]byte("123456789.123456789"), NullDecimal{Valid: true, Decimal: MustParse("123456789.123456789")}, nil},
		{[]byte("-123456789.123456789"), NullDecimal{Valid: true, Decimal: MustParse("-123456789.123456789")}, nil},
		{"-12345678901234567890123456789.1234567890123456789", NullDecimal{Valid: true, Decimal: MustParse("-12345678901234567890123456789.1234567890123456789")}, nil},
		{nil, NullDecimal{Valid: false}, nil},
		{byte('a'), NullDecimal{Valid: false}, fmt.Errorf("can't scan uint8 to Decimal: uint8 is not supported")},
	}

	for _, tc := range testcases {
		t.Run(fmt.Sprintf("%v", tc.in), func(t *testing.T) {
			var d NullDecimal
			err := d.Scan(tc.in)
			if tc.wantErr != nil {
				require.Equal(t, tc.wantErr, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, d)

			// test that the value is the same after scanning
			val, err := d.Value()
			require.NoError(t, err)

			if !d.Valid {
				require.Nil(t, val)
				return
			}

			require.Equal(t, tc.want.Decimal.String(), val)
		})
	}
}

func TestAppendBinaryBigInt(t *testing.T) {
	d := MustParse("123456.123456")

	_, err := d.appendBinaryBigInt(nil)
	require.Equal(t, ErrInvalidBinaryData, err)
}

func BenchmarkAppendText(b *testing.B) {
	a := make([]byte, 0, 16)
	d := MustParse("123456.123456")

	b.ResetTimer()
	for range b.N {
		a, _ = d.AppendText(a)
	}
}

func BenchmarkAppendBinary(b *testing.B) {
	a := make([]byte, 0, 19)
	d := MustParse("123456.123456")

	b.ResetTimer()
	for range b.N {
		a, _ = d.AppendBinary(a)
	}
}

// The total length is stored in 1 byte, so a coefficient of about 600 digits or more must be an error, not corrupt data.
func TestMarshalBinaryTooLarge(t *testing.T) {
	testcases := []struct {
		bits    uint // the coefficient is 2^bits - 1
		wantLen int
		wantErr error
	}{
		{1984, 251, nil},             // 31 64-bit words: 3 + 248 = 251 bytes
		{2048, 0, ErrBinaryTooLarge}, // 32 64-bit words: 3 + 256 = 259 bytes
	}

	for _, tc := range testcases {
		t.Run(fmt.Sprint(tc.bits), func(t *testing.T) {
			coef := new(big.Int).Sub(new(big.Int).Lsh(bigOne, tc.bits), bigOne)
			d := newDecimal(false, bintFromBigInt(coef), 0)

			data, err := d.MarshalBinary()
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}

			require.NoError(t, err)

			// UnmarshalBinary rejects this value (longer than 200 characters), so check the length byte directly
			require.Len(t, data, tc.wantLen)
			require.Equal(t, byte(tc.wantLen), data[2])
		})
	}
}

// UnmarshalBinary has the same 200-character limit as Parse, while MarshalBinary writes any value up to 255 bytes.
func TestUnmarshalBinaryMaxStrLen(t *testing.T) {
	testcases := []struct {
		neg     bool
		coef    string
		prec    uint8
		strLen  int // length of String()
		wantErr error
	}{
		{false, strings.Repeat("1", 200), 0, 200, nil},
		{false, strings.Repeat("1", 201), 0, 201, ErrInvalidBinaryData},
		// the sign counts
		{true, strings.Repeat("1", 199), 0, 200, nil},
		{true, strings.Repeat("1", 200), 0, 201, ErrInvalidBinaryData},
		// the decimal point counts
		{false, strings.Repeat("1", 199), 19, 200, nil},
		{false, strings.Repeat("1", 200), 19, 201, ErrInvalidBinaryData},
		// String doesn't print trailing zeros after the point, so this 219-digit coefficient is 200 characters
		{false, strings.Repeat("1", 200) + strings.Repeat("0", 19), 19, 200, nil},
		{false, strings.Repeat("1", 201) + strings.Repeat("0", 19), 19, 201, ErrInvalidBinaryData},
	}

	for i, tc := range testcases {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
			coef, ok := new(big.Int).SetString(tc.coef, 10)
			require.True(t, ok)

			d := newDecimal(tc.neg, bintFromBigInt(coef), tc.prec)
			require.Len(t, d.String(), tc.strLen)

			data, err := d.MarshalBinary()
			require.NoError(t, err)

			var got Decimal
			err = got.UnmarshalBinary(data)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, d.String(), got.String())
		})
	}
}
