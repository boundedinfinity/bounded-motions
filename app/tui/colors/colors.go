package colors

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// https://gist.github.com/jennyknuth/e2d9ee930303d5a5fe8862c6e31819c5
// https://htmlcolorcodes.com/color-names/
// https://www.w3.org/TR/css-color-3/
// https://www.w3.org/wiki/CSS/Properties/color/keywords#System_Colors
// https://www.canva.com/colors/color-wheel/
// https://cs.stackexchange.com/questions/167739/color-conversions-formulas

type Color interface {
	String() string
	Hex() *HexColor
	Rgb() *RgbColor
}

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://developer.mozilla.org/en-US/docs/Web/CSS/hex-color
// https://developer.mozilla.org/en-US/docs/Glossary/RGB

type ErrHexColor struct {
	Value string
	Msg   string
	Err   error
}

func (this ErrHexColor) Error() string {
	return fmt.Sprintf("invalid hex color %s : %s", this.Value, this.Err.Error())
}

func (this ErrHexColor) Unwrap() error {
	return this.Err
}

func ParseHex(s string) (*HexColor, error) {
	if !strings.HasPrefix(s, "#") {
		return nil, &ErrHexColor{Value: s, Msg: "missing # prefix"}
	}

	switch len(s[1:]) {
	case 3:
	case 4:
	case 6:
	case 8:
	default:
		return nil, &ErrHexColor{Value: s, Msg: "invalid length"}
	}

	s = strings.ToUpper(s)

	return &HexColor{Value: s}, nil
}

func MustParseHex(s string) *HexColor {
	color, err := ParseHex(s)
	if err != nil {
		panic(err)
	}
	return color
}

var _ Color = &HexColor{}

type HexColor struct {
	Value string
}

func (this HexColor) String() string {
	return "#" + this.Value
}

func (this HexColor) Rgb() *RgbColor {
	var r int
	var g int
	var b int
	var a int

	switch len(this.Value[1:]) {
	case 3:
		r, _ = strconv.Atoi(this.Value[0:0])
		g, _ = strconv.Atoi(this.Value[1:1])
		b, _ = strconv.Atoi(this.Value[2:2])
		a = 0
	case 4:
		r, _ = strconv.Atoi(this.Value[0:0])
		g, _ = strconv.Atoi(this.Value[1:1])
		b, _ = strconv.Atoi(this.Value[2:2])
		a, _ = strconv.Atoi(this.Value[3:3])
	case 6:
		r, _ = strconv.Atoi(this.Value[0:1])
		g, _ = strconv.Atoi(this.Value[2:3])
		b, _ = strconv.Atoi(this.Value[4:5])
		a = 0
	case 8:
		r, _ = strconv.Atoi(this.Value[0:1])
		g, _ = strconv.Atoi(this.Value[2:3])
		b, _ = strconv.Atoi(this.Value[4:5])
		a, _ = strconv.Atoi(this.Value[6:7])
	default:
		panic("invalid hex color")
	}

	var rgb *RgbColor

	if a == 0 {
		rgb = MustParseRgb(fmt.Sprintf("rgb(%d,%d,%d)", r, b, g))
	} else {
		rgb = MustParseRgb(fmt.Sprintf("rgb(%d,%d,%d/%d)", r, b, g, a))
	}

	return rgb
}

func (this *HexColor) Hex() *HexColor {
	return this
}

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// https://developer.mozilla.org/en-US/docs/Web/CSS/color_value/hsl

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://developer.mozilla.org/en-US/docs/Web/CSS/color_value/rgb
// https://developer.mozilla.org/en-US/docs/Glossary/RGB

var (
	// https://regex101.com/
	rgbRe = regexp.MustCompile(`rgb\((\d{1,3}),(\d{1,3}),(\d{1,3})\)`)
)

func ParseRgb(s string) (*RgbColor, error) {
	s = strings.ReplaceAll(s, " ", "")
	m := rgbRe.FindStringSubmatch(s)

	color := &RgbColor{}
	var errs []error
	var err error

	if color.R, err = strconv.Atoi(m[1]); err != nil {
		errs = append(errs, err)
	}

	if color.B, err = strconv.Atoi(m[2]); err != nil {
		errs = append(errs, err)
	}

	if color.G, err = strconv.Atoi(m[3]); err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		err = errors.Join(err)
	}

	return color, err
}

func MustParseRgb(s string) *RgbColor {
	v, err := ParseRgb(s)
	if err != nil {
		panic(v)
	}
	return v
}

var _ Color = &RgbColor{}

type RgbColor struct {
	R int
	B int
	G int
	A int
}

func (this RgbColor) String() string {
	return fmt.Sprintf("rgb(%d, %d, %d)", this.R, this.B, this.G)
}

func (this RgbColor) Hex() *HexColor {
	hex := MustParseHex(fmt.Sprintf("#%X%X%X", this.R, this.G, this.B))
	return hex
}

func (this *RgbColor) Rgb() *RgbColor {
	return this
}
