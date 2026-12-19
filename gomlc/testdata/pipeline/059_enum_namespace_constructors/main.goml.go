package main

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_FloatNatural struct {
    words *_goml_vec_uint32
}

type _goml_ParsedFloat struct {
    valid bool
    negative bool
    special int
    numerator _goml_FloatNatural
    decimal_exponent int
    binary_exponent int
    hexadecimal bool
    significant_digits int
}

type _goml_Ordering uint8

type _goml_Color uint8

const (
    _goml_Color_Red _goml_Color = 0
    _goml_Green _goml_Color = 1
)

type _goml_Signal uint8

const (
    _goml_Yellow _goml_Signal = 1
)

func main0() _goml_Signal {
    var current _goml_Color = _goml_Color_Red
    switch current {
    case _goml_Color_Red:
        return _goml_Yellow
    case _goml_Green:
        return _goml_Yellow
    default:
        panic("non-exhaustive match")
    }
}

func main() {
    main0()
}
